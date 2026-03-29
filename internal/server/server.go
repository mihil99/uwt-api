// Package server provides HTTP server initialization and dependency injection.
package server

import (
	"context"
	"time"

	gin "github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mihil99/uwt-api/internal/config"
	"github.com/mihil99/uwt-api/internal/handler/http"
	"github.com/mihil99/uwt-api/internal/platform/logging"
	"github.com/mihil99/uwt-api/internal/platform/obfuscation"
	"github.com/mihil99/uwt-api/internal/repository/postgres"
	"github.com/mihil99/uwt-api/internal/service"
)

// Create initializes and returns a configured Gin HTTP server.
// Sets up database connections, repositories, services, and routes.
// Configures ID obfuscation for security.
func Create() (*gin.Engine, *pgxpool.Pool) {
	logger := logging.New()
	logger.Info().Msg("Initializing server...")
	logger.Info().Msg("\tLoading config")
	cfg := config.Get()
	gin.SetMode(cfg.Environment)
	server := gin.Default()
	logger.Info().Msg("\tInitializing obfuscator")
	if err := obfuscation.InitObfuscator(cfg.Obfuscation.Prime, cfg.Obfuscation.Xor); err != nil {
		logger.Panic().Err(err).Msg("Failed to initialize obfuscator")
	}
	logger.Info().Msg("\tConnecting to database")
	dbPoolCfg, err := pgxpool.ParseConfig(cfg.Database.ConnectionString)
	if err != nil {
		logger.Panic().Err(err).Msg("Failed to parse database connection configuration")
	}

	// Tune pool sizes from config while keeping conservative defaults for lifetimes.
	maxConns := int32(cfg.Database.PoolSize)
	if maxConns <= 0 {
		maxConns = 10
	}
	dbPoolCfg.MaxConns = maxConns
	dbPoolCfg.MinConns = max(1, maxConns/4)
	dbPoolCfg.MaxConnLifetime = 30 * time.Minute
	dbPoolCfg.MaxConnIdleTime = 5 * time.Minute
	dbPoolCfg.HealthCheckPeriod = 1 * time.Minute

	dbPool, err := pgxpool.NewWithConfig(context.Background(), dbPoolCfg)
	if err != nil {
		logger.Panic().Err(err).Msg("Failed to connect to database")
	}
	//defer dbPool.Close()
	exerciseRepository := postgres.NewExerciseRepository(dbPool)
	exerciseService := service.NewExerciseService(exerciseRepository, logger)
	authRepository := postgres.NewAuthRepository(dbPool)
	userRepository := postgres.NewUserRepository(dbPool)
	authService := service.NewAuthService(authRepository, userRepository, logger)
	http.RegisterRoutes(server, &exerciseService, &authService)
	return server, dbPool
}
