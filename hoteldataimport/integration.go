package main

import (
	"fmt"
	"os"

	"roomres/hoteldataimport/config"
	"roomres/hoteldataimport/db"
	"roomres/hoteldataimport/integration"
	"roomres/hoteldataimport/utils"
)

func main() {
	if len(os.Args) == 1 {
		fmt.Printf(`Available params : "agoda", "gta", "ta", "hb", "restel", "hoteldo", "webbed"`)
		return
	}
	param := os.Args[1]
	availableParams := []string{"agoda", "gta", "ta", "hb", "restel", "hoteldo", "webbed"}
	if utils.Find(availableParams, param) == -1 {
		fmt.Printf("Wrong input\n ")
		return
	}

	// Load configuration
	conf := config.LoadConfiguration("./config/config.json")

	appDB := db.New(conf)

	if param == "agoda" {
		fmt.Printf("Agoda data migration started...\n")

		integration.ProcessAgoda(appDB)

		fmt.Printf("Agoda data migrated successfully\n")
	} else if param == "hb" {
		fmt.Printf("Hotelbed data migration started...\n")

		integration.ProcessHB(appDB)

		fmt.Printf("Hotelbed data migrated successfully\n")
	} else if param == "gta" {
		fmt.Printf("GTA data migration started...\n")

		integration.ProcessGTA(appDB)

		fmt.Printf("GTA data migrated successfully\n")
	} else if param == "hoteldo" {
		fmt.Printf("HotelDo data migration started...\n")

		integration.ProcessHotelDo(appDB)

		fmt.Printf("HotelDo data migrated successfully\n")
	} else if param == "restel" {
		fmt.Printf("Restel data migration started...\n")

		integration.ProcessRestel(appDB)

		fmt.Printf("Restel data migrated successfully\n")
	} else if param == "ta" {
		fmt.Printf("TeamAmerica data migration started...\n")

		integration.ProcessTA(appDB)

		fmt.Printf("TeamAmerica data migrated successfully\n")
	} else if param == "webbed" {
		fmt.Printf("Webbed data migration started...\n")

		integration.ProcessWebBed(appDB)

		fmt.Printf("Webbed data migrated successfully\n")
	}
}
