package main

import (
	"fmt"
	"testing"
	"encoding/json"
	"roomres/hbemodels/models"
	// roomresutils "roomres/utils"
	"roomres/providers/getaroom"
	
)

var hotelProviderSettingForGetaroom models.HotelProviderSettings = models.HotelProviderSettings{
	SearchEndPoint:  "https://availability.integration2.testaroom.com/api/1.1/room_availability",
	BookingConfirmationEndPoint: "https://book.integration2.testaroom.com/api/itineraries.json",
	BookingCancellationEndPoint:"https://book.integration2.testaroom.com/api/itineraries",
	ApiKey:          "96ab6bf1-edf6-5e2f-b957-9df5f5cb0f59",
	SecretKey:       "e2eea6cd-5ff1-5ebb-b648-2d13d53c47e9",
	Metadata: 	"{\"SearchEndPoint\": \"https://availability.integration2.testaroom.com/api/1.1/room_availability\",\"ApiKey\":\"96ab6bf1-edf6-5e2f-b957-9df5f5cb0f59\",\"SecretKey\":\"e2eea6cd-5ff1-5ebb-b648-2d13d53c47e9\",\"BookingConfirmationEndPoint\":\"https://book.integration2.testaroom.com/api/itineraries.json\",\"BookingCancellationEndPoint\":\"https://book.integration2.testaroom.com/api/itineraries\"}",
}

func TestGetaroomSearch1Sample(t *testing.T) {
	var searchRequest models.HotelSearchRequest
	getaroomClient:= getaroom.NewHotelBookingProvider(&hotelProviderSettingForGetaroom,nil)
	getaroomClient.Init()
	jsonSearchRequest := `{
		"CheckIn":"2021-09-28",
		"CheckOut":"2021-09-30",
		"Rooms":[{"adults":2,"children":0}],
		"HotelIds":["gtr_bf7bdcbc-83e5-4fba-b3a9-bc0f97f222f5"],
		"CurrencyCode":"",
		"SpecificRoomRefs":null,
		"Details":false,
		"Packaging":false,
		"Rooms":[
			{
				"Adults":2
			}
		],
		"SortType":"",
		"AutocompleteId":"",
		"HotelFilterId":"",
		"RecommendationOnly":false,
		"MaxPrice":0,
		"MinPrice":0,
		"StarRatings":null,
		"PageIndex":1,
		"PageSize":10}`
	err := json.Unmarshal([]byte(jsonSearchRequest), &searchRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}
	searchResponse := getaroomClient.SearchRequest(&searchRequest)
	responseJson,_ := json.Marshal(searchResponse)
	fmt.Printf("\nresponse search1---->%s\n",responseJson)	
}

func TestGetaroomSearch2Sample(t *testing.T) {
	var searchRequest models.HotelSearchRequest
	getaroomClient:= getaroom.NewHotelBookingProvider(&hotelProviderSettingForGetaroom,nil)
	getaroomClient.Init()
	jsonSearchRequest := `{
		"CheckIn":"2021-09-28",
		"CheckOut":"2021-09-30",
		"Rooms":[{"adults":2,"children":0}],
		"HotelIds":["gtr_bf7bdcbc-83e5-4fba-b3a9-bc0f97f222f5"],
		"CurrencyCode":"",
		"SpecificRoomRefs":null,
		"Details":true,
		"Packaging":false,
		"Rooms":[
			{
				"Adults":2
			}
		],
		"SortType":"",
		"AutocompleteId":"",
		"HotelFilterId":"",
		"RecommendationOnly":false,
		"MaxPrice":0,
		"MinPrice":0,
		"StarRatings":null,
		"PageIndex":1,
		"PageSize":10}`
	err := json.Unmarshal([]byte(jsonSearchRequest), &searchRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}
	searchResponse := getaroomClient.SearchRequest(&searchRequest)
	responseJson,_ := json.Marshal(searchResponse)
	fmt.Printf("\nresponse search2---->%s\n",responseJson)	
}

func TestGetaroomSearch3Sample(t *testing.T) {
	var searchRequest models.HotelSearchRequest
	getaroomClient:= getaroom.NewHotelBookingProvider(&hotelProviderSettingForGetaroom,nil)
	getaroomClient.Init()
	jsonSearchRequest := `{
		"CheckIn":"2021-09-28",
		"CheckOut":"2021-09-30",
		"Rooms":[{"adults":2,"children":0}],
		"HotelIds":["bf7bdcbc-83e5-4fba-b3a9-bc0f97f222f5"],
		"CurrencyCode":"",
		"SpecificRoomRefs":["{\"RoomId\":\"f48df2dc-ec9d-4147-a8f0-0571d66aaa23\",\"RatePlanCode\":\"3,4cff7cb1eb6cf6799d0009e1,ad240ea\"}"],
		"Details":true,
		"Packaging":false,
		"Rooms":[
			{
				"Adults":2
			}
		],
		"SortType":"",
		"AutocompleteId":"",
		"HotelFilterId":"",
		"RecommendationOnly":false,
		"MaxPrice":0,
		"MinPrice":0,
		"StarRatings":null,
		"PageIndex":1,
		"PageSize":10}`
	err := json.Unmarshal([]byte(jsonSearchRequest), &searchRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}
	searchResponse := getaroomClient.SearchRequest(&searchRequest)
	responseJson,_ := json.Marshal(searchResponse)
	fmt.Printf("\nresponse search3---->%s\n",responseJson)	
}

func TestPropertyContent(t *testing.T){
	getaroomClient:= getaroom.NewHotelBookingProvider(&hotelProviderSettingForGetaroom,nil)
	getaroomClient.GetPropertyInformation("bf7bdcbc-83e5-4fba-b3a9-bc0f97f222f5")
}
func TestBookingSample(t *testing.T) {
    getaroomClient:= getaroom.NewHotelBookingProvider(&hotelProviderSettingForGetaroom,nil)
	getaroomClient.Init()
    jsonBookingRequest := `{
		"CheckIn":"2021-10-01",
		"CheckOut":"2021-10-02",
		"Hotel":{
			"HotelId":"GOH201",
			"Rooms":[{
				"Ref":"{\"roomId\":\"T2\",\"rateId\":\"PROMO\",\"roomName\":\"Twin Room\",\"rateName\":\"Best available Rate\",\"occupancy\":{\"maxAdult\":2,\"maxChild\":1,\"maxOccupancy\":2},\"currency\":\"EUR\",\"mealPlan\":\"RO\",\"amountBeforeTax\":null,\"amountAfterTax\":[108,108]}",
				"Count":1,
				"Adults":2,
				"Children":0,
				"Guests":[{
					"FirstName":"Li",
					"LastName":"Xing",
					"IsAdult":true,
					"Age":30
				},{
					"FirstName":"Li",
					"LastName":"Tian",
					"IsAdult":true,
					"Age":27
				}]
			}]
		},
		"Customer":{
			"FirstName":"Li",
			"LastName":"Xing",
			"Email":"polarislee1984@outlook.com",
			"PhoneCountryCode":"86",
			"PhoneNumber":"135546547"
		}}`

    	var bookingRequest models.BookingRequest
		err := json.Unmarshal([]byte(jsonBookingRequest), &bookingRequest)
		if err != nil {
			t.Errorf("Cannot parse request json : %s", err)
			return
		}
		res := getaroomClient.SendBookingRequest(&bookingRequest,hotelProviderSettingForGetaroom.BookingConfirmationEndPoint )
		fmt.Println(res)
}



func TestGtaHotelBookCancel(t *testing.T) {

	getaroomClient:= getaroom.NewHotelBookingProvider(&hotelProviderSettingForGetaroom,nil)
	getaroomClient.Init()
	var cancelRequest *models.BookingCancelRequest
	cancelRequest = new(models.BookingCancelRequest)
	cancelRequest.Ref = "d3535fce-b018-4d74-a7ce-ff5cb9e2dce7"  // reservation token.
	res := getaroomClient.CancelBooking(cancelRequest)
	fmt.Printf("\ncancel result= %s\n",res.Status)
	
}