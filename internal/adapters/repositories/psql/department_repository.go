package psql

import (
	"gorm.io/gorm"
)

type DepartmentRepository struct {
	db *gorm.DB
}

func ProvideDepartmentRepository(db *gorm.DB) *DepartmentRepository {
	return &DepartmentRepository{
		db: db,
	}
}