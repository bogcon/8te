// Package mysql contains MySQL driver implementation repositories.
package mysql

import (
	"context"
	"database/sql"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/actforgood/xconf"
	"github.com/actforgood/xerr"
	"github.com/actforgood/xver"
	mysqldrv "github.com/go-sql-driver/mysql"
)

// DB has read/write db connections to handle operations upon MySQL storage.
type DB struct {
	w   *sql.DB // read-write capabilities
	r   *sql.DB // read-only capabilities
	wMu sync.RWMutex
	rMu sync.RWMutex
}

// NewDB instantiates a new connection database storage, with 2 separate (eventually)
// read / write capabilities.
func NewDB(config xconf.Config) (*DB, error) {
	wDB, err := initDBConn(config, "write", nil)
	if err != nil {
		return nil, err
	}
	rDB, err := initDBConn(config, "read", wDB)
	if err != nil {
		return nil, err
	}

	db := &DB{w: wDB, r: rDB}
	if defConfig, ok := config.(*xconf.DefaultConfig); ok {
		defConfig.RegisterObserver(db.onConfigChange)
	}

	return db, nil
}

// initDBConn initializes read/write database connections.
func initDBConn(config xconf.Config, connType string, fallbackConn *sql.DB) (*sql.DB, error) {
	dsn := config.Get("app.db_dsn."+connType, "").(string)
	if dsn == "" {
		if fallbackConn == nil {
			return nil, xerr.New(`config "app.db_dsn.` + connType + `" is required`)
		}

		return fallbackConn, nil
	}

	dbCfg, err := mysqldrv.ParseDSN(dsn)
	if err != nil {
		return nil, xerr.Wrap(err, `config "app.db_dsn.`+connType+`" is invalid`)
	}
	// set application information
	// see https://dev.mysql.com/doc/refman/8.4/en/performance-schema-connection-attribute-tables.html
	connAttrs := dbCfg.ConnectionAttributes
	if dbCfg.ConnectionAttributes == "" {
		connAttrs = "program_name:" + xver.Information().App.Name
	} else if !strings.Contains(dbCfg.ConnectionAttributes, "program_name:") {
		connAttrs += ",program_name:" + xver.Information().App.Name
	}
	if dbCfg.ConnectionAttributes == "" ||
		!strings.Contains(dbCfg.ConnectionAttributes, "program_version:") {
		connAttrs += ",program_version:" + xver.Information().App.Version
	}
	dbCfg.ConnectionAttributes = connAttrs

	// set max connection settings
	connSettings := map[string]string{
		"appConnMaxLifetime": "",
		"appMaxOpenConns":    "",
		"appMaxIdleConns":    "",
	}
	for connSetting := range connSettings {
		connSettings[connSetting] = dbCfg.Params[connSetting]
		delete(dbCfg.Params, connSetting)
	}
	newDSN := dbCfg.FormatDSN()

	db, err := sql.Open("mysql", newDSN)
	if err != nil {
		if dbCfg.Passwd != "" { // obfuscate password in connection DSN
			dbCfg.Passwd = "***"
		}

		return nil, xerr.Wrapf(err, `could not open db %s connection (%s)`, connType, dbCfg.FormatDSN())
	}
	if connSettings["appConnMaxLifetime"] != "" {
		connMaxLifetime, _ := time.ParseDuration(connSettings["appConnMaxLifetime"])
		db.SetConnMaxLifetime(connMaxLifetime)
	}
	if connSettings["appMaxOpenConns"] != "" {
		maxOpenConns, _ := strconv.Atoi(connSettings["appMaxOpenConns"])
		db.SetMaxOpenConns(maxOpenConns)
	}
	if connSettings["appMaxIdleConns"] != "" {
		maxIdleConns, _ := strconv.Atoi(connSettings["appMaxIdleConns"])
		db.SetMaxIdleConns(maxIdleConns)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return nil, xerr.Wrap(err, "could not ping db "+connType+" connection")
	}

	return db, nil
}

// Read returns db read connection.
func (db *DB) Read() *sql.DB {
	db.rMu.RLock()
	defer db.rMu.RUnlock()

	return db.r
}

// Write returns db write connection.
func (db *DB) Write() *sql.DB {
	db.wMu.RLock()
	defer db.wMu.RUnlock()

	return db.w
}

// Close implements io.Closer.
func (db *DB) Close() error {
	if db.Write() == db.Read() {
		return xerr.Wrap(db.Write().Close(), "could not close db connection(s)")
	}

	var mErr xerr.MultiError
	if err := db.Write().Close(); err != nil {
		_ = mErr.Add(xerr.Wrap(err, "could not close db write connection"))
	}
	if err := db.Read().Close(); err != nil {
		_ = mErr.Add(xerr.Wrap(err, "could not close db read connection"))
	}

	return mErr.ErrOrNil()
}

// onConfigChange is a callback to be registered to xconf.DefaultConfig which knows to reload configuration.
// In case one of connection configs is changed, it is reinitialized with the new config.
func (db *DB) onConfigChange(config xconf.Config, changedKeys ...string) {
	for _, changedKey := range changedKeys {
		switch changedKey {
		case "app.db_dsn.write":
			newW, err := initDBConn(config, "write", nil)
			if err == nil {
				db.wMu.Lock()
				oldW := db.w
				db.w = newW
				if oldW == db.Read() {
					db.rMu.Lock()
					db.r = newW
					db.rMu.Unlock()
				}
				db.wMu.Unlock()

				_ = oldW.Close()
			}
		case "app.db_dsn.read":
			newR, err := initDBConn(config, "read", db.Write())
			if err == nil {
				db.rMu.Lock()
				oldR := db.r
				db.r = newR
				db.rMu.Unlock()

				if oldR != db.Write() {
					_ = oldR.Close()
				}
			}
		default:
		}
	}
}
