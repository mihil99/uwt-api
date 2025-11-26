// Package server provides HTTP server initialization and dependency injection.
package server

import (
	"context"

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
	cfg := config.Get()
	gin.SetMode(cfg.Environment)
	server := gin.Default()
	if err := obfuscation.InitObfuscator(cfg.Obfuscation.Prime, cfg.Obfuscation.Xor); err != nil {
		panic("failed to initialize obfuscator: " + err.Error())
	}
	dbPool, err := pgxpool.New(context.Background(), cfg.Database.ConnectionString)
	if err != nil {
		panic("failed to connect to database: " + err.Error())
	}
	logger := logging.New()
	//defer dbPool.Close()
	exerciseRepository := postgres.NewExerciseRepository(dbPool)
	exerciseService := service.NewExerciseService(exerciseRepository, logger)
	authRepository := postgres.NewAuthRepository(dbPool)
	userRepository := postgres.NewUserRepository(dbPool)
	authService := service.NewAuthService(authRepository, userRepository, logger)
	http.RegisterRoutes(server, &exerciseService, &authService)
	return server, dbPool
}
