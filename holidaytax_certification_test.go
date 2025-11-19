package main

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"testing"

	hbecommon "roomres/hbe/common"
	holidayTax "roomres/holidaytaxes"
)

var hotelProviderSettingForHolidayTax models.TransferProviderSettings = models.TransferProviderSettings{
	Metadata: `{
		"ApiKey":						"af16bd7f50e4f610af867406",
		"AgentRef":						"ROOMRES",
		"SearchEndPoint":              	"https://connect.htxstaging.com/products/search",
		"BookingEndPoint":             	"https://connect.htxstaging.com/bookings/create",
		"BookingCancelEndPoint": 		"https://connect.htxstaging.com/bookings/cancel",
		"BookingDetailsEndpoint": 		"https://connect.htxstaging.com/bookings",
		"BookingUpdateEndPoint":      	"https://connect.htxstaging.com/bookings/amend",
		"TransfersPerBatch":            3,
		"NumberOfThreads":             	3,
		"SmartTimeout":                	10000,
		"CreditCard": {"CardType": "VI",  "Number": "4242424242424242", "ExpiryDate": "0123", "Cvc": "123", "HolderName": "LiXing"}
	}`,
	CreditCardInfo: &models.CreditCardInfo{
		CardType:   "VI",
		Number:     "4242424242424242",
		ExpiryDate: "0123",
		Cvc:        "123",
		HolderName: "LiXing",
	},
}

func TestHolidayTaxCertification1(t *testing.T) {
	holidayTaxClient := holidayTax.NewTransferBookingProvider(&hotelProviderSettingForHolidayTax, nil)
	holidayTaxClient.Init()
	jsonSearchRequest := `{
		"FromType":"IATA",
		"FromCode":"ALC",
		"ToType":"GEO",
		"ToCode":"38.536912,-0.119716",
		"TravelTime":"2019-04-23T14:00:00",
		"Adults":2,
		"Children":0,
		"Infants":0
		}`

	var searchRequest hbecommon.TransferSearchRequest
	err := json.Unmarshal([]byte(jsonSearchRequest), &searchRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	searchResponse := holidayTaxClient.SearchRequest(&searchRequest)
	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	fmt.Printf("Search Result = %s\n", resultStr)
}
