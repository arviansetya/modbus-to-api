// File: cmd/app/main.go
package main

import (
	"context"
	"log"
	"os"
	"path/filepath"

	http_server "modbus_to_api/pkg/http-server"
	"modbus_to_api/pkg/modbus"
)

func main() {
	if handleServiceOrCLI() {
		return
	}

	runGateway(context.Background())
}

func runGateway(ctx context.Context) {
	cfgPath := resolveConfigPath()
	cfg, err := modbus.LoadConfig(cfgPath)
	if err != nil {
		log.Fatalf("failed to load config (%s): %v", cfgPath, err)
	}

	go modbus.StartPolling(cfg)
	http_server.StartServerWithContext(ctx)
}

func resolveConfigPath() string {
	if exePath, err := os.Executable(); err == nil {
		candidate := filepath.Join(filepath.Dir(exePath), "config", "config.yaml")
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return filepath.Join("config", "config.yaml")
}
