package integration

import (
	"encoding/json"
	"fmt"

	"github.com/jinzhu/gorm"
	"roomres/hoteldataimport/hoteldo"
)

func processHotelDoHotel(
	hotel *hoteldo.HotelDO_HotelInformation,
	db *gorm.DB,
) {
	if hotel.Content == "" {
		return
	}

	var hotelMain hoteldo.Hotel
	json.Unmarshal([]byte(hotel.Content), &hotelMain)

	generalData, err := ConvertHotelDoGeneral(&hotelMain)
	if err != nil {
		fmt.Printf("Error on hoteldo general conversion : %s\n", err)
		return
	}

	//fmt.Printf("generalData = %s\n", generalData)
	var hotelResult Hotel
	db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_GENERAL}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_HOTELDO,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_GENERAL,
		Data:       generalData,
	}).FirstOrCreate(&hotelResult)

	if hotelMain.Galleries != nil && hotelMain.Galleries.Image != nil {
		imagesData, err := ConvertHotelDoImages(hotelMain.Galleries.Image)
		if err != nil {
			fmt.Printf("Error on hoteldo images conversion : %s\n", err)
			return
		}

		//fmt.Printf("imagedata = %s\n", imagesData)
		db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_IMAGE}).Assign(&Hotel{
			ProviderId: PROVIDER_ID_HOTELDO,
			HotelRef:   hotel.Id,
			Type:       CONTENT_ITEM_IMAGE,
			Data:       imagesData,
		}).FirstOrCreate(&hotelResult)
	}

	if hotelMain.Facilities != nil && hotelMain.Facilities.Comfort != nil {
		facilitiesData, err := ConvertHotelDoFacilities(hotelMain.Facilities.Comfort)
		if err != nil {
			fmt.Printf("Error on hoteldo facilities conversion : %s\n", err)
			return
		}
		//fmt.Printf("facilitiesData = %s\n", facilitiesData)
		db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_FACILITY}).Assign(&Hotel{
			ProviderId: PROVIDER_ID_HOTELDO,
			HotelRef:   hotel.Id,
			Type:       CONTENT_ITEM_FACILITY,
			Data:       facilitiesData,
		}).FirstOrCreate(&hotelResult)
	}

	// if hotelInformation.RoomTypes != nil && hotelInformation.RoomTypes.RoomType != nil {
	// 	roomsData, err := ConvertHotelDoRooms(hotelInformation.RoomTypes.RoomType)
	// 	if err != nil {
	// 		fmt.Printf("Error on hoteldo rooms conversion : %s\n", err)
	// 		return
	// 	}
	// 	//fmt.Printf("roomsData = %s\n", roomsData)
	// 	db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_ROOM}).Assign(&Hotel{
	// 		ProviderId: PROVIDER_ID_HOTELDO,
	// 		HotelRef:   hotel.Id,
	// 		Type:       CONTENT_ITEM_ROOM,
	// 		Data:       roomsData,
	// 	}).FirstOrCreate(&hotelResult)
	// }

	addressData, err := ConvertHotelDoDestinations(hotelMain.Address)
	if err != nil {
		fmt.Printf("Error on hoteldo addresses conversion : %s\n", err)
		return
	}
	//fmt.Printf("addressData = %s\n", addressData)
	db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_DESTINATION}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_HOTELDO,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_DESTINATION,
		Data:       addressData,
	}).FirstOrCreate(&hotelResult)

	descriptionsData, err := ConvertHotelDoDescriptions(hotelMain.Description)
	if err != nil {
		fmt.Printf("Error on hoteldo descriptions conversion : %s\n", err)
		return
	}
	//fmt.Printf("descriptionsData = %s\n", descriptionsData)
	db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_DESCRIPTION}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_HOTELDO,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_DESCRIPTION,
		Data:       descriptionsData,
	}).FirstOrCreate(&hotelResult)
}
