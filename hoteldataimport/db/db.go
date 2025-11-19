package db

import (
	"fmt"

	"roomres/hoteldataimport/config"

	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/postgres"
)

func New(config *config.Config) (db *gorm.DB) {
	dbConf := config.Database
	args := fmt.Sprintf(
		"host=%s port=%s user=%s dbname=%s sslmode=disable password=%s",
		dbConf.Host,
		dbConf.Port,
		dbConf.User,
		dbConf.DBName,
		dbConf.Password)

	db, err := gorm.Open("postgres", args)

	if err != nil {
		panic(err)
	}

	db.LogMode(false)

	return
}
