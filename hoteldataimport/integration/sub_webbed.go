package integration

import (
	"encoding/json"
	"fmt"

	"github.com/jinzhu/gorm"
	"roomres/hoteldataimport/webbed"
)

func processWebBedHotel(
	hotel *webbed.WebBed_Hotel,
	db *gorm.DB,
) {
	if hotel.Content == "" {
		return
	}

	var hotelMain webbed.Hotel
	json.Unmarshal([]byte(hotel.Content), &hotelMain)

	generalData, err := ConvertWebBedGeneral(&hotelMain)
	if err != nil {
		fmt.Printf("Error on webbed general conversion : %s\n", err)
		return
	}

	//fmt.Printf("generalData = %s\n", generalData)
	/*var hotelResult Hotel
	db.Where(&Hotel{ProviderId: PROVIDER_ID_WEBBED, HotelRef: hotel.Id, Type: CONTENT_ITEM_GENERAL}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_WEBBED,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_GENERAL,
		Data:       generalData,
	}).FirstOrCreate(&hotelResult)*/

	db.Create(&Hotel{
		ProviderId: PROVIDER_ID_WEBBED,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_GENERAL,
		Data:       generalData,
	})

	//fmt.Printf("hotel imported : %v\n", hotelResult)

	if hotelMain.Images != nil && len(hotelMain.Images) > 0 {
		imagesData, err := ConvertWebBedImages(hotelMain.Images)
		if err != nil {
			fmt.Printf("Error on webbed images conversion : %s\n", err)
			return
		}

		//var hotelResult Hotel

		//fmt.Printf("imagedata = %s\n", imagesData)
		/*db.Where(&Hotel{ProviderId: PROVIDER_ID_WEBBED, HotelRef: hotel.Id, Type: CONTENT_ITEM_IMAGE}).Assign(&Hotel{
			ProviderId: PROVIDER_ID_WEBBED,
			HotelRef:   hotel.Id,
			Type:       CONTENT_ITEM_IMAGE,
			Data:       imagesData,
		}).FirstOrCreate(&hotelResult)
		*/

		db.Create(&Hotel{
			ProviderId: PROVIDER_ID_WEBBED,
			HotelRef:   hotel.Id,
			Type:       CONTENT_ITEM_IMAGE,
			Data:       imagesData,
		})
	}

	//fmt.Printf("images imported : %v\n", hotelResult)

	if hotelMain.Features != nil {
		facilitiesData, err := ConvertWebBedFacilities(hotelMain.Features)
		if err != nil {
			fmt.Printf("Error on webbed facilities conversion : %s\n", err)
			return
		}

		/*var hotelResult Hotel
		//fmt.Printf("facilitiesData = %s\n", facilitiesData)
		db.Where(&Hotel{ProviderId: PROVIDER_ID_WEBBED, HotelRef: hotel.Id, Type: CONTENT_ITEM_FACILITY}).Assign(&Hotel{
			ProviderId: PROVIDER_ID_WEBBED,
			HotelRef:   hotel.Id,
			Type:       CONTENT_ITEM_FACILITY,
			Data:       facilitiesData,
		}).FirstOrCreate(&hotelResult)

		*/

		db.Create(&Hotel{
			ProviderId: PROVIDER_ID_WEBBED,
			HotelRef:   hotel.Id,
			Type:       CONTENT_ITEM_FACILITY,
			Data:       facilitiesData,
		})
	}

	if hotelMain.RoomTypes != nil {
		roomsData, err := ConvertWebBedRooms(hotelMain.RoomTypes)
		if err != nil {
			fmt.Printf("Error on webbed rooms conversion : %s\n", err)
			return
		}

		/*var hotelResult Hotel
		//fmt.Printf("roomsData = %s\n", roomsData)
		db.Where(&Hotel{ProviderId: PROVIDER_ID_WEBBED, HotelRef: hotel.Id, Type: CONTENT_ITEM_ROOM}).Assign(&Hotel{
			ProviderId: PROVIDER_ID_WEBBED,
			HotelRef:   hotel.Id,
			Type:       CONTENT_ITEM_ROOM,
			Data:       roomsData,
		}).FirstOrCreate(&hotelResult)

		*/

		db.Create(&Hotel{
			ProviderId: PROVIDER_ID_WEBBED,
			HotelRef:   hotel.Id,
			Type:       CONTENT_ITEM_ROOM,
			Data:       roomsData,
		})
	}

	addressData, err := ConvertWebBedDestinations(&hotelMain)
	if err != nil {
		fmt.Printf("Error on webbed addresses conversion : %s\n", err)
		return
	}

	{
		/*var hotelResult Hotel

		//fmt.Printf("addressData = %s\n", addressData)
		db.Where(&Hotel{ProviderId: PROVIDER_ID_WEBBED, HotelRef: hotel.Id, Type: CONTENT_ITEM_DESTINATION}).Assign(&Hotel{
			ProviderId: PROVIDER_ID_WEBBED,
			HotelRef:   hotel.Id,
			Type:       CONTENT_ITEM_DESTINATION,
			Data:       addressData,
		}).FirstOrCreate(&hotelResult)

		fmt.Printf("addresses imported : %v\n", hotelResult)

		*/

		db.Create(&Hotel{
			ProviderId: PROVIDER_ID_WEBBED,
			HotelRef:   hotel.Id,
			Type:       CONTENT_ITEM_DESTINATION,
			Data:       addressData,
		})
	}

	{
		//var hotelResult Hotel

		descriptionsData, err := ConvertWebBedDescriptions(hotelMain.Description)
		if err != nil {
			fmt.Printf("Error on webbed descriptions conversion : %s\n", err)
			return
		}
		//fmt.Printf("descriptionsData = %s\n", descriptionsData)
		/*db.Where(&Hotel{ProviderId: PROVIDER_ID_WEBBED, HotelRef: hotel.Id, Type: CONTENT_ITEM_DESCRIPTION}).Assign(&Hotel{
			ProviderId: PROVIDER_ID_WEBBED,
			HotelRef:   hotel.Id,
			Type:       CONTENT_ITEM_DESCRIPTION,
			Data:       descriptionsData,
		}).FirstOrCreate(&hotelResult)

		*/

		db.Create(&Hotel{
			ProviderId: PROVIDER_ID_WEBBED,
			HotelRef:   hotel.Id,
			Type:       CONTENT_ITEM_DESCRIPTION,
			Data:       descriptionsData,
		})
	}
}
