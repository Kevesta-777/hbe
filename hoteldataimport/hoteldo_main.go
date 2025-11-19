package main

import (
	"fmt"
	"os"

	"roomres/hoteldataimport/config"
	"roomres/hoteldataimport/db"
	"roomres/hoteldataimport/hoteldo"
	"roomres/hoteldataimport/utils"
)

func main() {
	if len(os.Args) == 1 {
		fmt.Printf(`Available params : "destination", "availability", "meal", "country", "city", "hotelComplete", "hotel", "hotelinformation"`)
		return
	}
	param := os.Args[1]
	availableParams := []string{"destination", "availability", "meal", "country", "city", "hotelComplete", "hotel", "hotelinformation"}
	if utils.Find(availableParams, param) == -1 {
		fmt.Printf("Wrong input\n ")
		return
	}

	// Load configuration
	conf := config.LoadConfiguration("./config/config.json")

	appDB := db.New(conf)

	appDB.AutoMigrate(
		&hoteldo.HotelDO_Destination{},
		&hoteldo.HotelDO_AvailabilityStatus{},
		&hoteldo.HotelDO_Meal{},
		&hoteldo.HotelDO_Country{},
		&hoteldo.HotelDO_City{},
		&hoteldo.HotelDO_HotelComplete{},
		&hoteldo.HotelDO_HotelInformation{},
		&hoteldo.HotelDO_Hotel{},
	)

	hoteldoClient := hoteldo.InitClient(appDB, "9010477", "ING", "2", "MX")

	if param == "destination" {
		//Init destination data
		err := hoteldoClient.ProcessDestinations()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		fmt.Printf("Destination data saved successfully\n")
	} else if param == "availability" {
		//Init availability data
		err := hoteldoClient.ProcessAvailabilities()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		fmt.Printf("availability data saved successfully\n")
	} else if param == "meal" {
		//Init meal data
		err := hoteldoClient.ProcessMeals()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		fmt.Printf("meal data saved successfully\n")
	} else if param == "country" {
		//Init country data
		err := hoteldoClient.ProcessCountries()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		fmt.Printf("country data saved successfully\n")
	} else if param == "city" {
		//Init city data
		err := hoteldoClient.ProcessCities()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		fmt.Printf("city data saved successfully\n")
	} else if param == "hotelComplete" {
		//Init hotelComplete data
		err := hoteldoClient.ProcessHotelComplete()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		fmt.Printf("hotelComplete data saved successfully\n")
	} else if param == "hotelinformation" {
		//Init hotel data
		err := hoteldoClient.ProcessHotelInformations()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}
		fmt.Printf("hotel data saved successfully\n")
	}
}
