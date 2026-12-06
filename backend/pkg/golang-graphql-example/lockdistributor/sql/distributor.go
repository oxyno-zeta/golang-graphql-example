package sqllockdistributor

import (
	"strings"
	"time"

	"cirello.io/pglock"
	"emperror.dev/errors"

	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/database"
	lockdistributorconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/lockdistributor/sql/models/config"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/log"
)

type service struct {
	ConfigProvider func() *lockdistributorconfigmodels.LockDistributorConfig `validate:"required"`
	Database       database.DB                                               `validate:"required,nostructlevel"`
	Logger         log.Logger                                                `validate:"required,nostructlevel"`
	cl             *pglock.Client
}

func (s *service) InitializeAndReload() error {
	cfg := s.ConfigProvider()
	if cfg == nil {
		return errors.New("lock distributor configuration is missing")
	}

	// Parse durations
	ld, err := time.ParseDuration(cfg.LeaseDuration)
	// Check error
	if err != nil {
		return errors.WithStack(err)
	}

	hf, err := time.ParseDuration(cfg.HeartbeatFrequency)
	// Check error
	if err != nil {
		return errors.WithStack(err)
	}

	// Get sql database
	sqlDB, err := s.Database.GetSQLDB()
	// Check error
	if err != nil {
		return errors.WithStack(err)
	}

	// Log
	s.Logger.Debug("Trying to create lock distributor client")

	// Create pglock client
	c, err := pglock.UnsafeNew(
		sqlDB,
		pglock.WithLeaseDuration(ld),
		pglock.WithHeartbeatFrequency(hf),
		pglock.WithCustomTable(cfg.TableName),
		pglock.WithLogger(s.Logger.GetLockDistributorLogger()),
	)
	// Check error
	if err != nil {
		return errors.WithStack(err)
	}

	// Create lock table
	err = c.CreateTable()
	// Check error
	if err != nil && !strings.Contains(err.Error(), "already exists") {
		return errors.WithStack(err)
	}

	// Save client
	s.cl = c

	// Log
	s.Logger.Info("Successfully created lock distributor client")

	return nil
}

func (s *service) GetLock(name string) Lock {
	return &lock{
		name: name,
		s:    s,
	}
}
