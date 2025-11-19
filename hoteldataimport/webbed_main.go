package main

import (
	"fmt"
	"os"

	"roomres/hoteldataimport/config"
	"roomres/hoteldataimport/db"
	"roomres/hoteldataimport/utils"
	"roomres/hoteldataimport/webbed"
)

func main() {
	if len(os.Args) == 1 {
		fmt.Printf(`Available params : "destination", "meal", "resort", "transfer", "hotel"`)
		return
	}
	param := os.Args[1]
	availableParams := []string{"destination", "destination", "meal", "resort", "transfer", "hotel"}
	if utils.Find(availableParams, param) == -1 {
		fmt.Printf("Wrong input\n ")
		return
	}

	// Load configuration
	conf := config.LoadConfiguration("./config/config.json")

	appDB := db.New(conf)

	appDB.AutoMigrate(
		&webbed.WebBed_Destination{},
		&webbed.WebBed_Meal{},
		&webbed.WebBed_Transfer{},
		&webbed.WebBed_Resort{},
		&webbed.WebBed_Hotel{},
	)

	//webbedClient := webbed.InitClient(appDB, "TestRoomRes", "NewTest1234")
	webbedClient := webbed.InitClient(appDB, "roomresXML", "enTtGMuEUgnYVeMx")

	if param == "destination" {
		//Init destination data
		err := webbedClient.ProcessDestinations()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		fmt.Printf("Destination data saved successfully\n")
	} else if param == "transfer" {
		//Init availability data
		err := webbedClient.ProcessTransfers()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		fmt.Printf("Transfer data saved successfully\n")
	} else if param == "meal" {
		//Init meal data
		err := webbedClient.ProcessMeals()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		fmt.Printf("meal data saved successfully\n")
	} else if param == "resort" {
		//Init country data
		err := webbedClient.ProcessResorts()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		fmt.Printf("Resort data saved successfully\n")
	} else if param == "hotel" {
		//Init hotelComplete data
		err := webbedClient.ProcessHotels()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		fmt.Printf("Hotel data saved successfully\n")
	}
}
