package main

import (
	"os"
	"syscall"
	"time"

	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/authx/authentication"
	oidcconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/authx/authentication/models/config"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/authx/authorization"
	opaconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/authx/authorization/models/config"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/business"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/config"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/database"
	databaseconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/database/models/config"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/email"
	smtpconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/email/models/config"
	lockdistributor "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/lockdistributor/sql"
	lockdistributorconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/lockdistributor/sql/models/config"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/log"
	amqpbusmessage "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/messagebus/amqp"
	amqpconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/messagebus/amqp/models/config"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/metrics"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/signalhandler"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/tracing"
	tracingconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/tracing/models/config"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/version"
)

func setupExtraServices(_ []string, _ *services) {}

func setupBusinessServices(_ []string, sv *services) {
	// Create business services
	busServices := business.NewServices(sv.logger, sv.db, sv.authorizationSvc)
	// Save
	sv.busServices = busServices
}

func setupBasicsServices(_ []string, sv *services) {
	// Create variables for mandatory services
	logger := sv.logger
	cfgManager := sv.cfgManager

	// Create metrics client
	metricsSvc := metrics.NewService()
	// Save
	sv.metricsSvc = metricsSvc

	// Add metrics in cfgManager
	cfgManager.SetExtraServices(metricsSvc)

	// Create signal handler service
	signalHandlerSvc := signalhandler.NewService(
		logger,
		true,
		[]os.Signal{syscall.SIGTERM, syscall.SIGINT},
	)
	// Initialize service
	err := signalHandlerSvc.InitializeOnce()
	// Check error
	if err != nil {
		logger.Fatal(err)
	}
	// Save
	sv.signalHandlerSvc = signalHandlerSvc

	// Generate tracing service instance
	tracingSvc, err := tracing.New(
		tracing.WithConfigProvider(func() *tracingconfigmodels.TracingConfig { return cfgManager.GetConfig().Tracing }),
	)
	if err != nil {
		logger.Fatal(err)

		return
	}
	// Initialize
	err = tracingSvc.InitializeAndReload()
	// Check error
	if err != nil {
		logger.Fatal(err)
	}
	// Prepare on reload hook
	cfgManager.AddOnChangeHook(&config.HookDefinition{
		Hook: tracingSvc.InitializeAndReload,
	})
	// Register closing tracing on system stop
	signalHandlerSvc.OnExit(func() {
		err = tracingSvc.Close()
		// Check error
		if err != nil {
			logger.Fatal(err)
		}
	})
	// Save
	sv.tracingSvc = tracingSvc

	// Add tracing service to metric services
	sv.metricsSvc.AddExtraServices(tracingSvc)

	// Create database service
	db, err := database.NewDatabase(
		database.WithConfigProvider(func() *databaseconfigmodels.DatabaseConfig { return cfgManager.GetConfig().Database }),
		database.WithConnectionName("main"),
		database.WithLogger(logger),
		database.WithMetricsService(metricsSvc),
		database.WithTracingService(tracingSvc),
	)
	// Check error
	if err != nil {
		logger.Fatal(err)
	}
	// Connect to engine
	err = db.Connect()
	// Check error
	if err != nil {
		logger.Fatal(err)
	}
	// Add configuration reload hook
	cfgManager.AddOnChangeHook(&config.HookDefinition{
		Hook:              db.Reconnect,
		RetryCount:        3,                      //nolint:mnd
		RetryWaitDuration: 200 * time.Millisecond, //nolint:mnd
	})

	// Register closing database connections on system stop
	signalHandlerSvc.OnExit(func() {
		err = db.Close()
		// Check error
		if err != nil {
			logger.Fatal(err)
		}
	})
	// Save
	sv.db = db

	// Create new mail service
	mailSvc, err := email.NewService(
		email.WithConfigProvider(func() *smtpconfigmodels.SMTPConfig { return cfgManager.GetConfig().SMTP }),
		email.WithLogger(logger),
	)
	if err != nil {
		logger.Fatal(err)

		return
	}
	// Initialize SMTP
	err = mailSvc.InitializeAndReload()
	// Check error
	if err != nil {
		logger.Fatal(err)
	}
	// Add configuration reload hook
	cfgManager.AddOnChangeHook(&config.HookDefinition{
		Hook: mailSvc.InitializeAndReload,
	})
	// Save
	sv.mailSvc = mailSvc

	// Create lock distributor service
	ld, err := lockdistributor.NewService(
		lockdistributor.WithConfigProvider(func() *lockdistributorconfigmodels.LockDistributorConfig {
			return cfgManager.GetConfig().LockDistributor
		}),
		lockdistributor.WithDatabase(db),
		lockdistributor.WithLogger(logger),
	)
	if err != nil {
		logger.Fatal(err)

		return
	}
	// Initialize lock distributor
	err = ld.InitializeAndReload()
	// Check error
	if err != nil {
		logger.Fatal(err)
	}
	// Add configuration reload hook
	cfgManager.AddOnChangeHook(&config.HookDefinition{
		Hook: ld.InitializeAndReload,
	})
	// Save
	sv.ldSvc = ld

	// Get config
	cfg := cfgManager.GetConfig()
	// Initialize
	var amqpSvc amqpbusmessage.Service
	// Check if amqp have configuration set
	if cfg.AMQP != nil {
		// Create amqp bus message service
		amqpSvc, err = amqpbusmessage.NewService(
			amqpbusmessage.WithConfigProvider(func() *amqpconfigmodels.AMQPConfig { return cfgManager.GetConfig().AMQP }),
			amqpbusmessage.WithLogger(logger),
			amqpbusmessage.WithTracingService(tracingSvc),
			amqpbusmessage.WithSignalHandlerService(signalHandlerSvc),
			amqpbusmessage.WithMetricsService(metricsSvc),
		)
		if err != nil {
			logger.Fatal(err)

			return
		}
		// Connect
		err = amqpSvc.Connect()
		// Check error
		if err != nil {
			logger.Fatal(err)
		}
		// Add configuration reload hook
		cfgManager.AddOnChangeHook(&config.HookDefinition{
			Hook: amqpSvc.Reconnect,
		})
		// Register closing connections on system stop
		signalHandlerSvc.OnExit(func() {
			err2 := amqpSvc.Close()
			// Check error
			if err2 != nil {
				logger.Fatal(err2)
			}
		})
		// Register canceling consumers on SIGTERM or SIGINT
		signalHandlerSvc.OnSignal(syscall.SIGTERM, func() {
			err2 := amqpSvc.CancelAllConsumers()
			// Check error
			if err2 != nil {
				logger.Fatal(err2)
			}
		})
		signalHandlerSvc.OnSignal(syscall.SIGINT, func() {
			err2 := amqpSvc.CancelAllConsumers()
			// Check error
			if err2 != nil {
				logger.Fatal(err2)
			}
		})
	}
	// Save
	sv.amqpSvc = amqpSvc

	// Create authorization service
	authoSvc, err := authorization.NewService(
		authorization.WithConfigProvider(func() *opaconfigmodels.OPAServerAuthorization {
			return cfgManager.GetConfig().OPAServerAuthorization
		}),
	)
	if err != nil {
		logger.Fatal(err)

		return
	}
	// Save
	sv.authorizationSvc = authoSvc

	// Create authentication service
	authenticationSvc, err := authentication.NewService(
		authentication.WithConfigProvider(func() *oidcconfigmodels.OIDCAuthConfig {
			return cfgManager.GetConfig().OIDCAuthentication
		}),
	)
	if err != nil {
		logger.Fatal(err)

		return
	}
	// Save
	sv.authenticationSvc = authenticationSvc
}

func setupMandatoryServices(sv *services, configFolderPath string) {
	// Create new logger
	logger := log.NewLogger()
	// Save
	sv.logger = logger

	// Create configuration manager
	cfgManager := config.NewManager(logger)
	// Initialize once
	err := cfgManager.InitializeOnce()
	// Check error
	if err != nil {
		logger.Fatal(err)
	}

	// Load configuration
	err = cfgManager.Load(configFolderPath)
	// Check error
	if err != nil {
		logger.Fatal(err)
	}

	// Get configuration
	cfg := cfgManager.GetConfig()
	// Configure logger
	err = logger.Configure(cfg.Log.Level, cfg.Log.Format, cfg.Log.FilePath)
	// Check error
	if err != nil {
		logger.Fatal(err)
	}

	// Watch change for logger (special case)
	cfgManager.AddOnChangeHook(&config.HookDefinition{
		Hook: func() error {
			// Get configuration
			newCfg := cfgManager.GetConfig()
			// Configure logger
			err = logger.Configure(newCfg.Log.Level, newCfg.Log.Format, newCfg.Log.FilePath)
			// Check error
			if err != nil {
				return err
			}

			// Default
			return nil
		},
	})
	// Save
	sv.cfgManager = cfgManager

	// Getting version
	v := version.GetVersion()
	// Save
	sv.version = v
}
