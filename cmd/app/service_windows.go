//go:build windows

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const (
	serviceName        = "ModbusToAPI"
	serviceDisplayName = "Modbus to API Gateway"
	serviceDescription = "Polls Modbus RTU/TCP devices and exposes data via HTTP API on port 8080."
)

type modbusService struct{}

func (m *modbusService) Execute(args []string, r <-chan svc.ChangeRequest, changes chan<- svc.Status) (bool, uint32) {
	const cmdsAccepted = svc.AcceptStop | svc.AcceptShutdown
	changes <- svc.Status{State: svc.StartPending}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan struct{})
	go func() {
		defer close(done)
		runGateway(ctx)
	}()

	changes <- svc.Status{State: svc.Running, Accepts: cmdsAccepted}

loop:
	for {
		select {
		case <-done:
			break loop
		case c := <-r:
			switch c.Cmd {
			case svc.Interrogate:
				changes <- c.CurrentStatus
			case svc.Stop, svc.Shutdown:
				changes <- svc.Status{State: svc.StopPending}
				cancel()
				<-done
				break loop
			}
		}
	}

	changes <- svc.Status{State: svc.Stopped}
	return false, 0
}

func handleServiceOrCLI() bool {
	isService, err := svc.IsWindowsService()
	if err != nil {
		log.Fatalf("failed to detect Windows service mode: %v", err)
	}

	if isService {
		closeLog := setupServiceLogging()
		defer closeLog()
		if err := svc.Run(serviceName, &modbusService{}); err != nil {
			log.Fatalf("service %s failed: %v", serviceName, err)
		}
		return true
	}

	if len(os.Args) < 2 {
		return false
	}

	switch os.Args[1] {
	case "install":
		if err := installService(); err != nil {
			log.Fatalf("install failed: %v", err)
		}
		fmt.Printf("Service %q installed and started.\n", serviceName)
	case "uninstall":
		if err := uninstallService(); err != nil {
			log.Fatalf("uninstall failed: %v", err)
		}
		fmt.Printf("Service %q uninstalled.\n", serviceName)
	case "start":
		if err := startService(); err != nil {
			log.Fatalf("start failed: %v", err)
		}
		fmt.Printf("Service %q started.\n", serviceName)
	case "stop":
		if err := stopService(); err != nil {
			log.Fatalf("stop failed: %v", err)
		}
		fmt.Printf("Service %q stopped.\n", serviceName)
	default:
		fmt.Printf("Usage: %s [install | uninstall | start | stop]\n", filepath.Base(os.Args[0]))
		os.Exit(1)
	}
	return true
}

func setupServiceLogging() func() {
	exePath, err := os.Executable()
	if err != nil {
		return func() {}
	}
	logDir := filepath.Join(filepath.Dir(exePath), "logs")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return func() {}
	}
	logPath := filepath.Join(logDir, "service.log")
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return func() {}
	}
	log.SetOutput(f)
	return func() { _ = f.Close() }
}

func installService() error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("connect service manager (run as Administrator): %w", err)
	}
	defer m.Disconnect()

	if s, err := m.OpenService(serviceName); err == nil {
		_ = s.Close()
		return fmt.Errorf("service %q already exists", serviceName)
	}

	s, err := m.CreateService(serviceName, exePath, mgr.Config{
		DisplayName: serviceDisplayName,
		Description: serviceDescription,
		StartType:   mgr.StartAutomatic,
	})
	if err != nil {
		return err
	}
	defer s.Close()

	_ = s.SetRecoveryActions([]mgr.RecoveryAction{
		{Type: mgr.ServiceRestart, Delay: 5 * time.Second},
	}, 86400)

	return s.Start()
}

func uninstallService() error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("connect service manager (run as Administrator): %w", err)
	}
	defer m.Disconnect()

	s, err := m.OpenService(serviceName)
	if err != nil {
		return err
	}
	defer s.Close()

	_ = stopServiceHandle(s)
	return s.Delete()
}

func startService() error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("connect service manager (run as Administrator): %w", err)
	}
	defer m.Disconnect()

	s, err := m.OpenService(serviceName)
	if err != nil {
		return err
	}
	defer s.Close()

	return s.Start()
}

func stopService() error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("connect service manager (run as Administrator): %w", err)
	}
	defer m.Disconnect()

	s, err := m.OpenService(serviceName)
	if err != nil {
		return err
	}
	defer s.Close()

	return stopServiceHandle(s)
}

func stopServiceHandle(s *mgr.Service) error {
	status, err := s.Control(svc.Stop)
	if err != nil {
		return err
	}
	deadline := time.Now().Add(10 * time.Second)
	for status.State != svc.Stopped {
		if time.Now().After(deadline) {
			return fmt.Errorf("timeout waiting for service to stop")
		}
		time.Sleep(300 * time.Millisecond)
		status, err = s.Query()
		if err != nil {
			return err
		}
	}
	return nil
}
