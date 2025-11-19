package main

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"testing"

	derby "roomres/providers/derby"
	roomresutils "roomres/utils"
)

var hotelProviderSettingForDerby models.HotelProviderSettings = models.HotelProviderSettings{
	Metadata: `{
		"DistributorId":"ROOMRES",
		"Version":"v4",
		"SupplierId" : "GOHOTEL",
		"Token":"eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJST09NUkVTIiwibmFtZSI6IlJvb20tUmVzLmNvbSIsInRpbWUiOiIxNTQ3NTIxOTg3In0.lgvotCu8pxGj934aaNoAYwpKkqH0OWPefhlwDFnn1Yc",

		"SetupEndPoint":              "https://solo.derbysoft-test.com/shoppingenginev4/hotels/FLIGHTCENTRESUPPLIER/setup",
		"SearchEndPoint":              "https://solo.derbysoft-test.com/bookingusbv4/availability",
		"SearchMultipleEndPoint":      "https://solo.derbysoft-test.com/shoppingenginev4/shopping/multihotels",
		"PreBookEndPoint":             "https://solo.derbysoft-test.com/bookingusbv4/reservation/prebook",
		"BookingConfirmationEndPoint": "https://solo.derbysoft-test.com/bookingusbv4/reservation/book",
		"BookingCancellationEndPoint": "https://solo.derbysoft-test.com/bookingusbv4/reservation/cancel",
		"BookingDetailsEndpoint":      "https://solo.derbysoft-test.com/bookingusbv4/reservation/detail",
		"HotelDetailEndPoint":     	   "https://solo.derbysoft-test.com/bookingusbv4/hotel",
		"BookingReportEndPoint":       "https://solo.derbysoft-test.com/bookingusbv4/reservations",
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

func TestDerbyCertification1(t *testing.T) {
	derby.LogToFile("DERBY", "-------------------- TESTCASE#1, Live Check#1 (Request 1 night, 1 room, 1 adult) --------------------")

	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, roomresutils.CreateRootLogScope())
	derbyClient.Init()
	jsonSearchRequest := `{
		"CheckIn":"2019-06-01",
		"CheckOut":"2019-06-02",
		"Rooms":[{"adults":1,"children":0}],
		"HotelIds":["drb_GOH201"],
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

	derby.LogToFile("DERBY", "-------------------- End of TESTCASE#1 --------------------")
}

func TestDerbyCertification2(t *testing.T) {
	derby.LogToFile("DERBY", "-------------------- TESTCASE#2, Live Check#2 (Request 1 night, 1 room, 2 adults) --------------------")

	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, roomresutils.CreateRootLogScope())
	derbyClient.Init()
	jsonSearchRequest := `{
		"CheckIn":"2019-06-01",
		"CheckOut":"2019-06-02",
		"Rooms":[{"adults":2,"children":0}],
		"HotelIds":["drb_GOH201"],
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

	derby.LogToFile("DERBY", "-------------------- End of TESTCASE#2 --------------------")
}

func TestDerbyCertification3(t *testing.T) {
	derby.LogToFile("DERBY", "-------------------- TESTCASE#3, Live Check#3 (Request 1 night, 2 room, 2 adults) --------------------")

	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, roomresutils.CreateRootLogScope())
	derbyClient.Init()
	jsonSearchRequest := `{
		"CheckIn":"2019-06-01",
		"CheckOut":"2019-06-02",
		"Rooms":[{"adults":2,"children":0},{"adults":2,"children":0}],
		"HotelIds":["drb_GOH201"],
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

	derby.LogToFile("DERBY", "-------------------- End of TESTCASE#3 --------------------")
}

func TestDerbyCertification4(t *testing.T) {
	derby.LogToFile("DERBY", "-------------------- TESTCASE#4, Live Check#4 (Request 3 night, 2 room, 2 adults) --------------------")

	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, roomresutils.CreateRootLogScope())
	derbyClient.Init()
	jsonSearchRequest := `{
		"CheckIn":"2019-06-01",
		"CheckOut":"2019-06-04",
		"Rooms":[{"adults":2,"children":0},{"adults":2,"children":0}],
		"HotelIds":["drb_GOH202"],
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

	derby.LogToFile("DERBY", "-------------------- End of TESTCASE#4 --------------------")
}

func TestDerbyCertification5(t *testing.T) {
	derby.LogToFile("DERBY", "-------------------- TESTCASE#5, Live Check#5 (Request 2 nights, 2 rooms, each room for 2 adults with 2 children(age: 6, 12)) --------------------")

	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, roomresutils.CreateRootLogScope())
	derbyClient.Init()
	jsonSearchRequest := `{
		"CheckIn":"2019-06-01",
		"CheckOut":"2019-06-03",
		"Rooms":[{"adults":2,"children":2,"childages":[{"age":6},{"age":12}]},{"adults":2,"children":2,"childages":[{"age":6},{"age":12}]}],
		"HotelIds":["drb_GOH203"],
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

	derby.LogToFile("DERBY", "-------------------- End of TESTCASE#5 --------------------")
}

func TestDerbyCertification6(t *testing.T) {
	derby.LogToFile("DERBY", "-------------------- TESTCASE#6, Res#1,2,3,4 (Book 1 night, 1 room, 1 adult) --------------------")

	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, roomresutils.CreateRootLogScope())
	derbyClient.Init()
	jsonSearchRequest := `{
		"CheckIn":"2019-06-01",
		"CheckOut":"2019-06-02",
		"Rooms":[{"adults":1,"children":0}],
		"HotelIds":["drb_GOH201"],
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

	fmt.Printf("RoomRef = %s\n", string(bytes))
	jsonBookingRequest := `{
		"CheckIn":"` + searchRequest.CheckIn + `",
		"CheckOut":"` + searchRequest.CheckOut + `",
		"Total":` + roomresutils.ConvertFloat32ToString(searchResponse.Hotels[0].CheapestRoom.Rate.Total) + `,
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
	fmt.Printf("jsonBookingRequest=%s\n", jsonBookingRequest)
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

	derby.LogToFile("DERBY", "-------------------- End of TESTCASE#6 --------------------")
}

func TestDerbyCertification7(t *testing.T) {
	derby.LogToFile("DERBY", "-------------------- TESTCASE#7, Res#5,6,7,8 (Book 2 nights, 2 rooms, 1 adult) --------------------")

	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, roomresutils.CreateRootLogScope())
	derbyClient.Init()
	jsonSearchRequest := `{
		"CheckIn":"2019-07-01",
		"CheckOut":"2019-07-03",
		"Rooms":[{"adults":1,"children":0},{"adults":1,"children":0}],
		"HotelIds":["drb_HKT-CGB"],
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
	roomRef := searchResponse.Hotels[0].RoomTypes[1].Ref
	bytes, _ := json.Marshal(roomRef)
	jsonBookingRequest := `{
		"CheckIn":"` + searchRequest.CheckIn + `",
		"CheckOut":"` + searchRequest.CheckOut + `",
		"Total":` + roomresutils.ConvertFloat32ToString(searchResponse.Hotels[0].RoomTypes[1].Rate.Total) + `,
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
				},{
					"FirstName":"Zhang",
					"LastName":"Jie",
					"IsAdult":true,
					"Age":28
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

	derby.LogToFile("DERBY", "-------------------- End of TESTCASE#7 --------------------")
}

func TestDerbyCertification8(t *testing.T) {
	derby.LogToFile("DERBY", "-------------------- TESTCASE#8, Res#9,10,11,12 (Book 2 nights, 2 rooms, 2 adults with 2 children(age: 6, 12)) --------------------")

	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, roomresutils.CreateRootLogScope())
	derbyClient.Init()
	jsonSearchRequest := `{
		"CheckIn":"2019-06-01",
		"CheckOut":"2019-06-03",
		"Rooms":[{"adults":2,"children":2,"childages":[{"age":6},{"age":12}]},{"adults":2,"children":2,"childages":[{"age":6},{"age":12}]}],
		"HotelIds":["drb_GOH203"],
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
	roomRef := searchResponse.Hotels[0].RoomTypes[0].Ref
	bytes, _ := json.Marshal(roomRef)
	jsonBookingRequest := `{
		"CheckIn":"` + searchRequest.CheckIn + `",
		"CheckOut":"` + searchRequest.CheckOut + `",
		"Total":` + roomresutils.ConvertFloat32ToString(searchResponse.Hotels[0].RoomTypes[0].Rate.Total*2) + `,
		"Hotel":{
			"HotelId":"` + searchRequest.HotelIds[0] + `",
			"Rooms":[{
				"Ref":` + string(bytes) + `,
				"Count":2,
				"Adults":2,
				"Children":2,
				"Guests":[{
					"FirstName":"Li",
					"LastName":"Xing",
					"IsAdult":true,
					"Age":30
				},{
					"FirstName":"Zhang",
					"LastName":"Jie",
					"IsAdult":true,
					"Age":28
				},{
					"FirstName":"Li",
					"LastName":"Xin",
					"IsAdult":false,
					"Age":6
				},{
					"FirstName":"Li",
					"LastName":"Chen",
					"IsAdult":false,
					"Age":12
				},{
					"FirstName":"Zhao",
					"LastName":"Wei",
					"IsAdult":true,
					"Age":32
				},{
					"FirstName":"Wang",
					"LastName":"Gun",
					"IsAdult":true,
					"Age":26
				},{
					"FirstName":"Zhao",
					"LastName":"Liang",
					"IsAdult":false,
					"Age":6
				},{
					"FirstName":"Zhao",
					"LastName":"Han",
					"IsAdult":false,
					"Age":12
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
	fmt.Printf("jsonBookingRequest=%s\n", jsonBookingRequest)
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

	derby.LogToFile("DERBY", "-------------------- End of TESTCASE#8 --------------------")
}
