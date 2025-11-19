package integration

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/jinzhu/gorm"
	"roomres/hoteldataimport/agoda"
	"roomres/hoteldataimport/gta"
	"roomres/hoteldataimport/hb"
	"roomres/hoteldataimport/hoteldo"
	"roomres/hoteldataimport/restel"
	"roomres/hoteldataimport/ta"
	"roomres/hoteldataimport/webbed"
)

const (
	PROVIDER_ID_GTA     = 2
	PROVIDER_ID_HB      = 3
	PROVIDER_ID_AGODA   = 6
	PROVIDER_ID_TA      = 10
	PROVIDER_ID_HOTELDO = 12
	PROVIDER_ID_RESTEL  = 11
	PROVIDER_ID_WEBBED  = 14
)

const (
	CONTENT_ITEM_GENERAL     = 1
	CONTENT_ITEM_DESCRIPTION = 2
	CONTENT_ITEM_IMAGE       = 3
	CONTENT_ITEM_ROOM        = 4
	CONTENT_ITEM_FACILITY    = 5
	CONTENT_ITEM_DESTINATION = 6
)

func ProcessAgoda(db *gorm.DB) {
	//read agoda images from db
	var hotelCount int
	db.Table("agoda_hotels").Count(&hotelCount)

	for i := 0; i < hotelCount; i += 50 {
		hotels := []*agoda.AGODA_Hotel{}
		db.Offset(i).Limit(50).Find(&hotels)
		fmt.Printf("Processing Hotels #%d - #%d - %d\n", i+1, i+50, len(hotels))
		if len(hotels) > 0 {
			for _, hotel := range hotels {
				//processAgodaImages(hotel, db)
				//processAgodaDescriptions(hotel, db)
				//processAgodaFacilities(hotel, db)
				//processAgodaDestinations(hotel, db)
				processAgodaRooms(hotel, db)
				//processAgodaGeneral(hotel, db)
			}
		}

		time.Sleep(time.Millisecond * 50)
	}
}

func ProcessHB(db *gorm.DB) {
	//read agoda images from db
	var hotelCount int
	db.Table("hb_hotels").Count(&hotelCount)

	var hbCategories []*hb.HB_Category
	db.Find(&hbCategories)
	var imageTypes []*hb.HB_ImageType
	db.Find(&imageTypes)
	var facilities []*hb.HB_Facility
	db.Find(&facilities)
	var facilityGroups []*hb.HB_FacilityGroup
	db.Find(&facilityGroups)
	var countries []*hb.HB_Country
	db.Find(&countries)
	var rooms []*hb.HB_Room
	db.Find(&rooms)

	categoryMap := map[string]*hb.Category{}
	for _, v := range hbCategories {
		var category hb.Category
		json.Unmarshal([]byte(v.Content), &category)
		categoryMap[category.Code] = &category
		//fmt.Printf("category = %+v\n", category)
	}
	imageTypeMap := map[string]*hb.ImageType{}
	for _, v := range imageTypes {
		var imageType hb.ImageType
		json.Unmarshal([]byte(v.Content), &imageType)
		imageTypeMap[imageType.Code] = &imageType
		//fmt.Printf("imagetype = %+v\n", imageType)
	}
	facilityTypeMap := map[int]*hb.FacilityType{}
	for _, v := range facilities {
		var facility hb.FacilityType
		json.Unmarshal([]byte(v.Content), &facility)
		facilityTypeMap[facility.Code] = &facility
		//fmt.Printf("facility = %+v\n", facility)
	}
	facilityGroupMap := map[int]*hb.FacilityGroup{}
	for _, v := range facilityGroups {
		var item hb.FacilityGroup
		json.Unmarshal([]byte(v.Content), &item)
		facilityGroupMap[item.Code] = &item
		//fmt.Printf("facility group = %+v\n", item)
	}
	countryMap := map[string]*hb.Country{}
	for _, v := range countries {
		var item hb.Country
		json.Unmarshal([]byte(v.Content), &item)
		countryMap[item.Code] = &item
		//fmt.Printf("Country = %+v\n", item)
	}
	roomTypeMap := map[string]*hb.RoomType{}
	for _, v := range rooms {
		var item hb.RoomType
		json.Unmarshal([]byte(v.Content), &item)
		roomTypeMap[item.Code] = &item
		//fmt.Printf("roomtype = %+v\n", item)
	}

	for i := 0; i < hotelCount; i += 100 {
		hotels := []*hb.HB_Hotel{}
		db.Offset(i).Limit(100).Find(&hotels)
		fmt.Printf("Processing Hotels #%d - #%d - %d\n", i+1, i+100, len(hotels))
		if len(hotels) > 0 {
			for _, hotel := range hotels {
				processHBHotel(hotel, db, categoryMap, imageTypeMap, facilityTypeMap, facilityGroupMap, countryMap, roomTypeMap)
				//time.Sleep(10 * time.Millisecond)
			}
		}
	}

	/*
		{
			hotels := []*hb.HB_Hotel{}
			db.Where("id=?", "LEJ-85444").Find(&hotels)
			fmt.Printf("Processing Hotels #%d - #%d - %d\n", 1+1, 1+1000, len(hotels))
			if len(hotels) > 0 {
				for _, hotel := range hotels {
					processHBHotel(hotel, db, categoryMap, imageTypeMap, facilityTypeMap, facilityGroupMap, countryMap, roomTypeMap)
					//time.Sleep(10 * time.Millisecond)
				}
			}

		}
	*/
}

func ProcessGTA(db *gorm.DB) {
	//read agoda images from db
	var hotelCount int
	db.Table("gta_hotels").Count(&hotelCount)

	for i := 0; i < hotelCount; i += 1000 {
		hotels := []*gta.Gta_Hotel{}
		db.Offset(i).Limit(1000).Find(&hotels)
		fmt.Printf("Processing Hotels #%d - #%d\n", i+1, i+1000)
		if len(hotels) > 0 {
			for _, hotel := range hotels {
				processGtaHotel(hotel, db)
				//time.Sleep(10 * time.Millisecond)
			}
		}
	}
}

func ProcessHotelDo(db *gorm.DB) {
	//read agoda images from db
	var hotelCount int
	db.Table("hotel_do_hotels").Count(&hotelCount)

	for i := 0; i < hotelCount; i += 1000 {
		hotels := []*hoteldo.HotelDO_HotelInformation{}
		db.Offset(i).Limit(1000).Find(&hotels)
		fmt.Printf("Processing Hotels #%d - #%d\n", i+1, i+1000)
		if len(hotels) > 0 {
			fmt.Printf("Hotel Count = %d\n", len(hotels))
			for _, hotel := range hotels {
				processHotelDoHotel(hotel, db)
				//time.Sleep(10 * time.Millisecond)
			}
		}
	}
}

func ProcessRestel(db *gorm.DB) {
	//read agoda images from db
	var hotelCount int
	db.Table("restel_hotel_infos").Count(&hotelCount)

	for i := 0; i < hotelCount; i += 1000 {
		hotels := []*restel.Restel_HotelInfo{}
		db.Offset(i).Limit(1000).Find(&hotels)
		fmt.Printf("Processing Hotels #%d - #%d\n", i+1, i+1000)
		if len(hotels) > 0 {
			fmt.Printf("Hotel Count = %d\n", len(hotels))
			for _, hotel := range hotels {
				processRestelHotel(hotel, db)
				//time.Sleep(10 * time.Millisecond)
			}
		}
	}
}

func ProcessTA(db *gorm.DB) {
	//read agoda images from db
	var hotelCount int
	db.Table("ta_hotels").Count(&hotelCount)

	for i := 0; i < hotelCount; i += 1000 {
		hotels := []*ta.TA_Hotel{}
		db.Offset(i).Limit(1000).Find(&hotels)
		fmt.Printf("Processing Hotels #%d - #%d\n", i+1, i+1000)
		if len(hotels) > 0 {
			fmt.Printf("Hotel Count = %d\n", len(hotels))
			for _, hotel := range hotels {
				processTAHotel(hotel, db)
				//time.Sleep(10 * time.Millisecond)
			}
		}
	}
}

func ProcessWebBed(db *gorm.DB) {
	//read agoda images from db
	var hotelCount int
	db.Table("web_bed_hotels").Count(&hotelCount)

	for i := 0; i < hotelCount; i += 1000 {
		hotels := []*webbed.WebBed_Hotel{}
		db.Offset(i).Limit(1000).Find(&hotels)
		fmt.Printf("Processing Hotels #%d - #%d\n", i+1, i+1000)
		if len(hotels) > 0 {
			fmt.Printf("Hotel Count = %d\n", len(hotels))
			for _, hotel := range hotels {
				processWebBedHotel(hotel, db)
				//time.Sleep(10 * time.Millisecond)
			}
		}
	}
}
