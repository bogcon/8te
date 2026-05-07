package repository

import "database/sql"

// DB has read/write db connections to handle operations upon storage.
type DB interface {
	// Write returns the db connection to handle write operations.
	Write() *sql.DB
	// Read returns the db connection to handle read operations.
	Read() *sql.DB
	// Close closes both connections.
	Close() error
}
