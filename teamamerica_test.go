package main

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"testing"

	"roomres/teamamerica"
)

var taHotelProviderSetting models.HotelProviderSettings = models.HotelProviderSettings{
	Metadata: `{
		"BaseEndPoint":"http://javatest.teamamericany.com:8080/TADoclit/services/TADoclit",
		"UserName":"XMLROOMRESAU",
		"Password":"9VA2fH8m"
	}`,
	HotelsPerBatch:  3,
	NumberOfThreads: 3,
	SmartTimeout:    5000,
	CreditCardInfo: &models.CreditCardInfo{
		CardType:   "VISA",
		Number:     "4242424242424242",
		ExpiryDate: "20201020",
		Cvc:        "123",
		HolderName: "LiXing",
	},
}

//two hotels
func TestMultiHotelForTA(t *testing.T) {
	teamamericaClient := teamamerica.NewHotelBookingProvider(&taHotelProviderSetting)
	teamamericaClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2018-09-20",
		"CheckOut":"2018-09-21",
		"Rooms":[{"adults":1,"children":0}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["ta_131|NYC|", "ta_2|NYC|"],
		"ExternalRefs":null,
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

	searchResponse := teamamericaClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HBE Search Result = %s\n", resultStr)
}

//Two adults
func TestTwoAdultsForTA(t *testing.T) {
	teamamericaClient := teamamerica.NewHotelBookingProvider(&taHotelProviderSetting)
	teamamericaClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2018-09-20",
		"CheckOut":"2018-09-22",
		"Rooms":[{"adults":2,"children":0}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["ta_131|NYC|", "ta_2|NYC|"],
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

	searchResponse := teamamericaClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HBE Search Result = %s\n", resultStr)
}

//3 adults
func TestThreeAdultsForTA(t *testing.T) {
	teamamericaClient := teamamerica.NewHotelBookingProvider(&taHotelProviderSetting)
	teamamericaClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2018-09-20",
		"CheckOut":"2018-09-22",
		"Rooms":[{"adults":3,"children":0}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["ta_131|NYC|", "ta_2|NYC|"],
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

	searchResponse := teamamericaClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HBE Search Result = %s\n", resultStr)
}

//1 adults 1children
func TestOneAdultsOneChildrenForTA(t *testing.T) {
	teamamericaClient := teamamerica.NewHotelBookingProvider(&taHotelProviderSetting)
	teamamericaClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2018-09-20",
		"CheckOut":"2018-09-22",
		"Rooms":[{"adults":1,"children":1}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["ta_131|NYC|", "ta_2|NYC|"],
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

	searchResponse := teamamericaClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HBE Search Result = %s\n", resultStr)
}

//2 rooms
func TestTwoRoomsForTA(t *testing.T) {
	teamamericaClient := teamamerica.NewHotelBookingProvider(&taHotelProviderSetting)
	teamamericaClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2018-09-20",
		"CheckOut":"2018-09-22",
		"Rooms":[{"adults":1,"children":1},{"adults":1,"children":1}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["ta_131|NYC|", "ta_2|NYC|"],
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

	searchResponse := teamamericaClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HBE Search Result = %s\n", resultStr)
}

//Scenario 2, Added details parameter
func TestOneHotelWithDetailedRoomTypesForTA(t *testing.T) {
	teamamericaClient := teamamerica.NewHotelBookingProvider(&taHotelProviderSetting)
	teamamericaClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2018-09-20",
		"CheckOut":"2018-09-22",
		"Rooms":[{"adults":1,"children":1}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["ta_131|NYC|"],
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

	searchResponse := teamamericaClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HBE Search Result = %s\n", resultStr)
}

//Scenario 3, specialRoomRefs parameters
func TestOneHotelWithSpecialRoomRefsForTA(t *testing.T) {
	teamamericaClient := teamamerica.NewHotelBookingProvider(&taHotelProviderSetting)
	teamamericaClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2018-09-20",
		"CheckOut":"2018-09-22",
		"Rooms":[{"adults":1,"children":1}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["ta_131|NYC|"],
		"CurrencyCode":"",
		"SpecificRoomRefs":["{\"ProductCode\":\"NYCHPCGGB1\"}"],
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

	searchResponse := teamamericaClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HBE Search Result = %s\n", resultStr)
}

//Scenario 3, specialRoomRefs:MaxPrice
func Test2WithSpecialRoomRefsForTA(t *testing.T) {
	teamamericaClient := teamamerica.NewHotelBookingProvider(&taHotelProviderSetting)
	teamamericaClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2018-09-20",
		"CheckOut":"2018-09-22",
		"Rooms":[{"adults":1,"children":0}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["ta_2|NYC|"],
		"CurrencyCode":"",
		"SpecificRoomRefs":["{\"MaxPrice\":800.0}"],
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

	searchResponse := teamamericaClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HBE Search Result = %s\n", resultStr)
}

//Booking
func TestMakeBookingForTA(t *testing.T) {
	teamamericaClient := teamamerica.NewHotelBookingProvider(&taHotelProviderSetting)
	teamamericaClient.Init()

	jsonBookingRequest := `{
		"CheckIn":"2018-09-20",
		"CheckOut":"2018-09-22",
		"InternalRef":"",
		"Hotel":{
			"HotelId":"ta_131|NYC|",
			"Rooms":[{
				"Ref":"{\"ProductCode\":\"NYCHPCGGB1\",\"ProductDate\":\"2018-09-20\",\"MealPlan\":\"GRAB \\u0026 GO BREAKFAST\",\"RoomType\":\"CLASSIC 1 BED WITH FACILITY FEE INCLUDED!\",\"ChildAge\":18,\"FamilyPlan\":\"Y\",\"NonRefundable\":0,\"MaxOccupancy\":2,\"AverageNightlyRate\":410.45}",
				"Count":1,
				"Adults":1,
				"Children":1,
				"SpecialRequest":"",
				"Guests":[{
					"Primary":true,
					"Title":"Mr",
					"FirstName":"Li",
					"LastName":"Xing",
					"IsAdult":true,
					"Age":30
				},{
					"Primary":false,
					"Title":"",
					"FirstName":"Li",
					"LastName":"Tian",
					"IsAdult":false,
					"Age":10
				}]
			}]
		}}`

	var bookingRequest models.BookingRequest
	err := json.Unmarshal([]byte(jsonBookingRequest), &bookingRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	bookingResponse := teamamericaClient.MakeBooking(&bookingRequest)

	resultStr, err := json.Marshal(bookingResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HBE Bookinig Result = %s\n", resultStr)
}

//Cancel Booking Reservation
func TestCancelBookingReservationForTA(t *testing.T) {
	teamamericaClient := teamamerica.NewHotelBookingProvider(&taHotelProviderSetting)
	teamamericaClient.Init()

	//only need booking number
	jsonBookingCancelRequest := `{
		"Ref":"1043929"
	}`

	var bookingCancelRequest models.BookingCancelRequest
	err := json.Unmarshal([]byte(jsonBookingCancelRequest), &bookingCancelRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	cancelBookingResponse := teamamericaClient.CancelBooking(&bookingCancelRequest)

	resultStr, err := json.Marshal(cancelBookingResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HBE Cancel Bookinig Result = %s\n", resultStr)
}

//Get Room Cxl
func TestGetRoomCxlForTA(t *testing.T) {
	teamamericaClient := teamamerica.NewHotelBookingProvider(&taHotelProviderSetting)
	teamamericaClient.Init()

	//only need booking number
	jsonRoomCxlRequest := `{
		"RoomRef":"{\"ProductCode\":\"NYCHGCPREM\",\"ProductDate\":\"2018-09-20\",\"MealPlan\":\"EP-NO MEALS\",\"RoomType\":\"PREMIUM CORNER KING\",\"ChildAge\":0,\"FamilyPlan\":\"N\",\"NonRefundable\":0,\"MaxOccupancy\":2,\"AverageNightlyRate\":389.18}"
	}`

	var roomCxlRequest models.RoomCxlRequest
	err := json.Unmarshal([]byte(jsonRoomCxlRequest), &roomCxlRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	roomCxlResponse := teamamericaClient.GetRoomCxl(&roomCxlRequest)

	resultStr, err := json.Marshal(roomCxlResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("\nHBE Get Room Cxl Result = %s\n", resultStr)
}
