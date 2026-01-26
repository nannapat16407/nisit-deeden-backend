package db

import (
	"gorm.io/gorm"
)

func ProvideDB(db *gorm.DB) *gorm.DB {
	return db
}