package main

import (
	"fmt"
	"os"

	"roomres/hoteldataimport/config"
	"roomres/hoteldataimport/db"
	"roomres/hoteldataimport/ta"
)

func main() {
	if len(os.Args) == 1 {
		fmt.Printf("Wrong input\nAvailable params : city | vendor | mealtype | mealplan | hotel ")
		return
	}
	param := os.Args[1]
	if param != "city" && param != "vendor" && param != "mealtype" && param != "mealplan" && param != "hotel" {
		fmt.Printf("Wrong input\nAvailable params : city | vendor | mealtype | mealplan | hotel ")
		return
	}

	// Load configuration
	conf := config.LoadConfiguration("./config/config.json")

	appDB := db.New(conf)

	appDB.AutoMigrate(
		//ta tables
		&ta.TA_City{},
		&ta.TA_Vendor{},
		&ta.TA_MealPlan{},
		&ta.TA_MealType{},
		&ta.TA_Hotel{},
	)

	taClient := ta.InitClient(appDB, "XMLROOMRESAU", "9VA2fH8m", "NYC", "Service")

	if param == "city" {
		//Init city data
		err := taClient.ProcessCities()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("City data saved successfully\n")
	} else if param == "vendor" {
		//Init vendor data
		err := taClient.ProcessVendor()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("Vendor data saved successfully\n")
	} else if param == "mealtype" {
		//Init mealtype data
		err := taClient.ProcessMealType()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("Mealtype data saved successfully\n")
	} else if param == "mealplan" {
		//Init mealplan data
		err := taClient.ProcessMealplan()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("Mealplan data saved successfully\n")
	} else if param == "hotel" {
		//Init mealplan data
		err := taClient.ProcessHotel()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("Hotel data saved successfully\n")
	}
}
