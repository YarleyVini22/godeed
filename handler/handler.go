package handler

import (
	"github.com/YarleyVini22/godeed.git/config"
	"gorm.io/gorm"
)

var (
	logger *config.Logger
	db     *gorm.DB
)

func InitHandler() {
	logger = config.GetLoggeer("handler")
	db = config.GetDB()

}
