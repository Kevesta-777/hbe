package main

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"roomres/hoteldo"
	"strconv"
	"testing"
)

func TestReverse(t *testing.T) {
	fmt.Printf("--- This is start of HotelDO Test ---\n")
	fmt.Println("-------------------")

	jsonMetaData := `{
		"HotelsPerBatch":5,
		"NumberOfThreads":5,
		"SmartTimeout":30,
		"AffiliateID":"9010477",
		"ProfileCountry":"US",
		"ProfileCurrency":"US",
		"SearchEndPoint":"http://testxml.e-tsw.com/AffiliateService/AffiliateService.svc/restful/GetQuoteHotels"}`

	providerSettings := &models.HotelProviderSettings{
		Metadata: jsonMetaData,
	}

	hotelProvider := hoteldo.NewHotelBookingProvider(providerSettings)

	jsonSearchRequest := `{
		"CheckIn":"2018-08-15",
		"CheckOut":"2018-08-19",
		"Rooms":[{"adults":1,"children":1, "childages":[{"age":8}]}],
		"Details":true,
		"HotelIds":["4656"]}`

	var hotelSearchRequest models.HotelSearchRequest
	err := json.Unmarshal([]byte(jsonSearchRequest), &hotelSearchRequest)
	if err != nil {
		fmt.Println(fmt.Sprintf("Cannot parse request json : %s", err))
		return
	}

	fmt.Println(jsonSearchRequest)

	fmt.Println("-------------------")

	hotelSearchResponse, urlParameters := hotelProvider.SearchRequest(&hotelSearchRequest)

	if hotelSearchRequest.Details == false {
		for _, Hotel := range hotelSearchResponse.Hotels {
			fmt.Println(fmt.Sprintf("HotelID : %s", Hotel.HotelId))
			if Hotel.CheapestRoom != nil {
				fmt.Println(fmt.Sprintf("CheapestRoom : %s", Hotel.CheapestRoom.Description))
				fmt.Println(fmt.Sprintf("CheapestRoom PerNight: %f", Hotel.CheapestRoom.Rate.PerNight))
				fmt.Println(fmt.Sprintf("CheapestRoom NightlyRateTotal: %f", Hotel.CheapestRoom.Rate.NightlyRateTotal))
			}
			fmt.Println("-------------------")
		}
	} else {
		for _, Hotel := range hotelSearchResponse.Hotels {
			fmt.Println(fmt.Sprintf("HotelID : %s", Hotel.HotelId))
			fmt.Println(fmt.Sprintf("Description : %s", Hotel.Notes))

			for _, Room := range Hotel.RoomTypes {
				fmt.Println(fmt.Sprintf("Room Name : %s", Room.Description))
				fmt.Println(fmt.Sprintf("Room Notes : %s", Room.Notes))
				fmt.Println(fmt.Sprintf("Room BoardTypeText : %s", Room.BoardTypeText))
				fmt.Println(fmt.Sprintf("Room NormalBeddingOccupancy : %d", Room.NormalBeddingOccupancy))
				fmt.Println(fmt.Sprintf("Room ExtraBeddingOccupancy : %d", Room.ExtraBeddingOccupancy))
				fmt.Println(fmt.Sprintf("Room Nights : %d", Room.Nights))
				fmt.Println(fmt.Sprintf("Room Promo : %s", strconv.FormatBool(Room.Promo)))
				fmt.Println(fmt.Sprintf("Room Non-Refundable : %s", strconv.FormatBool(Room.NonRefundable)))
				fmt.Println(fmt.Sprintf("Room FreeCancellationPolicy : %s", Room.FreeCancellationPolicy))
				fmt.Println(fmt.Sprintf("Room CancellationPolicy : %s", Room.CancellationPolicy))
			}
			fmt.Println("-------------------")
		}
	}

	fmt.Println(urlParameters)
	fmt.Println("-------------------")
}
