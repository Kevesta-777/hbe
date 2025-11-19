package integration

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/jinzhu/gorm"
	"roomres/hoteldataimport/hb"
)

func FindHotel(db *gorm.DB, providerId int, hotelRef string, contentType int) *Hotel {

	var hotel Hotel

	db.Find(&hotel, "provider_id = ? and hotel_ref = ? and content_item_enum = ?", providerId, hotelRef, contentType)

	if hotel.Id > 0 {
		return &hotel
	}

	return nil
}

func UpdateHotel(db *gorm.DB, hotel *Hotel) {

	var hotelDb = FindHotel(db, hotel.ProviderId, hotel.HotelRef, hotel.Type)

	if hotelDb == nil {

		db.Create(hotel)
	} else {

		hotelDb.Data = hotel.Data
		hotelDb.UpdatedAt = time.Now()

		db.Save(hotelDb)
	}
}

func processHBHotel(
	hotel *hb.HB_Hotel,
	db *gorm.DB,
	categoryMap map[string]*hb.Category,
	imageTypeMap map[string]*hb.ImageType,
	facilityTypeMap map[int]*hb.FacilityType,
	facilityGroupMap map[int]*hb.FacilityGroup,
	countryMap map[string]*hb.Country,
	roomTypeMap map[string]*hb.RoomType,
) {
	if hotel.Content == "" {
		return
	}

	var hotelMain hb.Hotel
	err1 := json.Unmarshal([]byte(hotel.Content), &hotelMain)

	if err1 != nil {
		fmt.Printf("Error on hotelbed general conversion : %s %s -------------------- %v\n", hotel.Content, err1, hotelMain)
	}

	generalData, err := ConvertHBGeneral(&hotelMain, categoryMap)
	if err != nil {
		fmt.Printf("Error on hotelbed general conversion : %s\n", err)
		return
	}

	//fmt.Printf("generalData = %s\n", generalData)
	/*var hotelResult Hotel
	db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_GENERAL}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_HB,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_GENERAL,
		Data:       generalData,
	}).FirstOrCreate(&hotelResult)

	*/


	UpdateHotel(db, &Hotel{
		ProviderId: PROVIDER_ID_HB,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_GENERAL,
		Data:       generalData,
	})


	imagesData, err := ConvertHBImages(hotelMain.Images, imageTypeMap)
	if err != nil {
		fmt.Printf("Error on hotelbed images conversion : %s\n", err)
		return
	}

	//fmt.Printf("imagedata = %s\n", imagesData)
	/*db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_IMAGE}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_HB,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_IMAGE,
		Data:       imagesData,
	}).FirstOrCreate(&hotelResult)

	*/


	UpdateHotel(db, &Hotel{
		ProviderId: PROVIDER_ID_HB,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_IMAGE,
		Data:       imagesData,
	})


	facilitiesData, err := ConvertHBFacilities(hotelMain.Facilities, facilityTypeMap, facilityGroupMap)
	if err != nil {
		fmt.Printf("Error on hotelbed facilities conversion : %s\n", err)
		return
	}
	//fmt.Printf("facilitiesData = %s\n", facilitiesData)
	/*db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_FACILITY}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_HB,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_FACILITY,
		Data:       facilitiesData,
	}).FirstOrCreate(&hotelResult)

	*/

	UpdateHotel(db, &Hotel{
		ProviderId: PROVIDER_ID_HB,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_FACILITY,
		Data:       facilitiesData,
	})



	roomsData, err := ConvertHBRooms(hotelMain.Rooms, roomTypeMap)
	if err != nil {
		fmt.Printf("Error on hotelbed rooms conversion : %s\n", err)
		return
	}
	//fmt.Printf("roomsData = %s\n", roomsData)
	/*db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_ROOM}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_HB,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_ROOM,
		Data:       roomsData,
	}).FirstOrCreate(&hotelResult)

	*/

	UpdateHotel(db, &Hotel{
		ProviderId: PROVIDER_ID_HB,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_ROOM,
		Data:       roomsData,
	})


	addressData, err := ConvertHBDestinations(&hotelMain, countryMap)
	if err != nil {
		fmt.Printf("Error on hotelbed addresses conversion : %s\n", err)
		//return
	} else {

		UpdateHotel(db, &Hotel{
			ProviderId: PROVIDER_ID_HB,
			HotelRef:   hotel.Id,
			Type:       CONTENT_ITEM_DESTINATION,
			Data:       addressData,
		})
	}
	//fmt.Printf("addressData = %s\n", addressData)
	/*db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_DESTINATION}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_HB,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_DESTINATION,
		Data:       addressData,
	}).FirstOrCreate(&hotelResult)

	*/




	descriptionsData, err := ConvertHBDescriptions(hotelMain.Description["content"])
	if err != nil {
		fmt.Printf("Error on hotelbed descriptions conversion : %s\n", err)
		return
	}
	//fmt.Printf("descriptionsData = %s\n", descriptionsData)
	/*db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_DESCRIPTION}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_HB,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_DESCRIPTION,
		Data:       descriptionsData,
	}).FirstOrCreate(&hotelResult)

	*/

	UpdateHotel(db, &Hotel{
		ProviderId: PROVIDER_ID_HB,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_DESCRIPTION,
		Data:       descriptionsData,
	})

}
