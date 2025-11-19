package main

import (
	"fmt"
	"os"

	"roomres/hoteldataimport/config"
	"roomres/hoteldataimport/db"
	"roomres/hoteldataimport/gta"
)

func main() {
	if len(os.Args) == 1 {
		fmt.Printf("Wrong input\nAvailable params : currency | country | city | area | hotel ")
		return
	}
	param := os.Args[1]
	if param != "currency" && param != "country" && param != "city" && param != "area" && param != "hotel" {
		fmt.Printf("Wrong input\nAvailable params : currency | country | city | area | hotel ")
		return
	}

	// Load configuration
	conf := config.LoadConfiguration("./config/config.json")

	appDB := db.New(conf)

	appDB.AutoMigrate(
		//gta tables
		&gta.Gta_Country{},
		&gta.Gta_Currency{},
		&gta.Gta_City{},
		&gta.Gta_Area{},
		&gta.Gta_Hotel{},
	)

	gtaClient := gta.InitClient(appDB, "2027", "XML.DPLOY@ROOMRES.COM", "PASS", "en")

	if param == "country" {
		//Init city data
		err := gtaClient.ProcessCountries()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("Country data saved successfully\n")
	} else if param == "currency" {
		//Init city data
		err := gtaClient.ProcessCurrencies()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("Currency data saved successfully\n")
	} else if param == "city" {
		//Init city data
		err := gtaClient.ProcessCities(conf.Limit.Gta)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("City data saved successfully\n")
	} else if param == "area" {
		//Init city data
		err := gtaClient.ProcessAreas()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("Area data saved successfully\n")
	} else if param == "hotel" {
		//Init city data
		err := gtaClient.ProcessHotels(conf.Limit.Gta)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("Hotel data saved successfully\n")
	}
}
