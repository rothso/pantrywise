package main

import (
	"context"
	"log"
	"net/http"
	"pantrywise/internal/config"
	"pantrywise/internal/db"
	"pantrywise/internal/food"
	"pantrywise/internal/grocery"
	pantry "pantrywise/internal/server"

	connectcors "connectrpc.com/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/rs/cors"
)

func main() {
	_ = godotenv.Load()
	cfg := config.Load()

	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	err = pool.Ping(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	queries := db.New(pool)

	srv := pantry.NewServer(
		&grocery.Repo{Queries: queries},
		&food.Repo{Queries: queries},
	)

	corsHandler := cors.New(cors.Options{
		AllowedOrigins: cfg.AllowedOrigins,
		AllowedMethods: connectcors.AllowedMethods(),
		AllowedHeaders: append(connectcors.AllowedHeaders(), "Authorization"),
		ExposedHeaders: connectcors.ExposedHeaders(),
		MaxAge:         7200,
	})

	log.Printf("Starting server on %s", cfg.Addr)
	err = http.ListenAndServe(cfg.Addr, corsHandler.Handler(srv))
	if err != nil {
		log.Fatal(err)
	}
}
