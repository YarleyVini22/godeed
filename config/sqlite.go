package config

import (
	"os"

	"github.com/YarleyVini22/godeed.git/schemas"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func InitilizeSQLite() (*gorm.DB, error) {
	logger := GetLoggeer("sqlite")
	dbPath := "./db/main.db"

	//Check if database file exists
	_, err := os.Stat(dbPath)
	if os.IsNotExist(err) {
		logger.Infof("Database file does not exist, creating new database at %s", dbPath)

		//create the database file and directories if they don't exist
		err = os.MkdirAll("./db", os.ModePerm)
		if err != nil {
			logger.Errorf("Error creating database directory: %v", err)

			return nil, err
		}
		
		file, err := os.Create(dbPath)
		if err != nil {
			logger.Errorf("Error creating database file: %v", err)

			return nil, err
		}
		file.Close()
	}

	//Crete DB and connect
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		logger.Errorf("sqlite opening error: %v", err)

		return nil, err
	}

	//Migrate the schema
	err = db.AutoMigrate(&schemas.Opening{})
	if err != nil {
		logger.Errorf("sqlite automigration error: %v", err)

		return nil, err
	}

	return db, nil
}
