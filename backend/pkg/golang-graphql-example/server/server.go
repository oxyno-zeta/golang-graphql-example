package server

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"emperror.dev/errors"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/gin-contrib/gzip"
	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
	"github.com/microcosm-cc/bluemonday"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"

	gqlgraphql "github.com/99designs/gqlgen/graphql"
	gqlerrorcode "github.com/99designs/gqlgen/graphql/errcode"
	gqlplayground "github.com/99designs/gqlgen/graphql/playground"
	helmet "github.com/danielkov/gin-helmet/ginhelmet"

	correlationid "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/common/correlation-id"
	cerrors "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/common/errors"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/common/utils"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/log"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/server/graphql"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/server/graphql/dataloaders"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/server/graphql/generated"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/server/graphql/model"
	gutils "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/server/graphql/utils"
	serverconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/server/models/config"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/tracing"
)

const GraphqlComplexityLimit = 2000

var StaticFiles = "static/*.html"

type Server struct {
	*serverOptions
	server       *http.Server
	handler      http.Handler
	ugcPolicy    *bluemonday.Policy
	strictPolicy *bluemonday.Policy
}

func (svr *Server) GenerateServer() error {
	cfg := svr.ConfigProvider()
	if cfg == nil {
		return errors.New("public server configuration is missing")
	}

	router, err := svr.generateRouter(cfg)
	if err != nil {
		return err
	}

	svr.handler = router
	svr.server = &http.Server{
		Addr: cfg.ListenAddr + ":" + strconv.Itoa(cfg.Port),
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			svr.handler.ServeHTTP(w, r)
		}),
		// Limit the time to read request headers.
		ReadHeaderTimeout: 10 * time.Second, //nolint:mnd // Kept next to the server setup.
	}

	return nil
}

// Reload rebuilds the public router from the current settings.
// A failed rebuild leaves the previous router in service.
func (svr *Server) Reload() error {
	cfg := svr.ConfigProvider()
	if cfg == nil {
		return errors.New("public server configuration is missing")
	}

	router, err := svr.generateRouter(cfg)
	if err != nil {
		return err
	}

	svr.handler = router
	svr.Logger.Info("Server handler reloaded")

	return nil
}

func (svr *Server) generateRouter(cfg *serverconfigmodels.ServerConfig) (http.Handler, error) {
	// Set release mod
	gin.SetMode(gin.ReleaseMode)
	// Create router
	router := gin.New()
	// Manage no route
	router.NoRoute(func(c *gin.Context) {
		// Create not found error
		err := cerrors.NewNotFoundError("404 not found")

		// Answer
		utils.AnswerWithError(c, err)
	})
	// Add middlewares

	// Check if compress if enabled
	if cfg.Compress != nil && cfg.Compress.Enabled {
		router.Use(gzip.Gzip(gzip.DefaultCompression))
	}
	// Recover any panic in router
	// Force the first parameter to nil to avoid any log
	router.Use(gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, errI any) {
		// Get logger
		logger := log.GetLoggerFromGin(c)

		var err error
		// Cast err as error
		err, ok := errI.(error)
		// Check if cast was ok to wrap it in basic error
		// If not, stringify it
		if ok {
			err = cerrors.NewInternalServerErrorWithError(err)
		} else {
			err = cerrors.NewInternalServerError(fmt.Sprintf("%+v", errI))
		}
		// Log
		logger.Error(err)
		// Answer
		utils.AnswerWithError(c, err)
	}))
	router.Use(svr.SignalHandlerService.ActiveRequestCounterMiddleware([]string{}))
	router.Use(correlationid.HTTPMiddleware(svr.Logger))
	router.Use(svr.TracingService.HTTPMiddlewareList(correlationid.GetFromContext)...)
	router.Use(log.Middleware(svr.Logger, correlationid.GetFromGin, tracing.GetTraceIDFromContext))
	router.Use(svr.MetricsService.Instrument("business", true))
	// Add helmet for security
	router.Use(helmet.Default())
	// Add cors if configured
	err := manageCORS(router, cfg)
	// Check error
	if err != nil {
		return nil, err
	}

	// Create api prefix path regexp
	apiReg := regexp.MustCompile("^/api")

	// Add authentication middleware if configuration exists
	if svr.AuthenticationEnabled() {
		// Add endpoints
		err := svr.AuthenticationService.OIDCEndpoints(router)
		// Check error
		if err != nil {
			return nil, errors.WithStack(err)
		}

		// Add authentication middleware
		router.Use(svr.AuthenticationService.Middleware([]*regexp.Regexp{apiReg}))
	}

	// Integrate graphql dataloaders
	router.Use(dataloaders.Middleware(svr.BusinessServices))
	// Add graphql endpoints
	router.POST("/api/graphql", svr.graphqlHandler(cfg.DisableGraphqlLogging))
	router.GET("/api/graphql", gin.WrapH(gqlplayground.Handler("GraphQL", "/api/graphql")))

	// Add gin html files for answer
	router.LoadHTMLGlob(StaticFiles)
	// Add static files
	router.Use(static.Serve("/", static.LocalFile("static/", true)))
	// Add specialized support for SPA based UI
	router.Use(func(c *gin.Context) {
		// Check if patch isn't matching api based prefix
		if !apiReg.MatchString(c.Request.RequestURI) {
			// Answer with index.html to all possible path
			c.HTML(http.StatusOK, "index.html", nil)
			c.Abort()
		}
	})

	return router, nil
}

func (svr *Server) Listen() error {
	svr.Logger.Infof("Server listening on %s", svr.server.Addr)
	err := svr.server.ListenAndServe()
	// Check error
	if err != nil {
		return errors.WithStack(err)
	}

	// Default
	return nil
}

// Defining the Graphql handler.
func (svr *Server) graphqlHandler(disableLogging bool) gin.HandlerFunc {
	// NewExecutableSchema and Config are in the generated.go file
	// Resolver is in the resolver.go file
	h := handler.New(generated.NewExecutableSchema(generated.Config{
		Resolvers: &graphql.Resolver{
			BusiServices: svr.BusinessServices,
			UGCPolicy:    svr.ugcPolicy,
			StrictPolicy: svr.strictPolicy,
		},
		Complexity: generated.ComplexityRoot{
			Mutation: struct {
				CloseTodo  func(childComplexity int, todoID string) int
				CreateTodo func(childComplexity int, input model.NewTodo) int
				UpdateTodo func(childComplexity int, input *model.UpdateTodo) int
			}{
				CloseTodo: func(childComplexity int, _ string) int {
					return gutils.CalculateMutationComplexity(childComplexity)
				},
				CreateTodo: func(childComplexity int, _ model.NewTodo) int {
					return gutils.CalculateMutationComplexity(childComplexity)
				},
				UpdateTodo: func(childComplexity int, _ *model.UpdateTodo) int {
					return gutils.CalculateMutationComplexity(childComplexity)
				},
			},
		},
	}))

	h.AddTransport(transport.Websocket{
		KeepAlivePingInterval: 10 * time.Second, //nolint:mnd
	})
	h.AddTransport(transport.Options{})
	h.AddTransport(transport.GET{})
	h.AddTransport(transport.POST{})
	h.AddTransport(transport.MultipartForm{})

	h.SetQueryCache(lru.New[*ast.QueryDocument](1000)) //nolint:mnd

	h.Use(extension.Introspection{})
	h.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100), //nolint:mnd
	})
	h.Use(svr.TracingService.GraphqlMiddleware())
	h.Use(svr.MetricsService.GraphqlMiddleware())
	h.Use(extension.FixedComplexityLimit(GraphqlComplexityLimit))

	if !disableLogging {
		h.AroundRootFields(log.GraphqlAroundRootFieldsMiddleware())
		h.AroundFields(log.GraphqlAroundFieldsMiddleware())
	}

	h.SetErrorPresenter(func(ctx context.Context, err error) *gqlerror.Error {
		// Get logger
		logger := log.GetLoggerFromContext(ctx)
		// Initialize potential generic error
		var err2 *cerrors.GenericError
		// Initialize gqlparser error
		var err3 *gqlerror.Error
		// Get generic error if available
		if errors.As(err, &err2) {
			// Log error generic error
			logger.Error(err2)
			// Return graphql error
			return &gqlerror.Error{
				Path:       gqlgraphql.GetPath(ctx),
				Extensions: err2.Extensions(),
				Message:    err2.PublicMessage(),
			}
		} else if errors.As(err, &err3) && err3.Extensions != nil && err3.Extensions["code"] == gqlerrorcode.ValidationFailed {
			// This case is for GraphQL validation failed.
			// This can arrive when a user send a request with a unknown field or if types are wrong.
			// Log error generic error
			logger.WithError(errors.WithStack(err3)).Warn(err3)
			// Return graphql error
			return err3
		}

		// Not a managed error. Manage it as internal server error
		// Wrap it as an internal server error
		err4 := cerrors.NewInternalServerErrorWithError(err)
		// Log
		logger.Error(err4)
		// Return new built error
		return &gqlerror.Error{
			Path:       gqlgraphql.GetPath(ctx),
			Extensions: err4.Extensions(),
			Message:    err4.PublicMessage(),
			Locations:  err3.Locations,
			Rule:       err3.Rule,
		}
	})
	h.SetRecoverFunc(func(ctx context.Context, errI any) (userMessage error) {
		// Get logger
		logger := log.GetLoggerFromContext(ctx)

		var err error
		// Cast err as error
		err, ok := errI.(error)
		// Check if cast was ok to wrap it in basic error
		// If not, stringify it
		if ok {
			err = cerrors.NewInternalServerErrorWithError(err)
		} else {
			err = cerrors.NewInternalServerError(fmt.Sprintf("%+v", errI))
		}
		// Log
		logger.Error(err)

		return err
	})

	return gin.WrapH(h)
}
