package db

import (
	"fmt"

	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/postgres"
	"roomres/api/config"
)

func New(config *config.Config) (db *gorm.DB) {
	dbConf := config.Database
	args := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s", // sslmode=disable
		dbConf.Host,
		dbConf.Port,
		dbConf.User,
		dbConf.Password,
		dbConf.DBName)

	//fmt.Printf("DB connection %s", args)

	db, err := gorm.Open("postgres", args)

	//db.LogMode(true)

	if err != nil {
		panic(err)
	}

	//db.LogMode(true)

	return
}
