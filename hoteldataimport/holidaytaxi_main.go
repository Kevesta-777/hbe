package main

import (
	"fmt"
	"os"

	"roomres/hoteldataimport/config"
	"roomres/hoteldataimport/db"
	"roomres/hoteldataimport/transfer"
)

func main() {
	if len(os.Args) == 1 {
		fmt.Printf(`"Wrong input\nAvailable params : destination "`)
		return
	}
	param := os.Args[1]
	if param != "destination" {
		fmt.Printf("Wrong input\nAvailable params : destination ")
		return
	}

	// Load configuration
	conf := config.LoadConfiguration("./config/config.json")

	appDB := db.New(conf)

	appDB.AutoMigrate(
		//gta tables
		&transfer.Transfer_Destination{},
	)

	transferClient := transfer.InitClient(appDB, "af16bd7f50e4f610af867406", "ROOMRES")
	if param == "destination" {
		//Init country data
		transferClient.ProcessDestinations()

		fmt.Printf("Destination data saved successfully\n")
	}
}
