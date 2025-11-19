package main

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"

	"roomres/restel"
)

func main() {
	//clausu:xml490952 //User password
	//codigousu:TJYU   // User Code
	//afiliacio:RS     // Client
	//secacc:123477    // Access Code
	//codusu:E32643	   // Not neccessary
	hotelProviderSetting := models.HotelProviderSettings{
		ProviderId: 1,
		UserName:   "TJYU",
		SecretKey:  "xml490952",
		SiteId:     "RS",
		ApiKey:     "123477",

		ProfileCurrency: "",
		ProfileCountry:  "",

		AuthEndPoint:       "",
		AuthRefreshEndPont: "",
		ServiceEndPoint:    "",

		Metadata: "",

		HotelsPerBatch:  3,
		NumberOfThreads: 3,
		SmartTimeout:    3000,
	}
	restelClient := restel.NewHotelBookingProvider(&hotelProviderSetting)
	restelClient.Init()

	// restelSearchRequest := restel.RestelHotelSearchRequest{
	// 	Hotel:           "",
	// 	Country:         "ES",
	// 	Province:        "ESBCN",
	// 	Category:        0,
	// 	Radius:          9,
	// 	CheckInDate:     "08/20/2018",
	// 	CheckOutDate:    "08/30/2018",
	// 	Affiliation:     "HA",
	// 	UserCode:        "LOVI3",
	// 	Type1RoomNumber: 1,
	// 	Type1Guest:      "2-1",
	// 	Type1ChildAges:  "8",
	// 	Type2RoomNumber: 0,
	// 	Type2Guest:      "0",
	// 	Type2ChildAges:  "",
	// 	Type3RoomNumber: 0,
	// 	Type3Guest:      "0",
	// 	Type3ChildAges:  "",
	// 	Language:        0,
	// 	Duplicated:      1,
	// 	CompressedXML:   2,
	// 	Information:     0,
	// }
	// searchRequest2 := restel.RestelSearchRequestToHbeSearchRequest(&restelSearchRequest)
	// jsonSearchRequest2, _ := json.Marshal(searchRequest2)
	// fmt.Printf("HBE Search Request = %s\n", jsonSearchRequest2)

	//Multiple Hotel Search
	// jsonSearchRequest := `{
	// 	"CheckIn":"2018-08-20",
	// 	"CheckOut":"2018-08-21",
	// 	"Rooms":[{"adults":2,"children":1,"cots":0,"childages":[{"age":8}]}],
	// 	"Lat":0,
	// 	"Lon":0,
	// 	"HotelIds":["ES|ESBCN|HA|LOVI3|"],
	// 	"ExternalRefs":["0","9","0","2","0"],
	// 	"CurrencyCode":"",
	// 	"SpecificRoomRefs":null,
	// 	"Details":false,
	// 	"Packaging":false,
	// 	"SortType":"",
	// 	"AutocompleteId":"",
	// 	"HotelFilterId":"",
	// 	"RecommendationOnly":false,
	// 	"MaxPrice":0,
	// 	"MinPrice":0,
	// 	"StarRatings":null,
	// 	"PageIndex":1,
	// 	"PageSize":10}`

	jsonSearchRequest := `{
		"CheckIn":"2018-08-20",
		"CheckOut":"2018-08-21",
		"Rooms":[{"adults":2,"children":1,"cots":0,"childages":[{"age":8}]}],
		"Lat":0,
		"Lon":0,
		"HotelIds":["ES|ESBCN|HA|LOVI3|626886#"],
		"ExternalRefs":["0","9","0","2","0"],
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
		fmt.Printf("Cannot parse json : %s", err)
		return
	}

	searchResponse := restelClient.SearchRequest(&searchRequest)

	resultStr, _ := json.Marshal(searchResponse)
	fmt.Printf("HBE Search Result = %s\n", resultStr)
}
