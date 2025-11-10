// Package server provides HTTP server initialization and dependency injection.
package server

import (
	"context"
	"math/big"

	"github.com/c2h5oh/hide"
	gin "github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mihil99/uwt-api/internal/config"
	"github.com/mihil99/uwt-api/internal/handler/http"
	"github.com/mihil99/uwt-api/internal/repository/postgres"
	"github.com/mihil99/uwt-api/internal/service"
)

// Create initializes and returns a configured Gin HTTP server.
// Sets up database connections, repositories, services, and routes.
// Configures ID obfuscation for security.
func Create() *gin.Engine {
	cfg := config.Get()
	server := gin.Default()
	err := hide.Default.SetUint64(big.NewInt(int64(cfg.Obfuscation.Prime)))
	if err != nil {
		return nil
	}
	err = hide.Default.SetXor(big.NewInt(int64(cfg.Obfuscation.Xor)))
	if err != nil {
		return nil
	}
	dbPool, err := pgxpool.New(context.Background(), cfg.Database.ConnectionString)
	if err != nil {
		panic(err)
	}
	exerciseRepository := postgres.NewExerciseRepository(dbPool)
	exerciseService := service.NewExerciseService(exerciseRepository)
	authRepository := postgres.NewAuthRepository(dbPool)
	userRepository := postgres.NewUserRepository(dbPool)
	authService := service.NewAuthService(authRepository, userRepository)
	http.RegisterRoutes(server, &exerciseService, &authService)
	return server
}
