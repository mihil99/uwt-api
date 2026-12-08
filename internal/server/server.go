// Package server provides HTTP server initialization and dependency injection.
package server

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/exaring/otelpgx"
	gin "github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mihil99/uwt-api/internal/config"
	"github.com/mihil99/uwt-api/internal/handler/http"
	"github.com/mihil99/uwt-api/internal/platform/logging"
	"github.com/mihil99/uwt-api/internal/platform/obfuscation"
	"github.com/mihil99/uwt-api/internal/platform/telemetry"
	"github.com/mihil99/uwt-api/internal/repository/postgres"
	"github.com/mihil99/uwt-api/internal/service"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

// Create initializes and returns a configured Gin HTTP server.
// Sets up database connections, repositories, services, and routes.
// Configures ID obfuscation for security.
func Create() (*gin.Engine, *pgxpool.Pool, telemetry.ShutdownFunc, error) {
	logger := logging.New()
	logger.Info().Msg("Initializing server...")
	logger.Info().Msg("\tLoading config")
	cfg := config.Get()

	logger.Info().Msg("\tInitializing telemetry")
	telemetryShutdown, err := telemetry.Init(context.Background(), cfg.Telemetry)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to initialize telemetry: %w", err)
	}

	gin.SetMode(cfg.Environment)
	server := gin.Default()
	if cfg.Telemetry.Enabled {
		server.Use(otelgin.Middleware(cfg.Telemetry.ServiceName))
	}

	logger.Info().Msg("\tInitializing obfuscator")
	if err := obfuscation.InitObfuscator(cfg.Obfuscation.Prime, cfg.Obfuscation.Xor); err != nil {
		return nil, nil, nil, fmt.Errorf("failed to initialize obfuscator: %w", err)
	}
	logger.Info().Msg("\tConnecting to database")
	dbPoolCfg, err := pgxpool.ParseConfig(cfg.Database.ConnectionString)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to parse database connection configuration: %w", err)
	}
	if cfg.Telemetry.Enabled {
		dbPoolCfg.ConnConfig.Tracer = otelpgx.NewTracer()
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
		return nil, nil, nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	if cfg.Telemetry.Enabled {
		if err := otelpgx.RecordStats(dbPool); err != nil {
			logger.Warn().Err(err).Msg("failed to register pgx telemetry stats collector")
		}
	}

	readinessCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := verifyDatabaseReady(readinessCtx, dbPool); err != nil {
		dbPool.Close()
		return nil, nil, nil, err
	}

	workoutRepository := postgres.NewWorkoutRepository(dbPool)
	workoutItemRepository := postgres.NewWorkoutItemRepository(dbPool)
	trackedWorkoutRepository := postgres.NewTrackedWorkoutRepository(dbPool)
	trackedWorkoutItemRepository := postgres.NewTrackedWorkoutItemRepository(dbPool)
	setRepository := postgres.NewSetRepository(dbPool)
	workoutService := service.NewWorkoutService(dbPool, workoutRepository, workoutItemRepository, setRepository, logger)
	workoutItemService := service.NewWorkoutItemService(workoutItemRepository, logger)
	trackedWorkoutService := service.NewTrackedWorkoutService(dbPool, trackedWorkoutRepository, workoutItemRepository, trackedWorkoutItemRepository, logger)
	trackedWorkoutItemService := service.NewTrackedWorkoutItemService(trackedWorkoutItemRepository, trackedWorkoutRepository, workoutItemRepository, logger)
	setService := service.NewSetService(setRepository, logger)
	exerciseRepository := postgres.NewExerciseRepository(dbPool)
	exerciseService := service.NewExerciseService(exerciseRepository, logger)
	authRepository := postgres.NewAuthRepository(dbPool)
	userRepository := postgres.NewUserRepository(dbPool)
	userService := service.NewUserService(userRepository, logger)
	authService := service.NewAuthService(authRepository, userRepository, logger)
	http.RegisterRoutes(server, workoutService, workoutItemService, trackedWorkoutService, trackedWorkoutItemService, setService, exerciseService, authService, userService)
	return server, dbPool, telemetryShutdown, nil
}

func verifyDatabaseReady(ctx context.Context, dbPool *pgxpool.Pool) error {
	if err := dbPool.Ping(ctx); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	requiredTables := []string{
		"users",
		"refresh_tokens",
		"exercises",
		"images",
		"workouts",
		"workout_items",
		"workout_sets",
		"workout_sets_information",
		"tracked_workouts",
		"tracked_workout_items",
	}

	missingTables := make([]string, 0)
	for _, table := range requiredTables {
		var exists bool
		if err := dbPool.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, "public."+table).Scan(&exists); err != nil {
			return fmt.Errorf("failed to verify database schema: %w", err)
		}
		if !exists {
			missingTables = append(missingTables, table)
		}
	}
	if len(missingTables) > 0 {
		return fmt.Errorf(
			"database schema is not migrated; missing tables: %s. Run `make migrate-up` from the api directory",
			strings.Join(missingTables, ", "),
		)
	}
	return nil
}
