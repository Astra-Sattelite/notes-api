package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"notes-api/docs"
	"notes-api/health"
	"notes-api/notes"
	"notes-api/rcache"
)

// @title   Notes API
// @version 1.0
// @BasePath /
func main() {
	ctx := context.Background()

	// .env
	if err := godotenv.Load(); err != nil {
		log.Fatal("loading .env: ", err)
	}
	dbCreds := os.Getenv("DB_CREDS")
	port := os.Getenv("PORT")
	if dbCreds == "" || port == "" {
		log.Fatal("DB_CREDS and PORT must be set in .env")
	}

	// Swagger info from .env
	if value := os.Getenv("SWAGGER_HOST"); value != "" {
		docs.SwaggerInfo.Host = value
	}

	// Postgres
	db, err := pgxpool.New(ctx, dbCreds)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(ctx); err != nil {
		log.Fatal("postgres: ", err)
	}
	log.Println("postgres connected")

	// Redis
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	defer rdb.Close()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatal("redis: ", err)
	}
	log.Println("redis connected")

	// Routes
	router := chi.NewRouter()

	notes.RegisterRoutes(router, db)
	health.RegisterRoutes(router, db)
	rcache.RegisterRoutes(router, rdb)

	// Swagger UI only in dev mode
	if os.Getenv("APP_ENV") == "dev" {
		router.Get("/swagger/*", httpSwagger.Handler(
			httpSwagger.URL("/swagger/doc.json"),
		))
		log.Println("swagger: http://localhost:" + port + "/swagger/index.html")
	}

	log.Println("listening on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}
