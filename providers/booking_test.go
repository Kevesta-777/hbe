package main

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"testing"

	"roomres/providers/booking"
	roomresutils "roomres/utils"
)

var hotelProviderSettingForBooking models.HotelProviderSettings = models.HotelProviderSettings{
	Metadata: `{
		"Username":"anythingelse123",
		"Password":"1806anythingelse",
		"Token":"YW55dGhpbmdlbHNlMTIzOjE4MDZhbnl0aGluZ2Vsc2U=",

		"HotelAvailabilityEndPoint":      "https://distribution-xml.booking.com/2.4/json/hotelAvailability",
		"BlockAvailabilityEndPoint":      "https://distribution-xml.booking.com/2.4/json/blockAvailability",
		"HotelsPerBatch":              3,
		"NumberOfThreads":             3,
		"SmartTimeout":                10000,

		"CreditCard": {"CardType": "VISA",  "Number": "4242424242424242", "ExpiryDate": "0123", "Cvc": "123", "HolderName": "Li Xing"}
	}`,
	CreditCardInfo: &models.CreditCardInfo{
		CardType:   "VI",
		Number:     "4242424242424242",
		ExpiryDate: "0123",
		Cvc:        "123",
		HolderName: "Li Xing",
	},
}

func TestHotelSearchForBooking(t *testing.T) {
	bookingClient := booking.NewHotelBookingProvider(&hotelProviderSettingForBooking, roomresutils.CreateRootLogScope())
	bookingClient.Init()
	jsonSearchRequest := `{
		"CheckIn":"2019-09-16",
		"CheckOut":"2019-09-18",
		"Rooms":[{"adults":2,"children":0}],
		"HotelIds":["bok_257694", "bok_35569"],
		"CurrencyCode":"",
		"SpecificRoomRefs":null,
		"Details":false,
		"Packaging":false,
		"SortType":"",
		"AutocompleteId":"",
		"HotelFilterId":"",
		"RecommendationOnly":false,
		"MaxPrice":0,
		"MinPrice":0,
		"StarRatings":null,
		"PageIndex":1,
		"PageSize":10}`

	var searchRequest models.HotelSearchRequest
	err := json.Unmarshal([]byte(jsonSearchRequest), &searchRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	searchResponse := bookingClient.SearchRequest(&searchRequest)
	fmt.Printf("searchResponse = %d\n", len(searchResponse.Hotels))
	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HDE Search Result = %s\n", resultStr)
}

func TestHotelSearch2ForBooking(t *testing.T) {
	bookingClient := booking.NewHotelBookingProvider(&hotelProviderSettingForBooking, roomresutils.CreateRootLogScope())
	bookingClient.Init()
	jsonSearchRequest := `{
		"CheckIn":"2019-09-16",
		"CheckOut":"2019-09-18",
		"Rooms":[{"adults":2,"children":0}],
		"HotelIds":["bok_257694"],
		"CurrencyCode":"",
		"SpecificRoomRefs":null,
		"Details":true,
		"Packaging":false,
		"SortType":"",
		"AutocompleteId":"",
		"HotelFilterId":"",
		"RecommendationOnly":false,
		"MaxPrice":0,
		"MinPrice":0,
		"StarRatings":null,
		"PageIndex":1,
		"PageSize":10}`

	var searchRequest models.HotelSearchRequest
	err := json.Unmarshal([]byte(jsonSearchRequest), &searchRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	searchResponse := bookingClient.SearchRequest(&searchRequest)
	fmt.Printf("searchResponse = %d\n", len(searchResponse.Hotels))
	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HDE Search Result = %s\n", resultStr)
}
