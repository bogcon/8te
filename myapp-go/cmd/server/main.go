// Package main starts the project's HTTP transport.
package main

import (
	"context"
	"log/slog"
	"os"
	"runtime/debug"

	"github.com/actforgood/xdi"
	"github.com/actforgood/xtransport"
	"github.com/actforgood/xver"

	"com.example.myapp/lib/boot"
	"com.example.myapp/pkg/logging"
)

func main() {
	var exitCode = 0

	ctx := context.Background()
	mainCorrelationID := xdi.ManagerInstance().Get("app.main.correlation.id").(string)
	ctx = xtransport.ContextWithCorrelationID(ctx, mainCorrelationID)
	logger := xdi.ManagerInstance().Get(boot.LoggerID).(*slog.Logger)
	ctx = logging.ContextWithLogger(ctx, logger)

	defer func() {
		if err := recover(); err != nil {
			logger.Error("panic caught", logging.ErrorKey, err, "stack", string(debug.Stack()))
			_ = boot.CloseTransports(ctx, boot.HTTPTransportID)
			boot.CloseResources(ctx)
			exitCode = 1
		}
		os.Exit(exitCode)
	}()

	appInfo := xver.Information()
	logger.Info(
		"build information",
		"goVer", appInfo.Build.Go,
		"buildDate", appInfo.Build.Date,
		"commit", appInfo.Build.Commit,
	)

	if err := boot.RunMigrations(ctx); err != nil {
		panic(err)
	}

	transportErrChan := make(chan error, 1)
	httpTransport := xdi.ManagerInstance().Get(boot.HTTPTransportID).(xtransport.Transport)
	httpTransport.StartAsync(ctx, transportErrChan)

	exitCode = boot.ListenForSignalOrTransportError(ctx, transportErrChan, boot.HTTPTransportID)
	close(transportErrChan)
}
