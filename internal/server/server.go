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

func Create() *gin.Engine {
	cfg := config.Get()
	server := gin.Default()
	hide.Default.SetUint64(big.NewInt(int64(cfg.Obfuscation.Prime)))
	hide.Default.SetXor(big.NewInt(int64(cfg.Obfuscation.Xor)))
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
