package server

import (
	"context"
	"math/big"

	"github.com/c2h5oh/hide"
	gin "github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mihil99/uwt-api/internal/handler/http"
	"github.com/mihil99/uwt-api/internal/repository/postgres"
	"github.com/mihil99/uwt-api/internal/service"
)

func Create() *gin.Engine {
	server := gin.Default()
	hide.Default.SetUint64(big.NewInt(2860486313))
	hide.Default.SetXor(big.NewInt(9823475029))
	server.GET("/", func(c *gin.Context) {
		c.String(200, "Hi!\n")
	})
	dbPool, err := pgxpool.New(context.Background(), "REDACTED_DATABASE_URL")
	if err != nil {
		panic(err)
	}
	exerciseRepository := postgres.NewExerciseRepository(dbPool)
	exerciseService := service.NewExerciseService(exerciseRepository)
	http.RegisterRoutes(server, &exerciseService)
	return server
}
