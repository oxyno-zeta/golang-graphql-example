//go:build unit

package database

import "gorm.io/gorm"

// NewDatabaseForTests wraps a GORM handle for unit tests that inject their own connection.
func NewDatabaseForTests(db *gorm.DB) DB {
	return &sqldb{db: db}
}
