// Package boot contains initialization definitions and bootstrap / shutdown utilities.
package boot

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/actforgood/xconf"
	"github.com/actforgood/xdi"
	"github.com/actforgood/xerr"
	"github.com/actforgood/xtransport"
	httpTransport "github.com/actforgood/xtransport/http"
	"github.com/actforgood/xtransport/http/middleware"
	"github.com/actforgood/xver"
	mysqldrv "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql" // load the mysql adapter
	_ "github.com/golang-migrate/migrate/v4/source/file"    // load the file source adapter

	"com.example.myapp/lib/handler"
	"com.example.myapp/lib/repository"
	mysqlRepo "com.example.myapp/lib/repository/mysql"
	"com.example.myapp/lib/service"
	"com.example.myapp/pkg/logging"
)

const (
	// LoggerID is the key under which logger can be found in di manager.
	LoggerID = "app.logger"
	// HTTPTransportID is the key under which http transport can be found in di manager.
	HTTPTransportID = "app.transport.http"
	// MigratorID is the key under which migrator can be found in di manager.
	MigratorID = "app.migrator"
)

func init() {
	xdi.ManagerInstance().AddDefinition(xdi.Definition{
		ID: "app.config",
		Initializer: func() any {
			config, err := xconf.NewDefaultConfig(
				xconf.NewFlattenLoader(
					xconf.NewMultiLoader(true,
						xconf.FilterKVLoader(
							xconf.EnvLoader(),
							xconf.FilterKVWhitelistFunc(xconf.FilterKeyWithPrefix("APP.")),
						),
						xconf.IgnoreErrorLoader(
							xconf.JSONFileLoader("config.json"),
							os.ErrNotExist,
						),
					),
					xconf.FlattenLoaderWithFlatKeysOnly(),
				),
				xconf.DefaultConfigWithIgnoreCaseSensitivity(),
				xconf.DefaultConfigWithReloadInterval(5*time.Minute),
			)
			if err != nil {
				panic(xerr.Wrap(err, "could not initialize application config"))
			}

			return config
		},
		Shared: true,
	})
}

func config() xconf.Config {
	return xdi.ManagerInstance().Get("app.config").(xconf.Config)
}

func init() {
	xerr.SetFrameFnNameProcessor(xerr.NoDomainFunctionName)
	xerr.SetSkipFrame(xerr.SkipFrameGoRootSrcPath(xerr.AllowFrame))
}

func init() {
	xdi.ManagerInstance().AddDefinition(xdi.Definition{
		ID: "app.main.correlation.id",
		Initializer: func() any {
			return xdi.ManagerInstance().Get("app.transport.correlationid.factory").(xtransport.CorrelationIDFactory)()
		},
		Shared: true,
	})
}

func init() {
	xdi.ManagerInstance().AddDefinition(xdi.Definition{
		ID: LoggerID,
		Initializer: func() any {
			env := config().Get("app.env", "dev").(string)
			hostName, _ := os.Hostname()
			leveler := logging.NewXConfLeveler(config())
			jsonHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
				Level:       leveler,
				AddSource:   true,
				ReplaceAttr: logging.AttributeProcessor,
			}).WithAttrs([]slog.Attr{
				{
					Key:   "app",
					Value: slog.StringValue(xver.Information().App.Name),
				},
				{
					Key:   "ver",
					Value: slog.StringValue(xver.Information().App.Version),
				},
				{
					Key:   "hostname",
					Value: slog.StringValue(hostName),
				},
				{
					Key:   "pid",
					Value: slog.IntValue(os.Getpid()),
				},
				{
					Key:   "env",
					Value: slog.StringValue(env),
				},
			})

			logger := slog.New(jsonHandler)

			return logger.With("correlationId", xdi.ManagerInstance().Get("app.main.correlation.id").(string))
		},
		Shared: true,
	})
}

func logger() *slog.Logger {
	return xdi.ManagerInstance().Get(LoggerID).(*slog.Logger)
}

func init() {
	xdi.ManagerInstance().AddDefinition(xdi.Definition{
		ID: "app.access.logger",
		Initializer: func() any {
			env := config().Get("app.env", "dev").(string)
			hostName, _ := os.Hostname()
			jsonHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
				Level:       middleware.AccessLevel,
				AddSource:   false,
				ReplaceAttr: logging.AttributeProcessorForAccessLog,
			}).WithAttrs([]slog.Attr{
				{
					Key:   "app",
					Value: slog.StringValue(xver.Information().App.Name),
				},
				{
					Key:   "ver",
					Value: slog.StringValue(xver.Information().App.Version),
				},
				{
					Key:   "hostname",
					Value: slog.StringValue(hostName),
				},
				{
					Key:   "pid",
					Value: slog.IntValue(os.Getpid()),
				},
				{
					Key:   "env",
					Value: slog.StringValue(env),
				},
			})

			return slog.New(jsonHandler)
		},
		Shared: true,
	})
}

func init() {
	xdi.ManagerInstance().AddDefinition(xdi.Definition{
		ID: MigratorID,
		Initializer: func() any {
			dbDSN := config().Get("app.migrations.db_dsn", "").(string)
			fileURL := config().Get("app.migrations.source_url", "").(string)
			m, err := migrate.New(fileURL, dbDSN)
			if err == nil {
				return m
			}

			if sqlErr, ok := errors.AsType[*mysqldrv.MySQLError](err); ok && sqlErr.Number == 1049 { // unknown database
				onlyDSN := strings.TrimPrefix(dbDSN, "mysql://")
				cfg, _ := mysqldrv.ParseDSN(onlyDSN)
				dbName := cfg.DBName
				cfg.DBName = ""
				db, err := sql.Open("mysql", cfg.FormatDSN())
				if err != nil {
					panic(xerr.Wrap(err, "could not establish db connection for migrations in order to create the db"))
				}
				defer db.Close()
				if _, errStmt := db.ExecContext(
					context.Background(),
					"CREATE DATABASE "+dbName+" CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci",
				); errStmt != nil {
					panic(xerr.Wrap(errStmt, "could not create database"))
				}

				m, err = migrate.New(fileURL, dbDSN)
				if err != nil {
					panic(xerr.Wrap(err, "could not create db migrator"))
				}
			} else {
				panic(xerr.Wrap(err, "could not create db migrator"))
			}

			return m
		},
		Shared: true,
	})
}

func init() {
	xtransport.CorrelationIDHeaderKey = "X-Correlation-Id"

	xdi.ManagerInstance().AddDefinition(xdi.Definition{
		ID: HTTPTransportID + ".probe",
		Initializer: func() any {
			return new(xtransport.Probe)
		},
		Shared: true,
	})

	xdi.ManagerInstance().AddDefinition(xdi.Definition{
		ID: "app.transport.correlationid.factory",
		Initializer: func() any {
			return xtransport.XRandCorrelationIDFactory
		},
		Shared: true,
	})

	xdi.ManagerInstance().AddDefinition(xdi.Definition{
		ID: HTTPTransportID,
		Initializer: func() any {
			probe := xdi.ManagerInstance().Get(HTTPTransportID + ".probe").(*xtransport.Probe)
			mux := http.NewServeMux()

			mux.HandleFunc("/health", httpTransport.Health(probe))
			mux.HandleFunc(
				"/api/users",
				handler.Users(
					xdi.ManagerInstance().Get("app.service.userLister").(service.UserLister),
					xdi.ManagerInstance().Get("app.service.userCreator").(service.UserCreator),
				),
			)

			httpSrv := &http.Server{
				Addr:         config().Get("app.http_server.address", ":8080").(string),
				WriteTimeout: config().Get("app.http_server.timeout.write", 15*time.Second).(time.Duration),
				ReadTimeout:  config().Get("app.http_server.timeout.read", 10*time.Second).(time.Duration),
				IdleTimeout:  config().Get("app.http_server.timeout.idle", 2*time.Minute).(time.Duration),
				Handler: logging.ContextWithLoggerMiddleware(
					middleware.CorrelationID(
						logging.LoggerWithCorrelationIDMiddleware(
							middleware.Recover(
								middleware.AccessLog(
									mux,
									xdi.ManagerInstance().Get("app.access.logger").(*slog.Logger),
									logging.AccessLogCallback(config()),
								),
								logger(),
							),
						),
						xdi.ManagerInstance().Get("app.transport.correlationid.factory").(xtransport.CorrelationIDFactory),
					),
					logger(),
				),
			}

			return httpTransport.NewHTTPTransport(httpSrv, logger(), probe)
		},
		Shared: true,
	})
}

func init() {
	xdi.ManagerInstance().AddDefinition(xdi.Definition{
		ID: "app.db",
		Initializer: func() any {
			db, err := mysqlRepo.NewDB(config())
			if err != nil {
				panic(err)
			}

			return db
		},
		Shared: true,
	})
}

func init() {
	xdi.ManagerInstance().AddDefinition(xdi.Definition{
		ID: "app.repository.user",
		Initializer: func() any {
			return mysqlRepo.NewUser(xdi.ManagerInstance().Get("app.db").(repository.DB))
		},
		Shared: true,
	})

}

func init() { // services
	xdi.ManagerInstance().AddDefinition(xdi.Definition{
		ID: "app.service.userLister",
		Initializer: func() any {
			return service.NewUserLister(xdi.ManagerInstance().Get("app.repository.user").(repository.User))
		},
		Shared: true,
	})

	xdi.ManagerInstance().AddDefinition(xdi.Definition{
		ID: "app.service.userCreator",
		Initializer: func() any {
			return service.NewUserCreator(xdi.ManagerInstance().Get("app.repository.user").(repository.User))
		},
		Shared: true,
	})
}
