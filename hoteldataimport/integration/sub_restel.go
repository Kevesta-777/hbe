package integration

import (
	"encoding/json"
	"fmt"

	"github.com/jinzhu/gorm"
	"roomres/hoteldataimport/restel"
)

func processRestelHotel(
	hotel *restel.Restel_HotelInfo,
	db *gorm.DB,
) {
	if hotel.Content == "" {
		return
	}

	var hotelMain restel.Hotel
	var roomTypes []*restel.RoomType
	if hotel.Content != "" {
		json.Unmarshal([]byte(hotel.Content), &hotelMain)
	}
	if hotel.RoomType != "" {
		json.Unmarshal([]byte(hotel.RoomType), &roomTypes)
		fmt.Printf("roomTypes = %d\n", len(roomTypes))
	}

	generalData, err := ConvertRestelGeneral(&hotelMain)
	if err != nil {
		fmt.Printf("Error on restel general conversion : %s\n", err)
		return
	}

	//fmt.Printf("generalData = %s\n", generalData)
	/*
		var hotelResult Hotel
		db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_GENERAL}).Assign(&Hotel{
			ProviderId: PROVIDER_ID_RESTEL,
			HotelRef:   hotel.Id,
			Type:       CONTENT_ITEM_GENERAL,
			Data:       generalData,
		}).FirstOrCreate(&hotelResult)

	*/

	db.Create(&Hotel{
		ProviderId: PROVIDER_ID_RESTEL,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_GENERAL,
		Data:       generalData,
	})

	if hotelMain.Images != nil {
		imagesData, err := ConvertRestelImages(hotelMain.Images)
		if err != nil {
			fmt.Printf("Error on restel images conversion : %s\n", err)
			return
		}

		//fmt.Printf("imagedata = %s\n", imagesData)
		/*
			db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_IMAGE}).Assign(&Hotel{
				ProviderId: PROVIDER_ID_RESTEL,
				HotelRef:   hotel.Id,
				Type:       CONTENT_ITEM_IMAGE,
				Data:       imagesData,
			}).FirstOrCreate(&hotelResult)

		*/

		db.Create(&Hotel{
			ProviderId: PROVIDER_ID_RESTEL,
			HotelRef:   hotel.Id,
			Type:       CONTENT_ITEM_IMAGE,
			Data:       imagesData,
		})
	}

	if hotelMain.Facilities != nil {
		facilitiesData, err := ConvertRestelFacilities(hotelMain.Facilities)
		if err != nil {
			fmt.Printf("Error on restel facilities conversion : %s\n", err)
			return
		}
		//fmt.Printf("facilitiesData = %s\n", facilitiesData)
		/*
			db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_FACILITY}).Assign(&Hotel{
				ProviderId: PROVIDER_ID_RESTEL,
				HotelRef:   hotel.Id,
				Type:       CONTENT_ITEM_FACILITY,
				Data:       facilitiesData,
			}).FirstOrCreate(&hotelResult)

		*/

		db.Create(&Hotel{
			ProviderId: PROVIDER_ID_RESTEL,
			HotelRef:   hotel.Id,
			Type:       CONTENT_ITEM_FACILITY,
			Data:       facilitiesData,
		})
	}

	if roomTypes != nil && len(roomTypes) > 0 {
		roomsData, err := ConvertRestelRooms(roomTypes)
		if err != nil {
			fmt.Printf("Error on restel rooms conversion : %s\n", err)
			return
		}
		//fmt.Printf("roomsData = %s\n", roomsData)
		/*
			db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_ROOM}).Assign(&Hotel{
				ProviderId: PROVIDER_ID_RESTEL,
				HotelRef:   hotel.Id,
				Type:       CONTENT_ITEM_ROOM,
				Data:       roomsData,
			}).FirstOrCreate(&hotelResult)

		*/

		db.Create(&Hotel{
			ProviderId: PROVIDER_ID_RESTEL,
			HotelRef:   hotel.Id,
			Type:       CONTENT_ITEM_ROOM,
			Data:       roomsData,
		})
	}

	addressData, err := ConvertRestelDestinations(&hotelMain)
	if err != nil {
		fmt.Printf("Error on restel addresses conversion : %s\n", err)
		return
	}
	//fmt.Printf("addressData = %s\n", addressData)
	/*
		db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_DESTINATION}).Assign(&Hotel{
			ProviderId: PROVIDER_ID_RESTEL,
			HotelRef:   hotel.Id,
			Type:       CONTENT_ITEM_DESTINATION,
			Data:       addressData,
		}).FirstOrCreate(&hotelResult)

	*/
	db.Create(&Hotel{
		ProviderId: PROVIDER_ID_RESTEL,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_DESTINATION,
		Data:       addressData,
	})

	descriptionsData, err := ConvertRestelDescriptions(hotelMain.Description)
	if err != nil {
		fmt.Printf("Error on restel descriptions conversion : %s\n", err)
		return
	}
	//fmt.Printf("descriptionsData = %s\n", descriptionsData)
	/*
		db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_DESCRIPTION}).Assign(&Hotel{
			ProviderId: PROVIDER_ID_RESTEL,
			HotelRef:   hotel.Id,
			Type:       CONTENT_ITEM_DESCRIPTION,
			Data:       descriptionsData,
		}).FirstOrCreate(&hotelResult)

	*/

	db.Create(&Hotel{
		ProviderId: PROVIDER_ID_RESTEL,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_DESCRIPTION,
		Data:       descriptionsData,
	})
}
