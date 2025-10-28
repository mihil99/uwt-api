package server

import (
	"context"

	gin "github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mihil99/uwt-api/internal/handler/http"
	"github.com/mihil99/uwt-api/internal/repository/postgres"
	"github.com/mihil99/uwt-api/internal/service"
)

func Create() *gin.Engine {
	server := gin.Default()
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
