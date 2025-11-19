package main

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"testing"

	"roomres/providers/derby"
	roomresutils "roomres/utils"
)

//1	Perform an availability search for 2Adults in 1room for 4 nights for availability inside 90 days
//2	Select an available product and create a booking. Advise booking reference in results column
//3	Cancel booking
func TestDerbyTestA(t *testing.T) {
	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, roomresutils.CreateRootLogScope())
	derbyClient.Init()

	//1	Perform an availability search for 2Adults in 1room for 4 nights for availability inside 90 days
	jsonSearchRequest := `{
		"CheckIn":"2019-10-16",
		"CheckOut":"2019-10-17",
		"Rooms":[{"adults":2,"children":0},{"adults":2,"children":0}],
		"HotelIds":["drb_SYD-RAI"],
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
	//fmt.Printf("searchResponse = %d\n", len(searchResponse.Hotels))
	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}

	fmt.Printf("Search Result = %s\n", string(resultStr))

	// //2	Select an available product and create a booking. Advise booking reference in results column
	// roomRef := searchResponse.Hotels[0].CheapestRoom.Ref
	// bytes, _ := json.Marshal(roomRef)

	// fmt.Printf("RoomRef = %s\n", string(bytes))
	// jsonBookingRequest := `{
	// 	"CheckIn":"` + searchRequest.CheckIn + `",
	// 	"CheckOut":"` + searchRequest.CheckOut + `",
	// 	"Total":` + roomresutils.ConvertFloat32ToString(searchResponse.Hotels[0].CheapestRoom.Rate.Total) + `,
	// 	"Hotel":{
	// 		"HotelId":"` + searchRequest.HotelIds[0] + `",
	// 		"Rooms":[{
	// 			"Ref":` + string(bytes) + `,
	// 			"Count":1,
	// 			"Adults":2,
	// 			"Children":0,
	// 			"Guests":[{
	// 				"FirstName":"Li",
	// 				"LastName":"Xing",
	// 				"IsAdult":true,
	// 				"Age":30
	// 			},{
	// 				"FirstName":"Zhang",
	// 				"LastName":"Yang",
	// 				"IsAdult":true,
	// 				"Age":28
	// 			}]
	// 		}]
	// 	},
	// 	"Customer":{
	// 		"FirstName":"Li",
	// 		"LastName":"Xing",
	// 		"Email":"polarislee1984@outlook.com",
	// 		"PhoneCountryCode":"86",
	// 		"PhoneNumber":"1355465471"
	// 	}}`
	// //fmt.Printf("jsonBookingRequest=%s\n", jsonBookingRequest)
	// var bookingRequest hbecommon.BookingRequest
	// err = json.Unmarshal([]byte(jsonBookingRequest), &bookingRequest)
	// if err != nil {
	// 	t.Errorf("Cannot parse request json : %s", err)
	// 	return
	// }

	// bookingResponse := derbyClient.MakeBooking(&bookingRequest)

	// resultStr, err = json.Marshal(bookingResponse)
	// if err != nil {
	// 	t.Errorf("Wrong response json : %s", err)
	// 	return
	// } else {
	// 	derby.LogToFile("DERBY", "********* ROOM-RES Booking Result ********")
	// 	derby.LogToFile("DERBY", string(resultStr))
	// 	derby.LogToFile("DERBY", "******************************************")
	// }
	// fmt.Printf("DERBY Bookinig Result = %s\n", resultStr)

	// //3	Cancel booking
	// jsonBookingCancelRequest := `{
	// 	"Ref":"` + bookingResponse.Booking.Ref + `",
	// 	"InternalRef":"` + bookingResponse.Booking.ItineraryId + `"
	// }`

	// var bookingCancelRequest hbecommon.BookingCancelRequest
	// err = json.Unmarshal([]byte(jsonBookingCancelRequest), &bookingCancelRequest)
	// if err != nil {
	// 	t.Errorf("Cannot parse request json : %s", err)
	// 	return
	// }

	// cancelBookingResponse := derbyClient.CancelBooking(&bookingCancelRequest)
	// resultStr, err = json.Marshal(cancelBookingResponse)
	// if err != nil {
	// 	t.Errorf("Wrong response json : %s", err)
	// 	return
	// } else {
	// 	derby.LogToFile("DERBY", "********* ROOM-RES Cancel Result ********")
	// 	derby.LogToFile("DERBY", string(resultStr))
	// 	derby.LogToFile("DERBY", "*****************************************")
	// }
	// fmt.Printf("Cancel Bookinig Result = %s\n", resultStr)

	// fmt.Printf("HDE Search Result = %s\n", resultStr)
}

//1	Perform and availability search for 2Adults in 1room for 4 nights for availability inside 90 days
//2	Select an available product and create a booking
//3	Skip - Amend booking to 3 nights by changing the check-out date
//4	Skip - Amend room type to different room type at same hotel
//5	Skip - Change check-in date
//6	Cancel booking

func TestDerbyTestB(t *testing.T) {
	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, roomresutils.CreateRootLogScope())
	derbyClient.Init()

	//1	Perform an availability search for 2Adults in 1room for 4 nights for availability inside 90 days
	jsonSearchRequest := `{
		"CheckIn":"2019-07-01",
		"CheckOut":"2019-07-05",
		"Rooms":[{"adults":2,"children":0}],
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
	//fmt.Printf("searchResponse = %d\n", len(searchResponse.Hotels))
	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}

	//fmt.Printf("Search Result = %s\n", string(resultStr))

	//2	Select an available product and create a booking. Advise booking reference in results column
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
				"Adults":2,
				"Children":0,
				"Guests":[{
					"FirstName":"Li",
					"LastName":"Xing",
					"IsAdult":true,
					"Age":30
				},{
					"FirstName":"Zhang",
					"LastName":"Yang",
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
			"PhoneNumber":"1355465471"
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

	//3	Cancel booking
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

	fmt.Printf("HDE Search Result = %s\n", resultStr)
}

//1	Perform and availability search for 2Adults in 1room for 1 night for availability inside 90 days
//2	Select an available product and create a booking
//3	Skip - Delete 1 passenger from the room
//4	Cancel booking
func TestDerbyTestC(t *testing.T) {
	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, roomresutils.CreateRootLogScope())
	derbyClient.Init()

	//1	Perform an availability search for 2Adults in 1room for 4 nights for availability inside 90 days
	jsonSearchRequest := `{
		"CheckIn":"2019-07-01",
		"CheckOut":"2019-07-02",
		"Rooms":[{"adults":2,"children":0}],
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
	//fmt.Printf("searchResponse = %d\n", len(searchResponse.Hotels))
	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}

	//fmt.Printf("Search Result = %s\n", string(resultStr))

	//2	Select an available product and create a booking. Advise booking reference in results column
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
				"Adults":2,
				"Children":0,
				"Guests":[{
					"FirstName":"Li",
					"LastName":"Xing",
					"IsAdult":true,
					"Age":30
				},{
					"FirstName":"Zhang",
					"LastName":"Yang",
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
			"PhoneNumber":"1355465471"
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

	//3	Cancel booking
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

	fmt.Printf("HDE Search Result = %s\n", resultStr)
}

//1	Perform an availability search for 2 rooms, with 2 adults in each room, for 2 nights
//2	Select an available product and create a booking
//3	Cancel one of the rooms in the booking
//4	Cancel the other room in the booking
func TestDerbyTestD(t *testing.T) {
	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, roomresutils.CreateRootLogScope())
	derbyClient.Init()

	//1	Perform an availability search for 2Adults in 1room for 4 nights for availability inside 90 days
	jsonSearchRequest := `{
		"CheckIn":"2019-07-01",
		"CheckOut":"2019-07-03",
		"Rooms":[{"adults":2,"children":0},{"adults":2,"children":0}],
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
	//fmt.Printf("searchResponse = %d\n", len(searchResponse.Hotels))
	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}

	//fmt.Printf("Search Result = %s\n", string(resultStr))

	//2	Select an available product and create a booking. Advise booking reference in results column
	roomRef := searchResponse.Hotels[0].CheapestRoom.Ref
	bytes, _ := json.Marshal(roomRef)

	fmt.Printf("RoomRef = %s\n", string(bytes))
	jsonBookingRequest := `{
		"CheckIn":"` + searchRequest.CheckIn + `",
		"CheckOut":"` + searchRequest.CheckOut + `",
		"Total":` + roomresutils.ConvertFloat32ToString(searchResponse.Hotels[0].CheapestRoom.Rate.Total*2) + `,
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
					"FirstName":"Zhang",
					"LastName":"Yang",
					"IsAdult":true,
					"Age":28
				},{
					"FirstName":"Han",
					"LastName":"Dong",
					"IsAdult":true,
					"Age":32
				},{
					"FirstName":"Wang",
					"LastName":"ManYu",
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
			"PhoneNumber":"1355465471"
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

	//3	Cancel booking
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

	fmt.Printf("HDE Search Result = %s\n", resultStr)
}

//1	Perform an availability search for 1 room, with 3 adults for 1 night
//2	Select an available product and create a booking
//3	Cancel booking
func TestDerbyTestE(t *testing.T) {
	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, roomresutils.CreateRootLogScope())
	derbyClient.Init()

	//1	Perform an availability search for 2Adults in 1room for 4 nights for availability inside 90 days
	jsonSearchRequest := `{
		"CheckIn":"2019-07-01",
		"CheckOut":"2019-07-03",
		"Rooms":[{"adults":3,"children":0}],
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
	//fmt.Printf("searchResponse = %d\n", len(searchResponse.Hotels))
	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}

	//fmt.Printf("Search Result = %s\n", string(resultStr))

	//2	Select an available product and create a booking. Advise booking reference in results column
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
				"Adults":3,
				"Children":0,
				"Guests":[{
					"FirstName":"Li",
					"LastName":"Xing",
					"IsAdult":true,
					"Age":30
				},{
					"FirstName":"Zhang",
					"LastName":"Yang",
					"IsAdult":true,
					"Age":28
				},{
					"FirstName":"Han",
					"LastName":"Dong",
					"IsAdult":true,
					"Age":32
				}]
			}]
		},
		"Customer":{
			"FirstName":"Li",
			"LastName":"Xing",
			"Email":"polarislee1984@outlook.com",
			"PhoneCountryCode":"86",
			"PhoneNumber":"1355465471"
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

	//3	Cancel booking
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

	fmt.Printf("HDE Search Result = %s\n", resultStr)
}

//1	Perform an availability search for 1 room, with 3 adults for 11 nights
//2	Select an available product and create a booking
//3	Cancel booking
func TestDerbyTestF(t *testing.T) {
	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, roomresutils.CreateRootLogScope())
	derbyClient.Init()

	//1	Perform an availability search for 2Adults in 1room for 4 nights for availability inside 90 days
	jsonSearchRequest := `{
		"CheckIn":"2019-07-01",
		"CheckOut":"2019-07-12",
		"Rooms":[{"adults":3,"children":0}],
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
	//fmt.Printf("searchResponse = %d\n", len(searchResponse.Hotels))
	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}

	fmt.Printf("Search Result = %s\n", string(resultStr))

	//2	Select an available product and create a booking. Advise booking reference in results column
	if searchResponse.Hotels == nil {
		fmt.Println("No found hotels")
		return
	}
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
				"Adults":3,
				"Children":0,
				"Guests":[{
					"FirstName":"Li",
					"LastName":"Xing",
					"IsAdult":true,
					"Age":30
				},{
					"FirstName":"Zhang",
					"LastName":"Yang",
					"IsAdult":true,
					"Age":28
				},{
					"FirstName":"Han",
					"LastName":"Dong",
					"IsAdult":true,
					"Age":32
				}]
			}]
		},
		"Customer":{
			"FirstName":"Li",
			"LastName":"Xing",
			"Email":"polarislee1984@outlook.com",
			"PhoneCountryCode":"86",
			"PhoneNumber":"1355465471"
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

	//3	Cancel booking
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

	fmt.Printf("HDE Search Result = %s\n", resultStr)
}

//1	Perform an availability search for 1 room, with 2 adults for 1 night for a date more than 90 days in the future
//2	Select an available product and create a booking
//3	Cancel booking
func TestDerbyTestG(t *testing.T) {
	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, roomresutils.CreateRootLogScope())
	derbyClient.Init()

	//1	Perform an availability search for 2Adults in 1room for 4 nights for availability inside 90 days
	jsonSearchRequest := `{
		"CheckIn":"2019-12-01",
		"CheckOut":"2019-12-02",
		"Rooms":[{"adults":2,"children":0}],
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
	//fmt.Printf("searchResponse = %d\n", len(searchResponse.Hotels))
	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}

	fmt.Printf("Search Result = %s\n", string(resultStr))

	//2	Select an available product and create a booking. Advise booking reference in results column
	if searchResponse.Hotels == nil {
		fmt.Println("No found hotels")
		return
	}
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
				"Adults":3,
				"Children":0,
				"Guests":[{
					"FirstName":"Li",
					"LastName":"Xing",
					"IsAdult":true,
					"Age":30
				},{
					"FirstName":"Zhang",
					"LastName":"Yang",
					"IsAdult":true,
					"Age":28
				},{
					"FirstName":"Han",
					"LastName":"Dong",
					"IsAdult":true,
					"Age":32
				}]
			}]
		},
		"Customer":{
			"FirstName":"Li",
			"LastName":"Xing",
			"Email":"polarislee1984@outlook.com",
			"PhoneCountryCode":"86",
			"PhoneNumber":"1355465471"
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

	//3	Cancel booking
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

	fmt.Printf("HDE Search Result = %s\n", resultStr)
}

//1	Perform an availability search for 1 room, with 2 adults for 1 night, for stay within the next 90 days
//2	Select an available product and create a booking. Add itinerary comment and have apply to Supplier Messages
//3	Skip - Modify booking by changing the itinerary comment
//4	Cancel booking
func TestDerbyTestH(t *testing.T) {
	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, roomresutils.CreateRootLogScope())
	derbyClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2019-12-01",
		"CheckOut":"2019-12-02",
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
	//fmt.Printf("searchResponse = %d\n", len(searchResponse.Hotels))
	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}

	fmt.Printf("Search Result = %s\n", string(resultStr))

	//2	Select an available product and create a booking. Advise booking reference in results column
	if searchResponse.Hotels == nil {
		fmt.Println("No found hotels")
		return
	}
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
				"Adults":3,
				"Children":0,
				"Guests":[{
					"FirstName":"Li",
					"LastName":"Xing",
					"IsAdult":true,
					"Age":30
				},{
					"FirstName":"Zhang",
					"LastName":"Yang",
					"IsAdult":true,
					"Age":28
				},{
					"FirstName":"Han",
					"LastName":"Dong",
					"IsAdult":true,
					"Age":32
				}]
			}]
		},
		"Customer":{
			"FirstName":"Li",
			"LastName":"Xing",
			"Email":"polarislee1984@outlook.com",
			"PhoneCountryCode":"86",
			"PhoneNumber":"1355465471"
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

	//3	Cancel booking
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

	fmt.Printf("HDE Search Result = %s\n", resultStr)
}

//1	Perform an availability search for 2Adults in 1room for 4 nights for availability inside 90 days
//2	Select an available product and create a booking. Advise booking reference in results column
//3	Cancel booking
func TestDerbyTestI(t *testing.T) {
	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, roomresutils.CreateRootLogScope())
	derbyClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2019-07-01",
		"CheckOut":"2019-07-05",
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
	//fmt.Printf("searchResponse = %d\n", len(searchResponse.Hotels))
	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}

	fmt.Printf("Search Result = %s\n", string(resultStr))

	//2	Select an available product and create a booking. Advise booking reference in results column
	if searchResponse.Hotels == nil {
		fmt.Println("No found hotels")
		return
	}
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
				"Adults":3,
				"Children":0,
				"Guests":[{
					"FirstName":"Li",
					"LastName":"Xing",
					"IsAdult":true,
					"Age":30
				},{
					"FirstName":"Zhang",
					"LastName":"Yang",
					"IsAdult":true,
					"Age":28
				},{
					"FirstName":"Han",
					"LastName":"Dong",
					"IsAdult":true,
					"Age":32
				}]
			}]
		},
		"Customer":{
			"FirstName":"Li",
			"LastName":"Xing",
			"Email":"polarislee1984@outlook.com",
			"PhoneCountryCode":"86",
			"PhoneNumber":"1355465471"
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

	//3	Cancel booking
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

	fmt.Printf("HDE Search Result = %s\n", resultStr)
}

//1	Perform an availability search for 2Adults in 1room for 4 nights for availability inside 90 days
//2	Select an available, instant purchase product and create a booking. Advise booking reference in results column
//3	Cancel booking
func TestDerbyTestJ(t *testing.T) {
	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, roomresutils.CreateRootLogScope())
	derbyClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2019-07-01",
		"CheckOut":"2019-07-05",
		"Rooms":[{"adults":2,"children":0}],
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
	//fmt.Printf("searchResponse = %d\n", len(searchResponse.Hotels))
	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}

	fmt.Printf("Search Result = %s\n", string(resultStr))

	//2	Select an available product and create a booking. Advise booking reference in results column
	if searchResponse.Hotels == nil {
		fmt.Println("No found hotels")
		return
	}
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
				"Adults":3,
				"Children":0,
				"Guests":[{
					"FirstName":"Li",
					"LastName":"Xing",
					"IsAdult":true,
					"Age":30
				},{
					"FirstName":"Zhang",
					"LastName":"Yang",
					"IsAdult":true,
					"Age":28
				},{
					"FirstName":"Han",
					"LastName":"Dong",
					"IsAdult":true,
					"Age":32
				}]
			}]
		},
		"Customer":{
			"FirstName":"Li",
			"LastName":"Xing",
			"Email":"polarislee1984@outlook.com",
			"PhoneCountryCode":"86",
			"PhoneNumber":"1355465471"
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

	//3	Cancel booking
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

	fmt.Printf("HDE Search Result = %s\n", resultStr)
}

//1	Perform an availability search for 2Adults in 1room for 4 nights for availability inside 90 days
//2	Select an available product and create a booking. Advise booking reference in results column
//3	Cancel booking
func TestDerbyTestK(t *testing.T) {
	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, roomresutils.CreateRootLogScope())
	derbyClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2019-07-01",
		"CheckOut":"2019-07-05",
		"Rooms":[{"adults":2,"children":0}],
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
	//fmt.Printf("searchResponse = %d\n", len(searchResponse.Hotels))
	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}

	fmt.Printf("Search Result = %s\n", string(resultStr))

	//2	Select an available product and create a booking. Advise booking reference in results column
	if searchResponse.Hotels == nil {
		fmt.Println("No found hotels")
		return
	}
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
				"Adults":3,
				"Children":0,
				"Guests":[{
					"FirstName":"Li",
					"LastName":"Xing",
					"IsAdult":true,
					"Age":30
				},{
					"FirstName":"Zhang",
					"LastName":"Yang",
					"IsAdult":true,
					"Age":28
				},{
					"FirstName":"Han",
					"LastName":"Dong",
					"IsAdult":true,
					"Age":32
				}]
			}]
		},
		"Customer":{
			"FirstName":"Li",
			"LastName":"Xing",
			"Email":"polarislee1984@outlook.com",
			"PhoneCountryCode":"86",
			"PhoneNumber":"1355465471"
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

	//3	Cancel booking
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

	fmt.Printf("HDE Search Result = %s\n", resultStr)
}

func TestDerbyMultipleTestA(t *testing.T) {
	derbyClient := derby.NewHotelBookingProvider(&hotelProviderSettingForDerby, roomresutils.CreateRootLogScope())
	derbyClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2019-07-01",
		"CheckOut":"2019-07-05",
		"Rooms":[{"adults":2,"children":0}],
		"HotelIds":["drb_HKT-CGB","drb_SYD-LWAF","drb_SYD-PES"],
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

	searchResponse := derbyClient.SearchMultipleRequest(&searchRequest)
	//fmt.Printf("searchResponse = %d\n", len(searchResponse.Hotels))
	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}

	fmt.Printf("Search Result = %s\n", string(resultStr))

	//2	Select an available product and create a booking. Advise booking reference in results column
	if searchResponse.Hotels == nil {
		fmt.Println("No found hotels")
		return
	}
	roomRef := searchResponse.Hotels[0].CheapestRoom.Ref
	bytes, _ := json.Marshal(roomRef)

	fmt.Printf("RoomRef = %s\n", string(bytes))

	fmt.Printf("HDE Search Result = %s\n", resultStr)
}
