package persistence

import (
	"context"
	"fmt"
	"time"

	"github.com/DaanV2/mechanus/server/infrastructure/lifecycle"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/xgorm"
	"github.com/charmbracelet/log"
	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/plugin/opentelemetry/tracing"
)

var _ lifecycle.ShutdownCleanup = &DB{}

// DB wraps a GORM database connection.
type DB struct {
	gormDB *gorm.DB
}

// Close closes the database connection.
func (db *DB) Close(ctx context.Context) error {
	logging.Debug(ctx, "closing database")
	sqlDB, err := db.gormDB.DB()
	if err != nil {
		return fmt.Errorf("failed to get database: %w", err)
	}

	return sqlDB.Close()
}

// ShutdownCleanup implements lifecycle.ShutdownCleanup.
func (db *DB) ShutdownCleanup(ctx context.Context) error {
	return db.Close(ctx)
}

// WithContext returns a GORM DB instance with the provided context.
func (db *DB) WithContext(ctx context.Context) *gorm.DB {
	return db.gormDB.WithContext(ctx)
}

// NewDB creates a new database connection with the given options.
func NewDB(opts ...Option) (*DB, error) {
	// Default configuration
	config := &DatabaseConfig{
		Type:            SQLite,
		DSN:             "db.sqlite",
		MaxIdleConns:    2,
		MaxOpenConns:    100,
		ConnMaxLifetime: time.Hour,
	}

	// Apply options
	for _, opt := range opts {
		opt(config)
	}

	// GORM configuration
	gormConfig := &gorm.Config{
		Logger: xgorm.NewGormlogger().LogMode(config.LogLevel),
	}

	if config.Logger != nil {
		gormConfig.Logger = config.Logger
	}

	// Connect to the database based on the type
	opening := []any{"type", config.Type}
	// Only the SQLite DSN is just a path, the others carry the database password
	if config.Type == SQLite {
		opening = append(opening, "dsn", config.DSN)
	}
	log.WithPrefix("db").Debug("opening database", opening...) //nolint:forbidigo // Setup code without a context
	var dailer gorm.Dialector
	switch config.Type {
	case SQLite:
		dailer = sqlite.Open(sqliteDSN(config.DSN))
	case InMemory:
		dailer = sqlite.Open("file::memory:")
	case PostgreSQL:
		dailer = postgres.Open(config.DSN)
	case MySQL:
		dailer = mysql.Open(config.DSN)
	default:
		return nil, fmt.Errorf("unsupported database type: %s", config.Type)
	}

	db, err := gorm.Open(dailer, gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	// Without variables: they hold password hashes, signing keys and invite IDs, which must not end up in traces
	err = db.Use(tracing.NewPlugin(tracing.WithoutQueryVariables()))
	if err != nil {
		return nil, fmt.Errorf("failed to enable tracing plugin: %w", err)
	}

	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database connection: %w", err)
	}

	// Every connection to "file::memory:" is its own empty database, so the pool must hold exactly one connection that is never closed
	if config.Type == InMemory {
		config.MaxIdleConns = 1
		config.MaxOpenConns = 1
		config.ConnMaxLifetime = 0
	}

	//nolint:forbidigo // Setup code without a context
	log.WithPrefix("db").Debug("applying database settings", "max idle conns", config.MaxIdleConns, "max open conns", config.MaxOpenConns, "conn max lifetime", config.ConnMaxLifetime)
	sqlDB.SetMaxIdleConns(config.MaxIdleConns)
	sqlDB.SetMaxOpenConns(config.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(config.ConnMaxLifetime)

	return &DB{gormDB: db}, nil
}
