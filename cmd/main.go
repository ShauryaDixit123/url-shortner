package main

import (
	"assgn/core/handlers"
	urlMapRepository "assgn/core/repos/url_map"
	urlMapService "assgn/core/services/url_map"
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatalf(err.Error())
	}
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		log.Fatal("DATABASE_URL environment variable not set")
	}
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		panic(err)
	}
	if err := db.Ping(); err != nil {
		panic(err)
	}
	defer db.Close()
	r := gin.Default()
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})
	dependencyInjection(db, r)
	r.Run()
}

func dependencyInjection(
	db *sql.DB,
	router *gin.Engine,
) {
	urlRepository := urlMapRepository.NewRepository(db)
	urlService := urlMapService.NewService(urlRepository)
	urlMapHandler := handlers.New(urlService)
	handlers.GroupRoutes(router, urlMapHandler)
}

// migrations run and rate limiting
