package migrations

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/configs"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/internal/infrastructure/db"
	"github.com/iancoleman/strcase"
	"gorm.io/gorm"
)

type Migration struct {
	Title string
	Up    func(*gorm.DB) error
	Down  func(*gorm.DB) error
}

var Migrations []*Migration

func MigrateSchema() {
	cfg := configs.ProvideConfig()
	gormDB := db.GetGormDB()

	if gormDB == nil {
		panic("gormDB is nil")
	}

	err := gormDB.Exec(fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s;", cfg.Schema)).Error
	if err != nil {
		panic(err)
	}

	log.Printf("🏗️ Schema %s migrated successfully", cfg.Schema)
}

func MakeMigration(migrationFilename *string) {
	formattedFilename := time.Now().Format("20060102150405") + "_" + *migrationFilename + ".go"
	filepath := "internal/infrastructure/migrations/" + formattedFilename

	migrationVarName := strcase.ToLowerCamel(strings.ReplaceAll(*migrationFilename, "_", " "))

	formattedTemplate := strings.Replace(migrationTemplate, "<migration_name>", migrationVarName, -1)
	formattedTemplate = strings.Replace(formattedTemplate, "<filename>", formattedFilename, -1)

	_, err := os.Create(filepath)
	if err != nil {
		panic(err)
	}

	err = os.WriteFile(filepath, []byte(formattedTemplate), 0)
	if err != nil {
		panic(err)
	}

	log.Printf("📁 Migration file %s created successfully", formattedFilename)
}

const migrationTemplate = `
package migrations

import (
    "gorm.io/gorm"
)

func init() {
    Migrations = append(Migrations, <migration_name>)
}

var <migration_name> = &Migration{
    Title: "<filename>",
    Up: func(db *gorm.DB) error {
        return db.Exec("").Error
    },
    Down: func(db *gorm.DB) error {
        return db.Exec("").Error
    },
}
`

func MigrateUp() {
	gormDB := db.GetGormDB()
	if gormDB == nil {
		panic("gormDB is nil")
	}

	err := gormDB.Exec(`CREATE TABLE IF NOT EXISTS migrations (
            id SERIAL PRIMARY KEY,
            title VARCHAR(255) NOT NULL,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
            UNIQUE (title)
        );`).Error
	if err != nil {
		panic(err)
	}

	var executedTitles []string
	err = gormDB.Raw("SELECT title FROM migrations ORDER BY title;").Scan(&executedTitles).Error
	if err != nil {
		panic(err)
	}

	executedMigrations := make(map[string]struct{})
	for _, title := range executedTitles {
		executedMigrations[title] = struct{}{}
	}

	for _, migration := range Migrations {
		if _, exists := executedMigrations[migration.Title]; !exists {
			log.Printf("🚀 Migrating up %s ...", migration.Title)
			
			tx := gormDB.Begin()
			
			if err := migration.Up(tx); err != nil {
				tx.Rollback()
				panic(err)
			}

			if err := tx.Exec("INSERT INTO migrations (title) VALUES (?);", migration.Title).Error; err != nil {
				tx.Rollback()
				panic(err)
			}

			tx.Commit()
		}
	}
}

func MigrateDown(step int) {
	gormDB := db.GetGormDB()

	var executedMigrations []string
	err := gormDB.Raw("SELECT title FROM migrations ORDER BY title DESC;").Scan(&executedMigrations).Error
	if err != nil {
		panic(err)
	}

	if step > len(executedMigrations) {
		step = len(executedMigrations)
	}

	for i := 0; i < step; i++ {
		for _, migration := range Migrations {
			if migration.Title == executedMigrations[i] {
				log.Printf("🔙 Migrating down %s ...", migration.Title)
				
				tx := gormDB.Begin()
				
				if err := migration.Down(tx); err != nil {
					tx.Rollback()
					panic(err)
				}

				if err := tx.Exec("DELETE FROM migrations WHERE title = ?;", migration.Title).Error; err != nil {
					tx.Rollback()
					panic(err)
				}
				
				tx.Commit()
				break
			}
		}
	}
}

func MigrateReset() {
	gormDB := db.GetGormDB()
	if gormDB == nil {
		panic("gormDB is nil")
	}

	err := gormDB.Exec(fmt.Sprintf(
		"DROP SCHEMA IF EXISTS %s CASCADE;",
		configs.ProvideConfig().Schema,
	)).Error
	
	if err != nil {
		panic(err)
	}

	log.Printf("🔥 Schema %s reset successfully", configs.ProvideConfig().Schema)
}