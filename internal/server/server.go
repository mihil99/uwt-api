// Package server provides HTTP server initialization and dependency injection.
package server

import (
	"context"
	"fmt"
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
func Create() (*gin.Engine, *pgxpool.Pool, error) {
	logger := logging.New()
	logger.Info().Msg("Initializing server...")
	logger.Info().Msg("\tLoading config")
	cfg := config.Get()
	gin.SetMode(cfg.Environment)
	server := gin.Default()
	logger.Info().Msg("\tInitializing obfuscator")
	if err := obfuscation.InitObfuscator(cfg.Obfuscation.Prime, cfg.Obfuscation.Xor); err != nil {
		return nil, nil, fmt.Errorf("failed to initialize obfuscator: %w", err)
	}
	logger.Info().Msg("\tConnecting to database")
	dbPoolCfg, err := pgxpool.ParseConfig(cfg.Database.ConnectionString)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse database connection configuration: %w", err)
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
		return nil, nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	//defer dbPool.Close()
	workoutRepository := postgres.NewWorkoutRepository(dbPool)
	workoutItemRepository := postgres.NewWorkoutItemRepository(dbPool)
	trackedWorkoutRepository := postgres.NewTrackedWorkoutRepository(dbPool)
	trackedWorkoutItemRepository := postgres.NewTrackedWorkoutItemRepository(dbPool)
	setRepository := postgres.NewSetRepository(dbPool)
	workoutService := service.NewWorkoutService(dbPool, workoutRepository, workoutItemRepository, setRepository, logger)
	workoutItemService := service.NewWorkoutItemService(workoutItemRepository, logger)
	trackedWorkoutService := service.NewTrackedWorkoutService(dbPool, trackedWorkoutRepository, workoutItemRepository, trackedWorkoutItemRepository, logger)
	setService := service.NewSetService(setRepository, logger)
	exerciseRepository := postgres.NewExerciseRepository(dbPool)
	exerciseService := service.NewExerciseService(exerciseRepository, logger)
	authRepository := postgres.NewAuthRepository(dbPool)
	userRepository := postgres.NewUserRepository(dbPool)
	authService := service.NewAuthService(authRepository, userRepository, logger)
	http.RegisterRoutes(server, workoutService, workoutItemService, trackedWorkoutService, setService, exerciseService, authService)
	return server, dbPool, nil
}
