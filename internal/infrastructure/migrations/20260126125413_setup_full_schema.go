package migrations

import (
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"gorm.io/gorm"
)

func init() {
	Migrations = append(Migrations, setupFullSchema)
}

var setupFullSchema = &Migration{
	Title: "20260126125413_setup_full_schema.go",
	Up: func(db *gorm.DB) error {
		db.Exec("SET search_path TO public")
		if err := db.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\" SCHEMA public;").Error; err != nil {
			return err
		}

        enumSQL := `
            DO $$ BEGIN
                IF NOT EXISTS (SELECT 1 FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace WHERE t.typname = 'ref_type' AND n.nspname = 'public') THEN
                    CREATE TYPE public.ref_type AS ENUM ('CAMPUS', 'FACULTY', 'DEPARTMENT');
                END IF;
                IF NOT EXISTS (SELECT 1 FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace WHERE t.typname = 'request_status' AND n.nspname = 'public') THEN
                    CREATE TYPE public.request_status AS ENUM (
                        'PENDING_HEAD', 'PENDING_VICEDEAN', 'PENDING_DEAN', 'PENDING_SD', 
                        'PENDING_COMMITTEE', 'PENDING_PRESIDENT', 'NEEDS_DOCS', 
                        'REJECTED_BY_HEAD', 'REJECTED_BY_VICEDEAN', 'REJECTED_BY_DEAN', 'REJECTED_BY_COMMITTEE', 'COMPLETED'
                    );
                END IF;
            END $$;
        `
        if err := db.Exec(enumSQL).Error; err != nil {
            return err
        }

		db.Config.DisableForeignKeyConstraintWhenMigrating = true

		return db.AutoMigrate(
			&models.Campus{},
			&models.Role{},
			&models.Period{},
			&models.Faculty{},
			&models.Department{},
			&models.User{},
			&models.Award{},
			&models.Request{},
			&models.Attachment{},
			&models.ApproveLog{},
			&models.Announcement{},
		)
	},
	Down: func(db *gorm.DB) error {
		db.Exec("SET search_path TO public")
		return db.Migrator().DropTable(
			"ApproveLog", "Attachment", "Request", "Award", 
			"User", "Department", "Faculty", "Period", "Role", "Campus",
		)
	},
}