package integration

import (
	"encoding/json"
	"fmt"

	"github.com/jinzhu/gorm"
	"roomres/hoteldataimport/ta"
)

func processTAHotel(
	hotel *ta.TA_Hotel,
	db *gorm.DB,
) {
	if hotel.Content == "" {
		return
	}

	var products []*ta.ProductInfo
	json.Unmarshal([]byte(hotel.Content), &products)

	generalData, err := ConvertTAGeneral(products[0])
	if err != nil {
		fmt.Printf("Error on ta general conversion : %s\n", err)
		return
	}

	//fmt.Printf("generalData = %s\n", generalData)
	var hotelResult Hotel
	db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_GENERAL}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_TA,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_GENERAL,
		Data:       generalData,
	}).FirstOrCreate(&hotelResult)

	imagesData, err := ConvertTAImages(products[0])
	if err != nil {
		fmt.Printf("Error on ta images conversion : %s\n", err)
		return
	}

	//fmt.Printf("imagedata = %s\n", imagesData)
	db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_IMAGE}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_TA,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_IMAGE,
		Data:       imagesData,
	}).FirstOrCreate(&hotelResult)

	// if hotelMain.Services != nil {
	// 	facilitiesData, err := ConvertTAFacilities(hotelMain.Services)
	// 	if err != nil {
	// 		fmt.Printf("Error on ta facilities conversion : %s\n", err)
	// 		return
	// 	}
	// 	//fmt.Printf("facilitiesData = %s\n", facilitiesData)
	// 	db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_FACILITY}).Assign(&Hotel{
	// 		ProviderId: PROVIDER_ID_TA,
	// 		HotelRef:   hotel.Id,
	// 		Type:       CONTENT_ITEM_FACILITY,
	// 		Data:       facilitiesData,
	// 	}).FirstOrCreate(&hotelResult)
	// }

	roomsData, err := ConvertTARooms(products)
	if err != nil {
		fmt.Printf("Error on ta rooms conversion : %s\n", err)
		return
	}
	//fmt.Printf("roomsData = %s\n", roomsData)
	db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_ROOM}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_TA,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_ROOM,
		Data:       roomsData,
	}).FirstOrCreate(&hotelResult)

	addressData, err := ConvertTADestinations(products[0])
	if err != nil {
		fmt.Printf("Error on ta addresses conversion : %s\n", err)
		return
	}
	//fmt.Printf("addressData = %s\n", addressData)
	db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_DESTINATION}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_TA,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_DESTINATION,
		Data:       addressData,
	}).FirstOrCreate(&hotelResult)

	descriptionsData, err := ConvertTADescriptions(products[0])
	if err != nil {
		fmt.Printf("Error on ta descriptions conversion : %s\n", err)
		return
	}
	//fmt.Printf("descriptionsData = %s\n", descriptionsData)
	db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_DESCRIPTION}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_TA,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_DESCRIPTION,
		Data:       descriptionsData,
	}).FirstOrCreate(&hotelResult)
}
