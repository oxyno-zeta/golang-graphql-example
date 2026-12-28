package main

import (
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/config"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/server"
	serverconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/server/models/config"
)

var serverTarget = &targetDefinition{
	Run:         serverTargetRun,
	Primary:     false,
	InAllTarget: true,
}

func serverTargetRun(_ []string, sv *services) {
	svr, err := server.NewServer(
		server.WithConfigProvider(func() *serverconfigmodels.ServerConfig { return sv.cfgManager.GetConfig().Server }),
		server.WithLogger(sv.logger),
		server.WithMetricsService(sv.metricsSvc),
		server.WithTracingService(sv.tracingSvc),
		server.WithBusinessServices(sv.busServices),
		server.WithAuthentication(sv.authenticationSvc, func() bool { return sv.cfgManager.GetConfig().OIDCAuthentication != nil }),
		server.WithSignalHandlerService(sv.signalHandlerSvc),
	)
	if err != nil {
		sv.logger.Fatal(err)

		return
	}

	if err = svr.GenerateServer(); err != nil {
		sv.logger.Fatal(err)

		return
	}

	sv.cfgManager.AddOnChangeHook(&config.HookDefinition{Hook: svr.Reload})

	// Generate internal server
	intSvr, err := GenerateInternalServer(sv)
	if err != nil {
		sv.logger.Fatal(err)
	}

	// Start server in routine
	go func() {
		err2 := svr.Listen()
		// Check error
		if err2 != nil {
			sv.logger.Fatal(err2)
		}
	}()

	// Start internal server
	err = intSvr.Listen()
	// Check error
	if err != nil {
		sv.logger.Fatal(err)
	}
}
