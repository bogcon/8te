package boot

import (
	"context"
	"errors"
	"io"
	"os"
	"os/signal"
	"slices"
	"time"

	"com.example.myapp/pkg/logging"

	"github.com/actforgood/xdi"
	"github.com/actforgood/xerr"
	"github.com/actforgood/xtransport"
	"github.com/golang-migrate/migrate/v4"
)

// RunMigrations runs the database migrations using the migrator found in the Dependency Manager.
func RunMigrations(ctx context.Context) error {
	migrator := xdi.ManagerInstance().Get(MigratorID).(*migrate.Migrate)
	prevVer, prevVerIsDirty, _ := migrator.Version()
	if err := migrator.Up(); err != nil {
		if !errors.Is(err, migrate.ErrNoChange) {
			currVer, currVerIsDirty, _ := migrator.Version()
			logging.LoggerFromContext(ctx).Error(
				"could not run migrations",
				logging.ErrorKey, err,
				"prevVer", prevVer, "prevVerIsDirty", prevVerIsDirty,
				"currVer", currVer, "currVerIsDirty", currVerIsDirty,
			)

			return xerr.Wrap(err, "could not run migrations")
		}
		logging.LoggerFromContext(ctx).Info(
			"no migrations to run",
			"currVer", prevVer, "currVerIsDirty", prevVerIsDirty,
		)
	} else {
		currVer, currVerIsDirty, _ := migrator.Version()
		logging.LoggerFromContext(ctx).Info(
			"successfully run migrations",
			"prevVer", prevVer, "prevVerIsDirty", prevVerIsDirty,
			"currVer", currVer, "currVerIsDirty", currVerIsDirty,
		)
	}
	_, _ = migrator.Close()

	return nil
}

// CloseTransports shuts down the transport under the id given as parameter.
func CloseTransports(ctx context.Context, ids ...string) error {
	logger := logging.LoggerFromContext(ctx)
	gracefulWait := config().Get("app.shutdown.graceful_wait", 20*time.Second).(time.Duration)
	ctx, cancel := context.WithTimeout(ctx, gracefulWait)
	defer cancel()

	// if k8s environment is enabled, disable the readiness probe and wait
	// for k8s service to stop redirecting traffic to pod
	k8sReadyProbeThreshold := config().Get("app.shutdown.k8s.ready_probe_threshold", 0).(int)
	k8sReadyProbePeriod := config().Get("app.shutdown.k8s.ready_probe_period", 0*time.Second).(time.Duration)

	initializedResources := xdi.ManagerInstance().ListIDs(xdi.FilterInitializedShared)
	for _, id := range ids {
		if !slices.Contains(initializedResources, id) {
			continue
		}
		trans := xdi.ManagerInstance().Get(id).(xtransport.Transport)
		transProbe := xdi.ManagerInstance().Get(id + ".probe")
		if k8sReadyProbePeriod > 0 && k8sReadyProbeThreshold > 0 && transProbe != nil {
			transProbe.(*xtransport.Probe).SetReady(false)
			time.Sleep(k8sReadyProbePeriod * time.Duration(k8sReadyProbeThreshold))
		}

		if err := trans.Shutdown(ctx); err != nil {
			logger.Error(
				"transport could not be shutdown",
				"transportId", id,
				logging.ErrorKey, err,
			)

			return err
		}
		logger.Info("transport was shutdown", "transportId", id)
	}

	return nil
}

// CloseResources closes [io.Closer] resources found in Dependency Manager.
func CloseResources(ctx context.Context) {
	logger := logging.LoggerFromContext(ctx)
	for _, id := range xdi.ManagerInstance().ListIDs(xdi.FilterInitializedShared) {
		if closer, isCloser := xdi.ManagerInstance().Get(id).(io.Closer); isCloser {
			if err := closer.Close(); err != nil {
				logger.Error(
					"could not close resource",
					"resourceId", id,
					logging.ErrorKey, err,
				)
			} else {
				logger.Info("closed resource", "resourceId", id)
			}
		}
	}
}

// ListenForSignalOrTransportError blocks until it receives an interrupt signal or until
// transport error channel receives an entry.
func ListenForSignalOrTransportError(ctx context.Context, errorsChan <-chan error, transportIDs ...string) (exitCode int) {
	// We'll accept graceful shutdowns when quit via SIGINT (Ctrl+C)
	// SIGKILL, SIGQUIT or SIGTERM (Ctrl+/) will not be caught.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	logger := logging.LoggerFromContext(ctx)
	select {
	case s := <-sig:
		signal.Stop(sig)
		logger.Info("shutting down application", "signal", s.String())
		if err := CloseTransports(ctx, transportIDs...); err != nil {
			exitCode = 1
		}
		CloseResources(ctx)
	case err := <-errorsChan:
		signal.Stop(sig)
		logger.Error("transport error", logging.ErrorKey, err)
		_ = CloseTransports(ctx, transportIDs...)
		CloseResources(ctx)
		exitCode = 1
	}
	close(sig)

	return
}
