package database

import (
	"context"
	"database/sql"

	"emperror.dev/errors"
	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
)

const (
	PostgresDriverSelector = "POSTGRES"
	SqliteDriverSelector   = "SQLITE"
)

//go:generate mockgen -destination=./mocks/mock_DB.go -package=mocks github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/database DB
type DB interface {
	// ExecuteTransaction will execute a transaction.
	ExecuteTransaction(
		ctx context.Context,
		cb func(context.Context) error,
		opts ...TransactionOption,
	) error
	// GetTransactionalOrDefaultGormDB will return a transactional gorm db if it exists in context, otherwise the default db.
	GetTransactionalOrDefaultGormDB(ctx context.Context) *gorm.DB
	// Get Gorm db object.
	GetGormDB() *gorm.DB
	// Get SQL db object.
	GetSQLDB() (*sql.DB, error)
	// Connect to database.
	Connect() error
	// Close database connection.
	Close() error
	// Ping database.
	Ping() error
	// Reconnect to database.
	Reconnect() error
}

var validateOptions = validator.New()

// NewDatabase validates the required options and creates a database handle.
// Call Connect to open the connection.
func NewDatabase(opts ...Option) (DB, error) {
	db := &sqldb{}

	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("database option must not be nil")
		}

		opt(db)
	}

	if err := validateOptions.Struct(db); err != nil {
		return nil, errors.Wrap(err, "invalid database options")
	}

	return db, nil
}
