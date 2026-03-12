package db

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/configs"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func ProvideGormDB(config *configs.Config) *gorm.DB {
	var postgresURI string

	if databaseURL := os.Getenv("DATABASE_URL"); databaseURL != "" {
		postgresURI = databaseURL
		log.Println("📦 Using DATABASE_URL from environment")
	} else {
		dbPort := config.PostgresPort
		if config.UseDocker {
			dbPort = "5432"
		}
		postgresURI = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable search_path=public TimeZone=Asia/Bangkok",
            config.PostgresHost, dbPort, config.PostgresUser, config.PostgresPassword, config.PostgresDB)
    }

	db, err := gorm.Open(postgres.Open(postgresURI), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
		SkipDefaultTransaction: true,
		PrepareStmt:           true,
	})

	if err != nil {
		panic(fmt.Errorf("failed to connect to database via GORM: %w", err))
	}

	sqlDB, _ := db.DB()
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	log.Println("🫙 Connected to Postgres via GORM")

	return db
}

func GetGormDB() *gorm.DB {
	config := configs.ProvideConfig()
	return ProvideGormDB(config)
}