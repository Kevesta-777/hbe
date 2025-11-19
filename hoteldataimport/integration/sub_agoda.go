package integration

import (
	"encoding/json"
	"fmt"
	"github.com/jinzhu/gorm"
	"roomres/hoteldataimport/agoda"
	"time"
)

func processAgodaImages(hotel *agoda.AGODA_Hotel, db *gorm.DB) {
	if hotel.Pictures == "" {
		return
	}

	var images []*agoda.Image
	json.Unmarshal([]byte(hotel.Pictures), &images)
	//fmt.Printf("Original Images = %s, %+v\n", hotel.Pictures, images)

	//save image
	contentData, err := ConvertAgodaImages(images)
	if err != nil {
		fmt.Printf("Error on agoda image conversion : %s\n", err)
		return
	}
	//fmt.Printf("Image = %s\n", contentData)
	/*var temp Hotel
	db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_IMAGE}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_AGODA,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_IMAGE,
		Data:       contentData,
	}).FirstOrCreate(&temp)

	*/

	db.Create(&Hotel{
		ProviderId: PROVIDER_ID_AGODA,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_IMAGE,
		Data:       contentData,
	})
}

func processAgodaDescriptions(hotel *agoda.AGODA_Hotel, db *gorm.DB) {
	if hotel.Description == "" {
		return
	}

	var description *agoda.Description
	json.Unmarshal([]byte(hotel.Description), &description)
	//fmt.Printf("Original Images = %s, %+v\n", hotel.Pictures, images)

	//save image
	contentData, err := ConvertAgodaDescription(description)
	if err != nil {
		fmt.Printf("Error on agoda description conversion : %s\n", err)
		return
	}
	//fmt.Printf("Image = %s\n", contentData)
	/*var temp Hotel
	db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_DESCRIPTION}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_AGODA,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_DESCRIPTION,
		Data:       contentData,
	}).FirstOrCreate(&temp)

	*/

	db.Create(&Hotel{
		ProviderId: PROVIDER_ID_AGODA,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_DESCRIPTION,
		Data:       contentData,
	})
}

func processAgodaFacilities(hotel *agoda.AGODA_Hotel, db *gorm.DB) {
	if hotel.Facilities == "" {
		return
	}

	var facilities []*agoda.Facility
	json.Unmarshal([]byte(hotel.Facilities), &facilities)
	//fmt.Printf("Original Images = %s, %+v\n", hotel.Pictures, images)

	//save image
	contentData, err := ConvertAgodaFacilities(facilities)
	if err != nil {
		fmt.Printf("Error on agoda facility conversion : %s\n", err)
		return
	}
	//fmt.Printf("Image = %s\n", contentData)
	/*var temp Hotel
	db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_FACILITY}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_AGODA,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_FACILITY,
		Data:       contentData,
	}).FirstOrCreate(&temp)

	*/

	db.Create(&Hotel{
		ProviderId: PROVIDER_ID_AGODA,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_FACILITY,
		Data:       contentData,
	})
}

func processAgodaDestinations(hotel *agoda.AGODA_Hotel, db *gorm.DB) {
	if hotel.Address == "" {
		return
	}

	var address *agoda.Address
	json.Unmarshal([]byte(hotel.Address), &address)
	//fmt.Printf("Original Images = %s, %+v\n", hotel.Pictures, images)

	//save image
	contentData, err := ConvertAgodaDestination(address)
	if err != nil {
		fmt.Printf("Error on agoda destination conversion : %s\n", err)
		return
	}
	//fmt.Printf("Image = %s\n", contentData)
	/*var temp Hotel
	db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_DESTINATION}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_AGODA,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_DESTINATION,
		Data:       contentData,
	}).FirstOrCreate(&temp)

	*/

	db.Create(&Hotel{
		ProviderId: PROVIDER_ID_AGODA,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_DESTINATION,
		Data:       contentData,
	})
}

func processAgodaRooms(hotel *agoda.AGODA_Hotel, db *gorm.DB) {
	if hotel.RoomTypes == "" {
		//fmt.Println(hotel.Id)
		return
	}

	var rooms []*agoda.RoomType
	err1 := json.Unmarshal([]byte(hotel.RoomTypes), &rooms)
	if err1 != nil {
		fmt.Printf("Error on agoda rooms Unmarshal : %s\n", err1)
		return
	}

	//fmt.Printf("Original Images = %s, %+v\n", hotel.Pictures, images)

	//save image
	contentData, err := ConvertAgodaRooms(rooms)
	if err != nil {
		fmt.Printf("Error on agoda rooms conversion : %s\n", err)
		return
	}
	//fmt.Printf("Image = %s\n", contentData)

	var temp []*Hotel

	db.Raw(`
			select id, provider_id, hotel_ref, content_item_enum 
			from hotel where provider_id = ? and hotel_ref = ? and content_item_enum = ?`,
		PROVIDER_ID_AGODA, fmt.Sprintf("agoda_%s", hotel.Id), CONTENT_ITEM_ROOM).Find(&temp)

	if len(temp) > 0 {

		//fmt.Println(*temp[0])

		temp[0].UpdatedAt = time.Now().UTC()
		temp[0].Data = contentData

		//db.Save(temp[0])

		err := db.Exec(`update hotel set content_item_data = ?, updated_at = ? where id = ?`,
			temp[0].Data, temp[0].UpdatedAt, temp[0].Id)

		if err.Error != nil {
			fmt.Println(err.Error)
		}

	} else {

		err := db.Create(&Hotel{
			ProviderId: PROVIDER_ID_AGODA,
			HotelRef:   fmt.Sprintf("agoda_%s", hotel.Id),
			Type:       CONTENT_ITEM_ROOM,
			Data:       contentData,
			UpdatedAt:  time.Now().UTC(),
		})

		if err.Error != nil {
			fmt.Println(err.Error)
		}
	}
	/*
		db.Where(&Hotel{HotelRef: fmt.Sprintf("agoda_%s", hotel.Id), Type: CONTENT_ITEM_ROOM, ProviderId: PROVIDER_ID_AGODA}).Assign(&Hotel{
			ProviderId: PROVIDER_ID_AGODA,
			HotelRef:   fmt.Sprintf("agoda_%s", hotel.Id),
			Type:       CONTENT_ITEM_ROOM,
			Data:       contentData,
			UpdatedAt:  time.Now().UTC(),
		}).FirstOrCreate(&temp)
	*/
}

func processAgodaGeneral(hotel *agoda.AGODA_Hotel, db *gorm.DB) {
	if hotel.Content == "" {
		return
	}

	var hotelMain *agoda.Hotel
	json.Unmarshal([]byte(hotel.Content), &hotelMain)
	//fmt.Printf("Original Images = %s, %+v\n", hotel.Pictures, images)

	//save image
	contentData, err := ConvertAgodaGeneral(hotelMain)
	if err != nil {
		fmt.Printf("Error on agoda general conversion : %s\n", err)
		return
	}
	//fmt.Printf("Image = %s\n", contentData)
	/*var temp Hotel
	db.Where(&Hotel{HotelRef: hotel.Id, Type: CONTENT_ITEM_GENERAL}).Assign(&Hotel{
		ProviderId: PROVIDER_ID_AGODA,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_GENERAL,
		Data:       contentData,
	}).FirstOrCreate(&temp)

	*/

	db.Create(&Hotel{
		ProviderId: PROVIDER_ID_AGODA,
		HotelRef:   hotel.Id,
		Type:       CONTENT_ITEM_GENERAL,
		Data:       contentData,
	})
}
