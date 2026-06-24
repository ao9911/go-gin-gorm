package dao

import (
	"github.com/ao9911/go-gin-gorm/model"
	"github.com/ao9911/go-gin-gorm/pkg/log"
	"gorm.io/gorm"
)

func InitTables(db *gorm.DB) {
	err := db.AutoMigrate(
		&model.User{},
		// add more tables here if needed
	)
	if err != nil {
		log.Errorf("InitTables error %v", err)
	}
}
