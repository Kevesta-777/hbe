package main

import (
	"fmt"
	"os"

	"roomres/hoteldataimport/agoda"
	"roomres/hoteldataimport/config"
	"roomres/hoteldataimport/db"
	"roomres/hoteldataimport/utils"
)

func main() {
	if len(os.Args) == 1 {
		fmt.Printf(`Available params : "country", "continent", "city", "area", "hotel", "roomtype", "picture", "facility", hoteldescription", "hoteladdress", "language", "hotelchain", "hotelbrand", "state", "benefit"`)
		return
	}
	param := os.Args[1]
		availableParams := []string{"country", "continent", "city", "area", "hotel", "roomtype", "picture", "facility", "language",
		"hotelchain", "hoteldescription", "hoteladdress", "hotelbrand", "state", "benefit"}
	if utils.Find(availableParams, param) == -1 {
		fmt.Printf("Wrong input\n ")
		return
	}

	// Load configuration
	conf := config.LoadConfiguration("./config/config.json")

	appDB := db.New(conf)

	appDB.AutoMigrate(
		&agoda.AGODA_Continent{},
		&agoda.AGODA_Country{},
		&agoda.AGODA_City{},
		&agoda.AGODA_Area{},
		&agoda.AGODA_Hotel{},
		&agoda.AGODA_Language{},
		&agoda.AGODA_HotelChain{},
		&agoda.AGODA_HotelBrand{},
		&agoda.AGODA_State{},
		&agoda.AGODA_Benefit{},
	)

	agodaClient := agoda.InitClient(appDB, "775e9e66-c237-4593-9a6c-4f659839f553")

	if param == "country" {
		//Init country data
		err := agodaClient.ProcessCountries()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("Country data saved successfully\n")
	} else if param == "continent" {
		//Init country data
		err := agodaClient.ProcessContinents()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("Continent data saved successfully\n")
	} else if param == "city" {
		//Init country data
		err := agodaClient.ProcessCities()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("City data saved successfully\n")
	} else if param == "area" {
		//Init country data
		err := agodaClient.ProcessAreas()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("Area data saved successfully\n")
	} else if param == "hotel" {
		//Init country data
		err := agodaClient.ProcessHotels()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("Hotel data saved successfully\n")
	} else if param == "language" {
		//Init country data
		err := agodaClient.ProcessLanguages()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("Language data saved successfully\n")
	} else if param == "hotelchain" {
		//Init country data
		err := agodaClient.ProcessHotelChains()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("HotelChain data saved successfully\n")
	} else if param == "roomtype" {
		//Init country data
		err := agodaClient.ProcessHotelRoomTypes()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("HotelRoomType data saved successfully\n")
	} else if param == "picture" {
		//Init country data
		err := agodaClient.ProcessHotelPictures()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("HotelPicture data saved successfully\n")
	} else if param == "facility" {
		//Init country data
		err := agodaClient.ProcessHotelFacilities()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("HotelFacility data saved successfully\n")
	} else if param == "hoteldescription" {
		//Init country data
		err := agodaClient.ProcessHotelDescriptions()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("HotelDescription data saved successfully\n")
	} else if param == "hoteladdress" {
		//Init country data
		err := agodaClient.ProcessHotelAddresses()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("HotelAddress data saved successfully\n")
	} else if param == "hotelbrand" {
		//Init country data
		err := agodaClient.ProcessHotelBrands()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("HotelBrands data saved successfully\n")
	} else if param == "state" {
		//Init country data
		err := agodaClient.ProcessStates()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("State data saved successfully\n")
	} else if param == "benefit" {
		//Init country data
		err := agodaClient.ProcessBenefits()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("Benefit data saved successfully\n")
	}
}
