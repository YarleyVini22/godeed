package config

import (
	"fmt"

	"gorm.io/gorm"
)

var (
	db     *gorm.DB
	logger *Logger
)

func Init() error {
	var err error

	db, err = InitilizeSQLite()
	if err != nil {
		return fmt.Errorf("Error initializing SQLite: %v", err)
	}

	return nil

}
func GetDB() *gorm.DB {
	return db
}

func GetLoggeer(p string) *Logger {
	//Initialize Logger
	logger = NewLogger(p)

	return logger
}
