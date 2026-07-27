package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	core_config "github.com/GinciuuKitakaze/golang-todoapp/internal/core/config"
	core_hashing "github.com/GinciuuKitakaze/golang-todoapp/internal/core/hashing"
	core_jwt "github.com/GinciuuKitakaze/golang-todoapp/internal/core/jwt"
	core_logger "github.com/GinciuuKitakaze/golang-todoapp/internal/core/logger"
	core_pgx_pool "github.com/GinciuuKitakaze/golang-todoapp/internal/core/repository/postgres/pool/pgx"
	core_http_middleware "github.com/GinciuuKitakaze/golang-todoapp/internal/core/transport/http/middleware"
	core_http_server "github.com/GinciuuKitakaze/golang-todoapp/internal/core/transport/http/server"
	auth_postgres_repository "github.com/GinciuuKitakaze/golang-todoapp/internal/features/auth/repository/postgres"
	auth_service "github.com/GinciuuKitakaze/golang-todoapp/internal/features/auth/service"
	auth_transport_http "github.com/GinciuuKitakaze/golang-todoapp/internal/features/auth/transport/http"
	statistics_postgres_repository "github.com/GinciuuKitakaze/golang-todoapp/internal/features/statistics/repository/postgres"
	statistics_service "github.com/GinciuuKitakaze/golang-todoapp/internal/features/statistics/service"
	statistics_transport_http "github.com/GinciuuKitakaze/golang-todoapp/internal/features/statistics/transport/http"
	tasks_postgres_repository "github.com/GinciuuKitakaze/golang-todoapp/internal/features/tasks/repository/postgres"
	taksk_service "github.com/GinciuuKitakaze/golang-todoapp/internal/features/tasks/service"
	tasks_transport_http "github.com/GinciuuKitakaze/golang-todoapp/internal/features/tasks/transport/http"
	users_postgres_repository "github.com/GinciuuKitakaze/golang-todoapp/internal/features/users/repository/postgres"
	users_service "github.com/GinciuuKitakaze/golang-todoapp/internal/features/users/service"
	users_transport_http "github.com/GinciuuKitakaze/golang-todoapp/internal/features/users/transport/http"
	web_fs_repository "github.com/GinciuuKitakaze/golang-todoapp/internal/features/web/repository/file_system"
	web_service "github.com/GinciuuKitakaze/golang-todoapp/internal/features/web/service"
	web_transport_http "github.com/GinciuuKitakaze/golang-todoapp/internal/features/web/transport/http"
	"go.uber.org/zap"

	_ "github.com/GinciuuKitakaze/golang-todoapp/docs"
)

// @title       Golang Todo API
// @version     1.0
// @description Todo Application REST-API scheme
// @host        127.0.0.1:5050
// @BasePath    /api/v1
func main() {
	cfg := core_config.NewConfigMust()
	time.Local = cfg.TimeZone

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	logger, err := core_logger.NewLogger(core_logger.NewConfigMust())
	if err != nil {
		fmt.Println("failed to init application logger:", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Debug("application time zone", zap.Any("zone", time.Local))

	logger.Debug("initiazling postgres connection pool")
	pool, err := core_pgx_pool.NewPool(
		ctx,
		core_pgx_pool.NewConfigMust(),
	)
	if err != nil {
		logger.Fatal("failed to init postgres connection pool", zap.Error(err))
	}
	defer pool.Close()

	logger.Debug("initiazling hasher")
	bcrypt := core_hashing.NewBcrypt()

	logger.Debug("initiazling jwt manager")
	jwtManager := core_jwt.NewJWTManager(
		core_jwt.NewConfigMust(),
	)

	logger.Debug("initializing feature", zap.String("feature", "users"))
	usersRepositoru := users_postgres_repository.NewUsersRepository(pool)
	usersService := users_service.NewUsersService(usersRepositoru, bcrypt)
	usersTransportHTTP := users_transport_http.NewUsersHTTPHandler(usersService)

	logger.Debug("initializing feature", zap.String("feature", "tasks"))
	tasksRepository := tasks_postgres_repository.NewTasksRepository(pool)
	tasksService := taksk_service.NewTasksService(tasksRepository)
	tasksTransportHTTP := tasks_transport_http.NewTasksHTTPHandler(tasksService)

	logger.Debug("initializing feature", zap.String("feature", "statistics"))
	statisticsRepository := statistics_postgres_repository.NewStatisticsRepository(pool)
	statisticsService := statistics_service.NewStatisticsService(statisticsRepository)
	statisticsTransportHTTP := statistics_transport_http.NewStatisticsHTTPHandler(statisticsService)

	logger.Debug("initializing feature", zap.String("feature", "web"))
	webRepository := web_fs_repository.NewWebRepository()
	webSevice := web_service.NewWebService(webRepository)
	webTransportHttp := web_transport_http.NewWebHTTPHandler(webSevice)

	logger.Debug("initializing feature", zap.String("feature", "auth"))
	authRepositoru := auth_postgres_repository.NewAuthRepository(pool)
	authService := auth_service.NewAuthService(authRepositoru, bcrypt, jwtManager)
	authTransportHttp := auth_transport_http.NewAuthHTTPHandler(authService)

	logger.Debug("initializing HTTP server")
	httpConfig := core_http_server.NewConfigMust()
	httpServer := core_http_server.NewHTTPServer(
		httpConfig,
		logger,
		core_http_middleware.CORS(httpConfig.AllowedOrigins),
		//		core_http_middleware.JWTMiddleware(jwtManager, httpConfig.PublicRoutes),
		core_http_middleware.RequestID(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Trace(),
		core_http_middleware.Panic(),
	)
	usersRoutes := usersTransportHTTP.Routes()
	tasksRoutes := tasksTransportHTTP.Routes()
	statisticsRoutes := statisticsTransportHTTP.Routes()
	authRoutes := authTransportHttp.Routes()

	apiVersionRouterV1 := core_http_server.NewApiVersionRouter(core_http_server.ApiVersion1)
	apiVersionRouterV1.RegisterRoutes(usersRoutes...)
	apiVersionRouterV1.RegisterRoutes(tasksRoutes...)
	apiVersionRouterV1.RegisterRoutes(statisticsRoutes...)
	apiVersionRouterV1.RegisterRoutes(authRoutes...)

	/*
		Example of usage apiVersionRouterV2 with separate Middlwares

		 apiVersionRouterV2 := core_http_server.NewApiVersionRouter(
		 	core_http_server.ApiVersion2,
		 	core_http_middleware.Dummy("api v2 middleware"),
		 )
		apiVersionRouterV2.RegisterRoutes(usersRoutes...)
	*/

	httpServer.RegisterAPIRouters(
		apiVersionRouterV1,
		//		apiVersionRouterV2,
	)
	httpServer.RegisterRoutes(webTransportHttp.Routes()...)
	httpServer.RegisterSwagger()

	if err := httpServer.Run(ctx); err != nil {
		logger.Error("HTTP server run error", zap.Error(err))
	}

}
