// Package lockdistributorconfigmodels defines the configuration for PostgreSQL locks.
package lockdistributorconfigmodels

// Default lock distributor table name.
const DefaultLockDistributorTableName = "locks"

// Default lock distribution lease duration.
const DefaultLockDistributorLeaseDuration = "3s"

// Default lock distributor heartbeat frequency.
const DefaultLockDistributionHeartbeatFrequency = "1s"

// LockDistributorConfig Lock distributor configuration.
type LockDistributorConfig struct {
	TableName          string `mapstructure:"tableName"          validate:"required" json:"tableName,omitempty"`
	LeaseDuration      string `mapstructure:"leaseDuration"      validate:"required" json:"leaseDuration,omitempty"`
	HeartbeatFrequency string `mapstructure:"heartbeatFrequency" validate:"required" json:"heartbeatFrequency,omitempty"`
}
