package integration

import (
	"encoding/json"
	"fmt"

	"github.com/jinzhu/gorm"
	"roomres/hoteldataimport/gta"
)

func processGtaHotel(
	hotel *gta.Gta_Hotel,
	db *gorm.DB,
) {
	if hotel.Content == "" {
		return
	}

	var hotelMain gta.Hotel
	json.Unmarshal([]byte(hotel.Content), &hotelMain)

	generalData, err := ConvertGtaGeneral(&hotelMain)
	if err != nil {
		fmt.Printf("Error on gta general conversion : %s\n", err)
		return
	}

	//fmt.Printf("generalData = %s\n", generalData)
	var hotelResult Hotel
	db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_GENERAL}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_GTA,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_GENERAL,
		Data:       generalData,
	}).FirstOrCreate(&hotelResult)

	hotelInformation := hotelMain.HotelInformation
	if hotelInformation != nil && hotelInformation.Links != nil && hotelInformation.Links.ImageLinks != nil {
		imagesData, err := ConvertGtaImages(hotelMain.HotelInformation.Links.ImageLinks.ImageLink)
		if err != nil {
			fmt.Printf("Error on gta images conversion : %s\n", err)
			return
		}

		//fmt.Printf("imagedata = %s\n", imagesData)
		db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_IMAGE}).Assign(&Hotel{
			ProviderId: PROVIDER_ID_GTA,
			HotelRef:   hotel.Id,
			Type:       CONTENT_ITEM_IMAGE,
			Data:       imagesData,
		}).FirstOrCreate(&hotelResult)
	}

	if hotelInformation.Facilities != nil && hotelInformation.Facilities.Facility != nil {
		facilitiesData, err := ConvertGtaFacilities(hotelInformation.Facilities.Facility)
		if err != nil {
			fmt.Printf("Error on gta facilities conversion : %s\n", err)
			return
		}
		//fmt.Printf("facilitiesData = %s\n", facilitiesData)
		db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_FACILITY}).Assign(&Hotel{
			ProviderId: PROVIDER_ID_GTA,
			HotelRef:   hotel.Id,
			Type:       CONTENT_ITEM_FACILITY,
			Data:       facilitiesData,
		}).FirstOrCreate(&hotelResult)
	}

	if hotelInformation.RoomTypes != nil && hotelInformation.RoomTypes.RoomType != nil {
		roomsData, err := ConvertGtaRooms(hotelInformation.RoomTypes.RoomType)
		if err != nil {
			fmt.Printf("Error on gta rooms conversion : %s\n", err)
			return
		}
		//fmt.Printf("roomsData = %s\n", roomsData)
		db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_ROOM}).Assign(&Hotel{
			ProviderId: PROVIDER_ID_GTA,
			HotelRef:   hotel.Id,
			Type:       CONTENT_ITEM_ROOM,
			Data:       roomsData,
		}).FirstOrCreate(&hotelResult)
	}

	addressData, err := ConvertGtaDestinations(&hotelMain)
	if err != nil {
		fmt.Printf("Error on gta addresses conversion : %s\n", err)
		return
	}
	//fmt.Printf("addressData = %s\n", addressData)
	db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_DESTINATION}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_GTA,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_DESTINATION,
		Data:       addressData,
	}).FirstOrCreate(&hotelResult)

	descriptionsData, err := ConvertGtaDescriptions(hotelInformation.Reports)
	if err != nil {
		fmt.Printf("Error on gta descriptions conversion : %s\n", err)
		return
	}
	//fmt.Printf("descriptionsData = %s\n", descriptionsData)
	db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_DESCRIPTION}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_GTA,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_DESCRIPTION,
		Data:       descriptionsData,
	}).FirstOrCreate(&hotelResult)
}
