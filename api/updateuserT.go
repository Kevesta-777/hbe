package main

import (
	"fmt"
	"log"

	"roomres/api/command"
	"roomres/api/config"

	"github.com/joho/godotenv"

	"roomres/api/db"
	// . "./model"
)

var test_email = "andrew@chak.com.au"
var test_loyalty_active = 100.23456

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	conf := config.LoadConfiguration("./config/config.json")
	fmt.Println("Load completed")

	fmt.Println("Connecting DB...")
	appDB := db.New(conf)
	defer appDB.Close()
	//update user with whitelist
	command.UpdateContacts(appDB, conf, "ALL")
	fmt.Println("Finished")

}
