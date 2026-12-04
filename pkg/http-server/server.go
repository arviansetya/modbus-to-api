package http_server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"modbus_to_api/pkg/modbus"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func StartServer() {
	StartServerWithContext(context.Background())
}

// StartServerWithContext starts the Echo HTTP server and shuts it down gracefully when ctx is cancelled.
func StartServerWithContext(ctx context.Context) {
	e := echo.New()
	e.Logger.SetOutput(log.Writer())

	// Middleware
	e.Use(middleware.LoggerWithConfig(middleware.LoggerConfig{
		Output: log.Writer(),
	}))
	e.Use(middleware.Recover())

	// Routes
	e.GET("/api/v1/data", getData)
	e.GET("/", home)

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := e.Shutdown(shutdownCtx); err != nil {
			e.Logger.Printf("server shutdown error: %v", err)
		}
	}()

	// Start server
	if err := e.Start(":8080"); err != nil && !errors.Is(err, http.ErrServerClosed) {
		e.Logger.Fatal(err)
	}
}

func home(c echo.Context) error {
	return c.String(http.StatusOK, "Modbus to API Gateway is running!")
}

func getData(c echo.Context) error {
	modbus.DataMu.RLock()
	defer modbus.DataMu.RUnlock()
	
	return c.JSON(http.StatusOK, modbus.Data)
}
