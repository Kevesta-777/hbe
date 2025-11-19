package main

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"testing"

	"roomres/providers/rapid"
	roomresutils "roomres/utils"
)

var hotelProviderSettingForRapid models.HotelProviderSettings = models.HotelProviderSettings{
	SearchEndPoint:  "https://test.ean.com/2.3/properties/availability",
	PreBookEndPoint: "https://test.ean.com/2.3/properties",
	ApiKey:          "5sd023tt9vgotd64dj6qp18gf",
	SecretKey:       "e1u00i4g8f3cj",
}

func TestHotelSearchForRapid(t *testing.T) {
	rapidClient := rapid.NewHotelBookingProvider(&hotelProviderSettingForRapid, roomresutils.CreateRootLogScope())
	rapidClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2019-12-08",
		"CheckOut":"2019-12-09",
		"HotelIds":["12599794"],
		"CurrencyCode":"US",
		"Language":"en-US"
	}`
	var searchRequest *models.HotelSearchRequest
	searchRequest = new(models.HotelSearchRequest)
	err := json.Unmarshal([]byte(jsonSearchRequest), searchRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}
	//res := rapidClient.SendSearchRequest(searchRequest)
	//fmt.Printf("arrived value= %s", res)

}
func TestHotelPriceCheckForRapid(t *testing.T) {

	type BookingRoomRef struct {
		RoomId string `json:"RoomId"`
	}

	rapidClient := rapid.NewHotelBookingProvider(&hotelProviderSettingForRapid, roomresutils.CreateRootLogScope())
	rapidClient.Init()

	jsonBookRequest := `{
		"HotelId":"12599794",
		"Rooms":[
			{
				"Ref":"{\"RoomId\":\"201324383\", \"Token\":\"Ql1WAERHXV1QOxULUAtRVF1WAlQBDk9aA1IOFAEBUA9LCVVRVhQCVVVcWgcHV1FUCwETCQFHAAlQVxZrXQBpQFFVWEFSDnVtZydwLHUSEl9MVGpBTRQAD10AVldAVBIeXwdVRkcAXQBBCVVHWFlcBkwHUgAMUldIZjAVRFUSVjtWRkRaX1sOQkRXExBXBA1BWBFQVU9LCVcRExNTQAM8RkxFV1g1YSN6cSBjIhJWVUIIVAxSRFUKBlJfCwsMBwMIChpTBUkGAR4RVUtHWgNHZklCDVNRXVY8XVANUQICVApTRFERFxdVDwBBXmRnIRcOWUZTAUNaWgRrBV0ECFkDVFhUElcLV1YIWBNFWwYJVAxMAFMVVQ4QWlJWOgoGCgtTA1MCRUBCWQYIVAgJBUNAWA5BQ14KAmxIB0IOBGJtJHpyJXR7LCYWUw9fFl1QPkEWB0E5BhdcR0MFAlhUEQEWE11XBxBKUQ0BaEdcE0YHVwwQABYMVU8VCwoWRFRCERZdXV1COkVQR0BeCw89XVINVVtVBVsIClQUX1UODhgAV1pUHAcBVFpJVlABW1xSVFFSXFYBQhdQEBJYVgxrWwILAQ0DVFcGA1MYUVJSARkAA1NdHFcBAl1IV11WU1RUD1IOVVFSFUQAXwZLawcJVVZcBFVbQgBTRFARVkVUU1oDQQVNU1RsRFxeAQoKVlMNTAEDFFABZVMJRAsgBFUXBydTCxsMBFw8ExFVWQRCOVFdQlsTX18PB1gWXllbFgBdalxXX05EUQ1aTV0TCR9QWxNbTUtJPVZXVVZeYWcWBldQOlcAEVEWDBVECAxWXgMfIV4WWlhdT3VWUBASBFABOVQJVgMNU0ERU0EKWAgMQwF7QAIjFFMKFEJXVkNbERpHBQpBAyQFRgZxFVAHElFDUUABAkQCchJWV3VNClpDCwMcV3cTVgpAGxNVFVECQAt1RAZXJEYKDSdWVhYKVhwPJkEFJR5CFxJIVAoDRWtaAglWBhcSEw8GVD0SDBEHDgoFV1ccBQwWJl5QV1hEEQxfBgAHUAlTBFoECw==\",\"RateId\":\"206429568\"}"
			}
		]	
	}`
	var bookingHotelRequest *models.BookingHotel
	bookingHotelRequest = new(models.BookingHotel)
	err := json.Unmarshal([]byte(jsonBookRequest), bookingHotelRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	// ref := BookingRoomRef{}
	// json.Unmarshal([]byte(bookingHotelRequest.Rooms[0].Ref), &ref)
	// // fmt.Println("ref:", bookingHotelRequest.Rooms[0].Ref)
	// fmt.Println("ref.RateId:", ref.Rate)

	//_, res := rapidClient.SendPriceCheckRequest(bookingHotelRequest)
	//fmt.Printf("arrived value= %s", res)

}

func TestHotelBookForRapid(t *testing.T) {

	type BookingRoomRef struct {
		RoomId string `json:"RoomId"`
	}

	rapidClient := rapid.NewHotelBookingProvider(&hotelProviderSettingForRapid, roomresutils.CreateRootLogScope())
	rapidClient.Init()

	jsonBookRequest := `{
		"HotelId":"12599794",
		"Rooms":[
			{
				"Ref":"{\"RoomId\":\"201324383\", \"Token\":\"Ql1WAERHXV1QOxULUAtRVF1WAlQBDk9aA1IOFAEBUA9LCVVRVhQCVVVcWgcHV1FUCwETCQFHAAlQVxZrXQBpQFFVWEFSDnVtZydwLHUSEl9MVGpBTRQAD10AVldAVBIeXwdVRkcAXQBBCVVHWFlcBkwHUgAMUldIZjAVRFUSVjtWRkRaX1sOQkRXExBXBA1BWBFQVU9LCVcRExNTQAM8RkxFV1g1YSN6cSBjIhJWVUIIVAxSRFUKBlJfCwsMBwMIChpTBUkGAR4RVUtHWgNHZklCDVNRXVY8XVANUQICVApTRFERFxdVDwBBXmRnIRcOWUZTAUNaWgRrBV0ECFkDVFhUElcLV1YIWBNFWwYJVAxMAFMVVQ4QWlJWOgoGCgtTA1MCRUBCWQYIVAgJBUNAWA5BQ14KAmxIB0IOBGJtJHpyJXR7LCYWUw9fFl1QPkEWB0E5BhdcR0MFAlhUEQEWE11XBxBKUQ0BaEdcE0YHVwwQABYMVU8VCwoWRFRCERZdXV1COkVQR0BeCw89XVINVVtVBVsIClQUX1UODhgAV1pUHAcBVFpJVlABW1xSVFFSXFYBQhdQEBJYVgxrWwILAQ0DVFcGA1MYUVJSARkAA1NdHFcBAl1IV11WU1RUD1IOVVFSFUQAXwZLawcJVVZcBFVbQgBTRFARVkVUU1oDQQVNU1RsRFxeAQoKVlMNTAEDFFABZVMJRAsgBFUXBydTCxsMBFw8ExFVWQRCOVFdQlsTX18PB1gWXllbFgBdalxXX05EUQ1aTV0TCR9QWxNbTUtJPVZXVVZeYWcWBldQOlcAEVEWDBVECAxWXgMfIV4WWlhdT3VWUBASBFABOVQJVgMNU0ERU0EKWAgMQwF7QAIjFFMKFEJXVkNbERpHBQpBAyQFRgZxFVAHElFDUUABAkQCchJWV3VNClpDCwMcV3cTVgpAGxNVFVECQAt1RAZXJEYKDSdWVhYKVhwPJkEFJR5CFxJIVAoDRWtaAglWBhcSEw8GVD0SDBEHDgoFV1ccBQwWJl5QV1hEEQxfBgAHUAlTBFoECw==\",\"RateId\":\"206429568\"}"
			}
		]	
	}`

	// jsonBookRequestBody := `{
	// 	"affiliate_reference_id": "65955",
	// 	"hold": true,
	// 	"rooms": [
	// 	  {
	// 		"title": "Mr",
	// 		"given_name": "John",
	// 		"family_name": "Smith",
	// 		"email": "john@example.com",
	// 		"phone": {
	// 		  "country_code": "1",
	// 		  "area_code": "487",
	// 		  "number": "5550077"
	// 		},
	// 		"smoking": false,
	// 		"special_request": "Top floor or away from street please"
	// 	  }
	// 	],
	// 	"payments": [
	// 	  {
	// 		"type": "customer_card",
	// 		"card_type": "VI",
	// 		"number": "4111111111111111",
	// 		"security_code": "123",
	// 		"expiration_month": "08",
	// 		"expiration_year": "2025",
	// 		"billing_contact": {
	// 		  "given_name": "John",
	// 		  "family_name": "Smith",
	// 		  "email": "smith@example.com",
	// 		  "phone": {
	// 			"country_code": "1",
	// 			"area_code": "487",
	// 			"number": "5550077"
	// 		  },
	// 		  "address": {
	// 			"line_1": "555 1st St",
	// 			"line_2": "10th Floor",
	// 			"line_3": "Unit 12",
	// 			"city": "Seattle",
	// 			"state_province_code": "WA",
	// 			"postal_code": "98121",
	// 			"country_code": "US"
	// 		  }
	// 		}
	// 	  }
	// 	],
	// 	"affiliate_metadata": "data_point_1:123|data_point2:This is data.",
	// 	"tax_registration_number": "12345678910",
	// 	"traveler_handling_instructions": "Please use the card provided for payment. Avoid cancelation as this is for a corporate traveler. Contact traveler if any issues."
	// }`
	var bookingHotelRequest *models.BookingHotel
	bookingHotelRequest = new(models.BookingHotel)
	err := json.Unmarshal([]byte(jsonBookRequest), bookingHotelRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}
	//_, res := rapidClient.SendBookingRequest(bookingHotelRequest, jsonBookRequestBody)
	//fmt.Printf("arrived value= %d\n", len(res))

}
func TestHotelBookCancel(t *testing.T) {

	rapidClient := rapid.NewHotelBookingProvider(&hotelProviderSettingForRapid, roomresutils.CreateRootLogScope())
	rapidClient.Init()

	jsonCancelUrlStr := "/2.3/itineraries/9329067659474?token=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"
	var cancelRequest *models.BookingCancelRequest
	cancelRequest = new(models.BookingCancelRequest)
	cancelRequest.Ref = jsonCancelUrlStr
	res := rapidClient.CancelBooking(cancelRequest)
	fmt.Printf("cancel result= %s", res.Status)
}
func TestGetContent(t *testing.T) {

	// rapidClient := rapid.NewHotelBookingProvider(&hotelProviderSettingForRapid, roomresutils.CreateRootLogScope())
	// rapidClient.Init()
	// downLoadResult := rapidClient.GetContentDownLoadURL("en-US")
	// fmt.Printf("\ndownLoadResult==%s\n", downLoadResult)

}
