package main

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"testing"

	"roomres/providers/derby"
	roomresutils "roomres/utils"
)

func TestHotelSearchForDerby(t *testing.T) {
	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, nil)
	derbyClient.Init()
	jsonSearchRequest := `{
		"CheckIn":"2019-06-21",
		"CheckOut":"2019-06-23",
		"Rooms":[{"adults":2,"children":0}],
		"HotelIds":["GOH201", "GOH202"],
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

	searchResponse := derbyClient.SearchRequest(&searchRequest)
	fmt.Printf("searchResponse = %d\n", len(searchResponse.Hotels))
	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HDE Search Result = %s\n", resultStr)
}

func TestMultiHotel1ForDerby(t *testing.T) {
	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, nil)
	derbyClient.Init()
	jsonSearchRequest := `{
		"CheckIn":"2019-05-21",
		"CheckOut":"2019-05-23",
		"Rooms":[{"adults":2,"children":0}],
		"HotelIds":["GOH201", "GOH202", "GOH203", "GOH101", "GOH102", "GOH103"],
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

	searchResponse := derbyClient.SearchRequest(&searchRequest)
	fmt.Printf("searchResponse = %d\n", len(searchResponse.Hotels))
	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HDE Search Result = %s\n", resultStr)
}

//Two adults
func TestTwoAdultsForDerby(t *testing.T) {
	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, nil)
	derbyClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2019-05-22",
		"CheckOut":"2019-05-24",
		"Rooms":[{"adults":2,"children":0}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["GOH201"],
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

	searchResponse := derbyClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HDE Search Result = %s\n", resultStr)
}

//3 adults
func TestThreeAdultsForDerby(t *testing.T) {
	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, nil)
	derbyClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2019-05-21",
		"CheckOut":"2019-05-23",
		"Rooms":[{"adults":3,"children":0}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["GOH201"],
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

	searchResponse := derbyClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HDE Search Result = %s\n", resultStr)
}

//1 adults 1children
func TestOneAdultsOneChildrenForDerby(t *testing.T) {
	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, nil)
	derbyClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2019-05-21",
		"CheckOut":"2019-05-23",
		"Rooms":[{"adults":1,"children":1,"childages":[{"age":10}]}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["GOH201"],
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

	searchResponse := derbyClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HDE Search Result = %s\n", resultStr)
}

//2 rooms
func TestTwoRoomsForDerby(t *testing.T) {
	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, nil)
	derbyClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2019-05-21",
		"CheckOut":"2019-05-23",
		"Rooms":[{"adults":1,"children":1,"childages":[{"age":10}]},{"adults":1,"children":1,"childages":[{"age":10}]}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["GOH201"],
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

	searchResponse := derbyClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HDE Search Result = %s\n", resultStr)
}

//Scenario 2, Added details parameter
func TestOneHotelWithDetailedRoomTypesForDerby(t *testing.T) {
	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, nil)
	derbyClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2019-05-23",
		"CheckOut":"2019-05-25",
		"Rooms":[{"adults":1,"children":2,"childages":[{"age":10},{"age":6}]}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["GOH201"],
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

	searchResponse := derbyClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("\nHDE Search Result = %s\n", resultStr)
}

//Scenario 3, Full specialRoomRefs parameters
func TestOneHotelWithSpecialRoomRefsForDerby(t *testing.T) {
	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, nil)
	derbyClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2019-05-21",
		"CheckOut":"2019-05-23",
		"Rooms":[{"adults":2,"children":0}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["GOH201"],
		"CurrencyCode":"",
		"SpecificRoomRefs":["{\"roomId\":\"T2\",\"rateId\":\"PROMO\",\"roomName\":\"Twin Room\",\"rateName\":\"Best available Rate\",\"occupancy\":{\"maxAdult\":2,\"maxChild\":1,\"maxOccupancy\":2},\"currency\":\"EUR\",\"mealPlan\":\"RO\",\"amountBeforeTax\":null,\"amountAfterTax\":[108,108]}"],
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

	searchResponse := derbyClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HDE Search Result = %s\n", resultStr)
}

//Booking
func TestMakeBookingForDerby(t *testing.T) {
	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, nil)
	derbyClient.Init()

	jsonBookingRequest := `{
		"CheckIn":"2019-05-21",
		"CheckOut":"2019-05-23",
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

	bookingResponse := derbyClient.MakeBooking(&bookingRequest)

	resultStr, err := json.Marshal(bookingResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HDE Bookinig Result = %s\n", resultStr)
}

//Cancel Booking Reservation
func TestCancelBookingForDerby(t *testing.T) {
	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, roomresutils.CreateRootLogScope())
	derbyClient.Init()

	//only need booking number
	jsonBookingCancelRequest := `{
		"Ref":"1193247666",
		"InternalRef":"GJ32506400W036"
	}`

	var bookingCancelRequest models.BookingCancelRequest
	err := json.Unmarshal([]byte(jsonBookingCancelRequest), &bookingCancelRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	cancelBookingResponse := derbyClient.CancelBooking(&bookingCancelRequest)

	resultStr, err := json.Marshal(cancelBookingResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HDE Cancel Bookinig Result = %s\n", resultStr)
}

func TestDerbyCertificationScenario1(t *testing.T) {
	derby.LogToFile("DERBY", "-------------------- Scenario 1(1 room with 1 adult) --------------------")

	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, nil)
	derbyClient.Init()
	jsonSearchRequest := `{
		"CheckIn":"2019-05-21",
		"CheckOut":"2019-05-23",
		"Rooms":[{"adults":1,"children":0}],
		"HotelIds":["GOH201"],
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

	searchResponse := derbyClient.SearchRequest(&searchRequest)
	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	} else {
		derby.LogToFile("DERBY", "********* ROOM-RES Search Result ********")
		derby.LogToFile("DERBY", string(resultStr))
		derby.LogToFile("DERBY", "******************************************")
	}

	fmt.Printf("Search Result = %s\n", resultStr)

	//booking
	roomRef := searchResponse.Hotels[0].CheapestRoom.Ref
	bytes, _ := json.Marshal(roomRef)
	jsonBookingRequest := `{
			"CheckIn":"` + searchRequest.CheckIn + `",
			"CheckOut":"` + searchRequest.CheckOut + `",
			"Hotel":{
				"HotelId":"` + searchRequest.HotelIds[0] + `",
				"Rooms":[{
					"Ref":` + string(bytes) + `,
					"Count":1,
					"Adults":1,
					"Children":0,
					"Guests":[{
						"FirstName":"Li",
						"LastName":"Xing",
						"IsAdult":true,
						"Age":30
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
	//fmt.Printf("jsonBookingRequest=%s\n", jsonBookingRequest)
	var bookingRequest models.BookingRequest
	err = json.Unmarshal([]byte(jsonBookingRequest), &bookingRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	bookingResponse := derbyClient.MakeBooking(&bookingRequest)

	resultStr, err = json.Marshal(bookingResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	} else {
		derby.LogToFile("DERBY", "********* ROOM-RES Booking Result ********")
		derby.LogToFile("DERBY", string(resultStr))
		derby.LogToFile("DERBY", "******************************************")
	}
	fmt.Printf("DERBY Bookinig Result = %s\n", resultStr)

	//cancel booking
	jsonBookingCancelRequest := `{
		"Ref":"` + bookingResponse.Booking.Ref + `",
		"InternalRef":"` + bookingResponse.Booking.ItineraryId + `"
	}`

	var bookingCancelRequest models.BookingCancelRequest
	err = json.Unmarshal([]byte(jsonBookingCancelRequest), &bookingCancelRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	cancelBookingResponse := derbyClient.CancelBooking(&bookingCancelRequest)
	resultStr, err = json.Marshal(cancelBookingResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	} else {
		derby.LogToFile("DERBY", "********* ROOM-RES Cancel Result ********")
		derby.LogToFile("DERBY", string(resultStr))
		derby.LogToFile("DERBY", "*****************************************")
	}
	fmt.Printf("Cancel Bookinig Result = %s\n", resultStr)

	derby.LogToFile("DERBY", "-------------------- End of Scenario 1 --------------------")
}

func TestDerbyCertificationScenario2(t *testing.T) {
	derby.LogToFile("DERBY", "-------------------- Scenario 2(1 room with 2 adult, 1Child) --------------------")

	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, nil)
	derbyClient.Init()
	jsonSearchRequest := `{
		"CheckIn":"2019-05-21",
		"CheckOut":"2019-05-23",
		"Rooms":[{"adults":2,"children":1, "childages":[{"age":7}]}],
		"HotelIds":["GOH201"],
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

	searchResponse := derbyClient.SearchRequest(&searchRequest)
	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	} else {
		derby.LogToFile("DERBY", "********* ROOM-RES Search Result ********")
		derby.LogToFile("DERBY", string(resultStr))
		derby.LogToFile("DERBY", "******************************************")
	}

	fmt.Printf("Search Result = %s\n", resultStr)

	//booking
	roomRef := searchResponse.Hotels[0].CheapestRoom.Ref
	bytes, _ := json.Marshal(roomRef)
	jsonBookingRequest := `{
		"CheckIn":"` + searchRequest.CheckIn + `",
		"CheckOut":"` + searchRequest.CheckOut + `",
		"Hotel":{
			"HotelId":"` + searchRequest.HotelIds[0] + `",
			"Rooms":[{
				"Ref":` + string(bytes) + `,
				"Count":1,
				"Adults":2,
				"Children":1,
				"Guests":[{
					"FirstName":"Li",
					"LastName":"Xing",
					"IsAdult":true,
					"Age":30
				},{
					"FirstName":"Li",
					"LastName":"Xu",
					"IsAdult":true,
					"Age":27
				},{
					"FirstName":"Li",
					"LastName":"Yang",
					"IsAdult":false,
					"Age":7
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
	//fmt.Printf("jsonBookingRequest=%s\n", jsonBookingRequest)
	var bookingRequest models.BookingRequest
	err = json.Unmarshal([]byte(jsonBookingRequest), &bookingRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	bookingResponse := derbyClient.MakeBooking(&bookingRequest)

	resultStr, err = json.Marshal(bookingResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	} else {
		derby.LogToFile("DERBY", "********* ROOM-RES Booking Result ********")
		derby.LogToFile("DERBY", string(resultStr))
		derby.LogToFile("DERBY", "******************************************")
	}
	fmt.Printf("DERBY Bookinig Result = %s\n", resultStr)

	//cancel booking
	jsonBookingCancelRequest := `{
		"Ref":"` + bookingResponse.Booking.Ref + `",
		"InternalRef":"` + bookingResponse.Booking.ItineraryId + `"
	}`

	var bookingCancelRequest models.BookingCancelRequest
	err = json.Unmarshal([]byte(jsonBookingCancelRequest), &bookingCancelRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	cancelBookingResponse := derbyClient.CancelBooking(&bookingCancelRequest)
	resultStr, err = json.Marshal(cancelBookingResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	} else {
		derby.LogToFile("DERBY", "********* ROOM-RES Cancel Result ********")
		derby.LogToFile("DERBY", string(resultStr))
		derby.LogToFile("DERBY", "*****************************************")
	}
	fmt.Printf("Cancel Bookinig Result = %s\n", resultStr)

	derby.LogToFile("DERBY", "-------------------- End of Scenario 2 --------------------")
}

func TestDerbyCertificationScenario3(t *testing.T) {
	derby.LogToFile("DERBY", "-------------------- Scenario 3(2 room with 2 adult) --------------------")

	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, nil)
	derbyClient.Init()
	jsonSearchRequest := `{
		"CheckIn":"2019-05-21",
		"CheckOut":"2019-05-23",
		"Rooms":[{"adults":2,"children":0},{"adults":2,"children":0}],
		"HotelIds":["GOH201"],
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

	searchResponse := derbyClient.SearchRequest(&searchRequest)
	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	} else {
		derby.LogToFile("DERBY", "********* ROOM-RES Search Result ********")
		derby.LogToFile("DERBY", string(resultStr))
		derby.LogToFile("DERBY", "******************************************")
	}

	fmt.Printf("Search Result = %s\n", resultStr)

	//booking
	roomRef := searchResponse.Hotels[0].CheapestRoom.Ref
	bytes, _ := json.Marshal(roomRef)
	jsonBookingRequest := `{
		"CheckIn":"` + searchRequest.CheckIn + `",
		"CheckOut":"` + searchRequest.CheckOut + `",
		"Hotel":{
			"HotelId":"` + searchRequest.HotelIds[0] + `",
			"Rooms":[{
				"Ref":` + string(bytes) + `,
				"Count":2,
				"Adults":2,
				"Children":0,
				"Guests":[{
					"FirstName":"Li",
					"LastName":"Xing",
					"IsAdult":true,
					"Age":30
				},{
					"FirstName":"Li",
					"LastName":"Xu",
					"IsAdult":true,
					"Age":27
				},{
					"FirstName":"Han",
					"LastName":"Dong",
					"IsAdult":true,
					"Age":33
				},{
					"FirstName":"Zhang",
					"LastName":"Wei",
					"IsAdult":true,
					"Age":25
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
	//fmt.Printf("jsonBookingRequest=%s\n", jsonBookingRequest)
	var bookingRequest models.BookingRequest
	err = json.Unmarshal([]byte(jsonBookingRequest), &bookingRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	bookingResponse := derbyClient.MakeBooking(&bookingRequest)

	resultStr, err = json.Marshal(bookingResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	} else {
		derby.LogToFile("DERBY", "********* ROOM-RES Booking Result ********")
		derby.LogToFile("DERBY", string(resultStr))
		derby.LogToFile("DERBY", "******************************************")
	}
	fmt.Printf("DERBY Bookinig Result = %s\n", resultStr)

	//cancel booking
	jsonBookingCancelRequest := `{
		"Ref":"` + bookingResponse.Booking.Ref + `",
		"InternalRef":"` + bookingResponse.Booking.ItineraryId + `"
	}`

	var bookingCancelRequest models.BookingCancelRequest
	err = json.Unmarshal([]byte(jsonBookingCancelRequest), &bookingCancelRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	cancelBookingResponse := derbyClient.CancelBooking(&bookingCancelRequest)
	resultStr, err = json.Marshal(cancelBookingResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	} else {
		derby.LogToFile("DERBY", "********* ROOM-RES Cancel Result ********")
		derby.LogToFile("DERBY", string(resultStr))
		derby.LogToFile("DERBY", "*****************************************")
	}
	fmt.Printf("Cancel Bookinig Result = %s\n", resultStr)

	derby.LogToFile("DERBY", "-------------------- End of Scenario 3 --------------------")
}

func TestDerbyCertificationScenario4(t *testing.T) {
	derby.LogToFile("DERBY", "-------------------- Scenario 4(2 room with 1 adult, 1 child and 2 adults, 1 child) --------------------")

	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, nil)
	derbyClient.Init()
	jsonSearchRequest := `{
		"CheckIn":"2019-05-21",
		"CheckOut":"2019-05-23",
		"Rooms":[{"adults":1,"children":1,"childages":[{"age":7}]},{"adults":2,"children":1,"childages":[{"age":5}]}],
		"HotelIds":["GOH201"],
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

	searchResponse := derbyClient.SearchRequest(&searchRequest)
	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	} else {
		derby.LogToFile("DERBY", "********* ROOM-RES Search Result ********")
		derby.LogToFile("DERBY", string(resultStr))
		derby.LogToFile("DERBY", "******************************************")
	}

	fmt.Printf("Search Result = %s\n", resultStr)

	//booking room1
	roomRef := searchResponse.Hotels[0].CheapestRoom.Ref
	bytes, _ := json.Marshal(roomRef)
	jsonBookingRequest := `{
		"CheckIn":"` + searchRequest.CheckIn + `",
		"CheckOut":"` + searchRequest.CheckOut + `",
		"Hotel":{
			"HotelId":"` + searchRequest.HotelIds[0] + `",
			"Rooms":[{
				"Ref":` + string(bytes) + `,
				"Count":1,
				"Adults":1,
				"Children":1,
				"Guests":[{
					"FirstName":"Li",
					"LastName":"Xing",
					"IsAdult":true,
					"Age":30
				},{
					"FirstName":"Li",
					"LastName":"Xu",
					"IsAdult":false,
					"Age":7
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
	//fmt.Printf("jsonBookingRequest=%s\n", jsonBookingRequest)
	var bookingRequest models.BookingRequest
	err = json.Unmarshal([]byte(jsonBookingRequest), &bookingRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	bookingResponse1 := derbyClient.MakeBooking(&bookingRequest)

	resultStr, err = json.Marshal(bookingResponse1)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	} else {
		derby.LogToFile("DERBY", "********* ROOM-RES Booking Result ********")
		derby.LogToFile("DERBY", string(resultStr))
		derby.LogToFile("DERBY", "******************************************")
	}
	fmt.Printf("DERBY Bookinig room1 Result = %s\n", resultStr)

	//booking room2
	roomRef = searchResponse.Hotels[1].CheapestRoom.Ref
	bytes, _ = json.Marshal(roomRef)
	jsonBookingRequest = `{
		"CheckIn":"` + searchRequest.CheckIn + `",
		"CheckOut":"` + searchRequest.CheckOut + `",
		"Hotel":{
			"HotelId":"` + searchRequest.HotelIds[0] + `",
			"Rooms":[{
				"Ref":` + string(bytes) + `,
				"Count":1,
				"Adults":1,
				"Children":1,
				"Guests":[{
					"FirstName":"Li",
					"LastName":"Xing",
					"IsAdult":true,
					"Age":30
				},{
					"FirstName":"Li",
					"LastName":"Xu",
					"IsAdult":false,
					"Age":7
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

	err = json.Unmarshal([]byte(jsonBookingRequest), &bookingRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	bookingResponse2 := derbyClient.MakeBooking(&bookingRequest)

	resultStr, err = json.Marshal(bookingResponse2)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	} else {
		derby.LogToFile("DERBY", "********* ROOM-RES Booking Result ********")
		derby.LogToFile("DERBY", string(resultStr))
		derby.LogToFile("DERBY", "******************************************")
	}
	fmt.Printf("DERBY Bookinig room2 Result = %s\n", resultStr)

	//cancel booking room1
	jsonBookingCancelRequest := `{
		"Ref":"` + bookingResponse1.Booking.Ref + `",
		"InternalRef":"` + bookingResponse1.Booking.ItineraryId + `"
	}`

	var bookingCancelRequest models.BookingCancelRequest
	err = json.Unmarshal([]byte(jsonBookingCancelRequest), &bookingCancelRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	cancelBookingResponse := derbyClient.CancelBooking(&bookingCancelRequest)
	resultStr, err = json.Marshal(cancelBookingResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	} else {
		derby.LogToFile("DERBY", "********* ROOM-RES Cancel Result ********")
		derby.LogToFile("DERBY", string(resultStr))
		derby.LogToFile("DERBY", "*****************************************")
	}
	fmt.Printf("Cancel Bookinig room1 Result = %s\n", resultStr)

	//cancel booking room2
	jsonBookingCancelRequest = `{
		"Ref":"` + bookingResponse2.Booking.Ref + `",
		"InternalRef":"` + bookingResponse2.Booking.ItineraryId + `"
	}`

	err = json.Unmarshal([]byte(jsonBookingCancelRequest), &bookingCancelRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	cancelBookingResponse = derbyClient.CancelBooking(&bookingCancelRequest)
	resultStr, err = json.Marshal(cancelBookingResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	} else {
		derby.LogToFile("DERBY", "********* ROOM-RES Cancel Result ********")
		derby.LogToFile("DERBY", string(resultStr))
		derby.LogToFile("DERBY", "*****************************************")
	}
	fmt.Printf("Cancel Bookinig room2 Result = %s\n", resultStr)

	derby.LogToFile("DERBY", "-------------------- End of Scenario 4 --------------------")
}
