package main

import (
	"context"
	"log"
	"net/http"

	"base-backend/internal/auth"
	"base-backend/internal/chat"
	"base-backend/internal/config"
	httpapi "base-backend/internal/http"
	"base-backend/internal/store/postgres"
	"base-backend/internal/store/redis"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	db, err := postgres.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("PostgreSQL: ", err)
	}
	defer db.Close()
	if _, err := db.ExecContext(context.Background(), `CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		email TEXT NOT NULL UNIQUE,
		username TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`); err != nil {
		log.Fatal("PostgreSQL migration: ", err)
	}

	redisClient := redis.NewClient(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	defer redisClient.Close()
	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		log.Fatal("Redis: ", err)
	}

	userStore := postgres.NewUserStore(db)
	refreshStore := redis.New(redisClient)
	authService := auth.New(cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL, userStore, refreshStore)
	chatService := chat.New()
	server := httpapi.New(cfg, authService, chatService)

	log.Printf("Go API listening on %s", cfg.Addr)
	if err := http.ListenAndServe(cfg.Addr, server.Handler()); err != nil {
		log.Fatal(err)
	}
}
