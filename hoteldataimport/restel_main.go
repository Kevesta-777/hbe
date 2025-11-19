package main

import (
	"fmt"
	"os"

	"roomres/hoteldataimport/config"
	"roomres/hoteldataimport/db"
	"roomres/hoteldataimport/restel"
)

func main() {
	if len(os.Args) == 1 {
		fmt.Printf("Wrong input\nAvailable params : country | province | hotelcode | hotel | room")
		return
	}
	param := os.Args[1]
	if param != "country" && param != "province" && param != "hotelcode" && param != "hotel" && param != "room" {
		fmt.Printf("Wrong input\nAvailable params : country | province | hotelcode | hotel | room")
		return
	}

	// Load configuration
	conf := config.LoadConfiguration("./config/config.json")

	appDB := db.New(conf)

	appDB.AutoMigrate(
		//restel tables
		&restel.Restel_Hotel{},
		&restel.Restel_HotelInfo{},
		&restel.Restel_Province{},
		&restel.Restel_HotelCode{},
		&restel.Restel_RoomType{},
	)

	//restelClient := restel.InitClient(appDB, "TJYU", "xml490952", "RS", "123477", "E32643")
	restelClient := restel.InitClient(appDB, conf.Restel.Username, conf.Restel.Password, conf.Restel.Client, conf.Restel.Accesscode, conf.Restel.Usercode)

	if param == "hotel" {
		//Init city data
		err := restelClient.ProcessHotelInfo()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("Hotel data saved successfully\n")
	} else if param == "country" {
		//Init city data
		err := restelClient.ProcessCountries()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("Country data saved successfully\n")
	} else if param == "province" {
		//Init city data
		err := restelClient.ProcessProvinces()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("Province data saved successfully\n")
	} else if param == "hotelcode" {
		//Init city data
		err := restelClient.ProcessHotelCode()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("HotelCode data saved successfully\n")
	} else if param == "room" {
		//Init city data
		err := restelClient.ProcessRoomType()
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return
		}

		fmt.Printf("RoomType data saved successfully\n")
	}
}
