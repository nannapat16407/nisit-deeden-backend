package db

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/configs"
	"github.com/jackc/pgx/v5/pgxpool"
)

func ProvidePgxPool(ctx context.Context, config *configs.Config) *pgxpool.Pool {
	var postgresURI string

	// Check for DATABASE_URL environment variable (local development fallback)
	if databaseURL := os.Getenv("DATABASE_URL"); databaseURL != "" {
		postgresURI = databaseURL
		log.Println("📦 Using DATABASE_URL from environment")
	} else {
		// Use config-based connection (Docker or standard config)
		dbPort := config.PostgresPort
		if config.UseDocker {
			dbPort = "5432"
		}
		postgresURI = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s",
			config.PostgresHost, dbPort, config.PostgresUser, config.PostgresPassword, config.PostgresDB)
	}

	connConfig, err := pgxpool.ParseConfig(postgresURI)
	if err != nil {
		panic(fmt.Errorf("failed to parse database config: %w", err))
	}

	pgxPool, err := pgxpool.NewWithConfig(context.Background(), connConfig)
	if err != nil {
		panic(fmt.Errorf("failed to connect to database: %w", err))
	}

	// Connection Teardown
	conn, err := pgxPool.Acquire(ctx)
	if err != nil {
		panic(fmt.Errorf("failed to acquire connection: %w", err))
	}
	defer conn.Release()

	if err := conn.Conn().Ping(ctx); err != nil {
		panic(fmt.Errorf("failed to ping database: %w", err))
	}

	log.Println("🫙 Connected to Postgres")

	return pgxPool
}

func GetPgPool() *pgxpool.Pool {
	ctx := context.Background()
	config := configs.ProvideConfig()
	pool := ProvidePgxPool(ctx, config)
	return pool
}
