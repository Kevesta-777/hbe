package main

import (
	"fmt"
	"os"
	"plugin"
	"roomres/hbemodels/models"
)

func main() {
	var HotelBookingProvider models.IHotelBookingProvider
	plug, err := plugin.Open("./restel.so")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	p, err := plug.Lookup("RestelHotelBookingProvider")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	HotelBookingProvider, ok := p.(models.IHotelBookingProvider)
	if !ok {
		fmt.Println("unexpected type from module symbol")
		os.Exit(1)
	}

	// 4. use the module
	HotelBookingProvider.Init()

}
