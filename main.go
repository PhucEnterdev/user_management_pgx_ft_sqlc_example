package main

import (
	"context"
	"log"
	"time"

	"enterdev.com.vn/internal/config"
	"enterdev.com.vn/internal/db/sqlc"
	"enterdev.com.vn/internal/handler"
	"enterdev.com.vn/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/lib/pq"
	"github.com/lpernett/godotenv"
)

var (
	DB *sqlc.Queries
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println(".env file not found")
	}

	dns := config.NewConfig().DNS()
	conf, err := pgxpool.ParseConfig(dns)
	if err != nil {
		log.Printf("error parsing DB config: %v", err)
	}

	conf.MaxConns = 50
	conf.MinConns = 5
	conf.MaxConnLifetime = 30 * time.Minute
	conf.MaxConnIdleTime = 5 * time.Minute

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	dbPool, err := pgxpool.NewWithConfig(ctx, conf)
	if err != nil {
		log.Printf("error creating DB pool: %v", err)
	}

	DB = sqlc.New(dbPool)

	if err := dbPool.Ping(ctx); err != nil {
		log.Printf("db ping error: %v", err)
	}

	log.Println("Connected to DB")

	server := gin.Default()

	userRepo := repository.NewSQLRepositoryUser(DB)
	userHandler := handler.NewUserHandler(userRepo)

	server.POST("/api/v1/users", userHandler.CreateUser)
	server.GET("/api/v1/users/:id", userHandler.GetUserByID)
	server.PUT("/api/v1/users/:id", userHandler.UpdateUserByID)
	server.DELETE("/api/v1/users/:id", userHandler.DeleteUserByID)

	server.Run(":7979")
}
