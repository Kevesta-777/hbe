package main

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"testing"

	"roomres/restel"
)

var hotelProviderSetting models.HotelProviderSettings = models.HotelProviderSettings{
	Metadata: `{
		"BaseEndPoint":"http://xml.hotelresb2b.com/xml/listen_xml.jsp",
		"UserCode":"TJYU",
		"UserPassword":"xml490952",
		"Client":"RS",
		"AccessCode":"123477",
		"AgencyAffiliation":"HA",
		"AgencyUserCode":"LOVI3"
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
func TestMultiHotel(t *testing.T) {
	restelClient := restel.NewHotelBookingProvider(&hotelProviderSetting)
	restelClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2019-03-20",
		"CheckOut":"2019-03-22",
		"Rooms":[{"adults":2,"children":1,"cots":0,"childages":[{"age":8}]}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["rtl_745388|MV|MVMOL", "rtl_752552|MV|MVMOL"],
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

	searchResponse := restelClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HBE Search Result = %s\n", resultStr)
}

//added by Li, 2018/10/19
//10 hotels
func TestMulti1Hotel(t *testing.T) {
	restelClient := restel.NewHotelBookingProvider(&hotelProviderSetting)
	restelClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2019-03-20",
		"CheckOut":"2019-03-21",
		"Rooms":[{"adults":2,"children":1,"cots":0,"childages":[{"age":8}]}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["rtl_745388|MV|MVMOL", "rtl_752552|MV|MVMOL", "rtl_001156|MV|MVMOL", "rtl_758213|MV|MVMOL", "rtl_789062|MV|MVMOL", "rtl_601022|MV|MVMOL", "rtl_000002|MV|MVMOL", "rtl_644551|MV|MVMOL", "rtl_962243|MV|MVMOL", "rtl_789421|MV|MVMOL"],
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

	searchResponse := restelClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HBE Search Result = %s\n", resultStr)
}

//Two adults
func TestTwoAdults(t *testing.T) {
	restelClient := restel.NewHotelBookingProvider(&hotelProviderSetting)
	restelClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2019-03-20",
		"CheckOut":"2019-03-21",
		"Rooms":[{"adults":2,"children":0}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["rtl_745388|MV|MVMOL", "rtl_600515|ES|ESBCN"],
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

	searchResponse := restelClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HBE Search Result = %s\n", resultStr)
}

//3 adults
func TestThreeAdults(t *testing.T) {
	restelClient := restel.NewHotelBookingProvider(&hotelProviderSetting)
	restelClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2019-03-20",
		"CheckOut":"2019-03-21",
		"Rooms":[{"adults":3,"children":0}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["rtl_745388|MV|MVMOL"],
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

	searchResponse := restelClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HBE Search Result = %s\n", resultStr)
}

//1 adults 1children
func TestOneAdultsOneChildren(t *testing.T) {
	restelClient := restel.NewHotelBookingProvider(&hotelProviderSetting)
	restelClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2019-03-20",
		"CheckOut":"2019-03-22",
		"Rooms":[{"adults":1,"children":1}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["rtl_745388|MV|MVMOL"],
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

	searchResponse := restelClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HBE Search Result = %s\n", resultStr)
}

//2 rooms
func TestTwoRooms(t *testing.T) {
	restelClient := restel.NewHotelBookingProvider(&hotelProviderSetting)
	restelClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2019-03-20",
		"CheckOut":"2019-03-21",
		"Rooms":[{"adults":2,"children":0},{"adults":2,"children":0}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["rtl_745388|MV|MVMOL", "rtl_752552|MV|MVMOL"],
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

	searchResponse := restelClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HBE Search Result = %s\n", resultStr)
}

//Scenario 2, Added details parameter
func TestOneHotelWithDetailedRoomTypes(t *testing.T) {
	restelClient := restel.NewHotelBookingProvider(&hotelProviderSetting)
	restelClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2019-03-20",
		"CheckOut":"2019-03-22",
		"Rooms":[{"adults":2,"children":0}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["rtl_745388|MV|MVMOL"],
		"CurrencyCode":"",
		"SpecificRoomRefs":null,
		"Packaging":false,
		"SortType":"",
		"AutocompleteId":"",
		"HotelFilterId":"",
		"RecommendationOnly":false,
		"MaxPrice":0,
		"MinPrice":0,
		"StarRatings":null,
		"PageIndex":1,
		"PageSize":10,
		"Details":true}`

	var searchRequest models.HotelSearchRequest
	err := json.Unmarshal([]byte(jsonSearchRequest), &searchRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	searchResponse := restelClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HBE Search Result = %s\n", resultStr)
}

//Scenario 3, Full specialRoomRefs parameters
func TestOneHotelWithSpecialRoomRefs(t *testing.T) {
	restelClient := restel.NewHotelBookingProvider(&hotelProviderSetting)
	restelClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2019-03-20",
		"CheckOut":"2019-03-22",
		"Rooms":[{"adults":2,"children":0}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["rtl_745388|MV|MVMOL"],
		"CurrencyCode":"",
		"SpecificRoomRefs":["{\"MealPlanType\":\"OB\",\"PlanPrice\":\"67.82\",\"Currency\":\"DO\",\"Status\":\"OK\",\"MinPrice\":\"67.82\",\"FeeRate\":\"0\",\"CompressedAvailability\":[\"DB#1#C+#33.91#0#OB#OK#20190320#20190321#DO#2-0#0#0#201903141156#745388#\",\"DB#1#C+#33.91#0#OB#OK#20190321#20190322#DO#2-0#0#0#201903141156#745388#\"]}"],
		"Packaging":false,
		"SortType":"",
		"AutocompleteId":"",
		"HotelFilterId":"",
		"RecommendationOnly":false,
		"MaxPrice":0,
		"MinPrice":0,
		"StarRatings":null,
		"PageIndex":1,
		"PageSize":10,
		"Details":true}`

	var searchRequest models.HotelSearchRequest
	err := json.Unmarshal([]byte(jsonSearchRequest), &searchRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	searchResponse := restelClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HBE Search Result = %s\n", resultStr)
}

//Scenario 3, specialRoomRefs:MinPrice
func Test2WithSpecialRoomRefs(t *testing.T) {
	restelClient := restel.NewHotelBookingProvider(&hotelProviderSetting)
	restelClient.Init()

	jsonSearchRequest := `{
		"CheckIn":"2019-03-20",
		"CheckOut":"2019-03-22",
		"Rooms":[{"adults":2,"children":0}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["rtl_745388|MV|MVMOL"],
		"CurrencyCode":"",
		"SpecificRoomRefs":["{\"MinPrice\":\"80.0\"}"],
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
		"PageSize":10,
		"Details":true}`

	var searchRequest models.HotelSearchRequest
	err := json.Unmarshal([]byte(jsonSearchRequest), &searchRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	searchResponse := restelClient.SearchRequest(&searchRequest)

	resultStr, err := json.Marshal(searchResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HBE Search Result = %s\n", resultStr)
}

//Booking
func TestMakeBooking(t *testing.T) {
	restelClient := restel.NewHotelBookingProvider(&hotelProviderSetting)
	restelClient.Init()

	jsonBookingRequest := `{
		"Total":450.0,
		"InternalRef":"{\"Remark\":\"Sea views\",\"InternalUse\":\"\",\"PaymentForm\":44}",
		"Hotel":{
			"HotelId":"rtl_745388|MV|MVMOL",
			"Rooms":[{
				"Ref":"{\"MealPlanType\":\"FI\",\"PlanPrice\":\"90.42\",\"Currency\":\"DO\",\"Status\":\"OK\",\"MinPrice\":\"90.42\",\"FeeRate\":\"0\",\"CompressedAvailability\":[\"DB#1#C+#45.21#0#FI#OK#20190320#20190321#DO#2-0#0#0#201903141544#745388#\",\"DB#1#C+#45.21#0#FI#OK#20190321#20190322#DO#2-0#0#0#201903141544#745388#\"]}",
				"Count":1,
				"Adults":2,
				"Children":0,
				"SpecialRequest":"",
				"Guests":[{
					"Primary":true,
					"Title":"Mr",
					"FirstName":"Li",
					"LastName":"Xing",
					"CountryOfPassport":"China",
					"CountryOfNationality":"China",
					"Gender":1,
					"IsAdult":true,
					"Age":30
				},{
					"Primary":false,
					"Title":"Mrss",
					"FirstName":"Wang",
					"LastName":"Xu",
					"CountryOfPassport":"China",
					"CountryOfNationality":"China",
					"Gender":2,
					"IsAdult":true,
					"Age":26
				}]
			}]
		},
		"Customer":{
			"Title":"Mr.",
			"FirstName":"Li",
			"LastName":"Xing",
			"Email":"polarislee1984@outlook.com",
			"PhoneCountryCode":"86",
			"PhoneAreaCode":"130",
			"PhoneNumber":"1233432535"
		}}`

	var bookingRequest models.BookingRequest
	err := json.Unmarshal([]byte(jsonBookingRequest), &bookingRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	bookingResponse := restelClient.MakeBooking(&bookingRequest)

	resultStr, err := json.Marshal(bookingResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HBE Bookinig Result = %s\n", resultStr)
}

//Cancel Booking Reservation
func TestCancelBookingReservation(t *testing.T) {
	restelClient := restel.NewHotelBookingProvider(&hotelProviderSetting)
	restelClient.Init()

	//only need booking number
	jsonBookingCancelRequest := `{
		"Ref":"32515884"
	}`

	var bookingCancelRequest models.BookingCancelRequest
	err := json.Unmarshal([]byte(jsonBookingCancelRequest), &bookingCancelRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	cancelBookingResponse := restelClient.CancelBooking(&bookingCancelRequest)

	resultStr, err := json.Marshal(cancelBookingResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HBE Cancel Bookinig Result = %s\n", resultStr)
}

//Cancel Booking Confirm
func TestCancelBookingConfirm(t *testing.T) {
	restelClient := restel.NewHotelBookingProvider(&hotelProviderSetting)
	restelClient.Init()

	//only need booking number
	jsonBookingCancelConfirmRequest := `{
		"Ref":"32516014",
		"InternalRef":"28391816"
	}`

	var bookingCancelRequest models.BookingCancelConfirmationRequest
	err := json.Unmarshal([]byte(jsonBookingCancelConfirmRequest), &bookingCancelRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	cancelBookingResponse := restelClient.CancelBookingConfirm(&bookingCancelRequest)

	resultStr, err := json.Marshal(cancelBookingResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("HBE Cancel Bookinig Confirm Result = %s\n", resultStr)
}

//Get Room Cxl
func TestGetRoomCxl(t *testing.T) {
	restelClient := restel.NewHotelBookingProvider(&hotelProviderSetting)
	restelClient.Init()

	//only need booking number
	jsonRoomCxlRequest := `{
		"HotelId":"rtl_745388|MV|MVMOL",
		"RoomRef":"{\"MealPlanType\":\"FI\",\"PlanPrice\":\"90.42\",\"Currency\":\"DO\",\"Status\":\"OK\",\"MinPrice\":\"90.42\",\"FeeRate\":\"0\",\"CompressedAvailability\":[\"DB#1#C+#45.21#0#FI#OK#20190320#20190321#DO#2-0#0#0#201903141544#745388#\",\"DB#1#C+#45.21#0#FI#OK#20190321#20190322#DO#2-0#0#0#201903141544#745388#\"]}"
	}`

	var roomCxlRequest models.RoomCxlRequest
	err := json.Unmarshal([]byte(jsonRoomCxlRequest), &roomCxlRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	roomCxlResponse := restelClient.GetRoomCxl(&roomCxlRequest)

	resultStr, err := json.Marshal(roomCxlResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("\nHBE Get Room Cxl Result = %s\n", resultStr)
}

//Get Booking Cxl
func TestGetBookingCxl(t *testing.T) {
	restelClient := restel.NewHotelBookingProvider(&hotelProviderSetting)
	restelClient.Init()

	//only need booking number
	jsonRoomCxlRequest := `{
		"Ref":"32516014"
	}`

	var roomCxlRequest models.BookingCancelRequest
	err := json.Unmarshal([]byte(jsonRoomCxlRequest), &roomCxlRequest)
	if err != nil {
		t.Errorf("Cannot parse request json : %s", err)
		return
	}

	roomCxlResponse := restelClient.GetBookingCxl(&roomCxlRequest)

	resultStr, err := json.Marshal(roomCxlResponse)
	if err != nil {
		t.Errorf("Wrong response json : %s", err)
		return
	}
	fmt.Printf("\nHBE Get Room Cxl Result = %s\n", resultStr)
}
