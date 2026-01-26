package migrations

import (
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"gorm.io/gorm"
)

func init() {
	Migrations = append(Migrations, setupFullSchema)
}

var setupFullSchema = &Migration{
	Title: "20260126125413_setup_full_schema.go",
	Up: func(db *gorm.DB) error {
		if err := db.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\";").Error; err != nil {
			return err
		}

		return db.AutoMigrate(
			&models.Department{},
			&models.DepartmentRole{},
			&models.User{},
			&models.AwardType{},
			&models.WorkFlow{},
			&models.WorkFlowApprover{},
			&models.Document{},
			&models.Request{},
			&models.RequestDocument{},
			&models.RequestApproval{},
		)
	},
	Down: func(db *gorm.DB) error {
		return db.Migrator().DropTable(
			&models.RequestApproval{},
			&models.RequestDocument{},
			&models.Request{},
			&models.Document{},
			&models.WorkFlowApprover{},
			&models.WorkFlow{},
			&models.AwardType{},
			&models.User{},
			&models.DepartmentRole{},
			&models.Department{},
		)
	},
}