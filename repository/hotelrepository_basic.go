package repository

import (
	"database/sql"
	"log"
	"strings"
)

type HotelBasicInfoSearch struct {
	HotelId                     int            `gorm:"column:EANHotelID"`
	StarRating                  float32        `gorm:"column:StarRating"`
	CountryCode                 string         `gorm:"column:Country"`
	HotelFacilitiesJson         sql.NullString `gorm:"column:hotel_facilities"`
	HotelGeneralJson            sql.NullString `gorm:"column:hotel_general"`
	HotelCollectionBasicInfo    sql.NullString `gorm:"column:hotelcollection_basic_info"`
	HotelCollectionFacilityInfo sql.NullString `gorm:"column:hotelcollection_facility_info"`
	HotelCollectionSearchInfo   sql.NullString `gorm:"column:hotelcollection_search_info"`
	HotelCollectionWebsiteInfo  sql.NullString `gorm:"column:hotelcollection_website_info"`
}

func (m *HotelRepository) ListBasicWithCallback(callback func(hotelBasic *HotelBasicInfoSearch), hbeSearchHotels string) {

	ormDb := m.GetConnection()
	originalQuery := `
		select 
			apl."EANHotelID", 
			apl."StarRating", 
			apl."Country", 
			h_facility.content_item_data as hotel_facilities,
			h_general.content_item_data as hotel_general,
			hc.basic_info as hotelcollection_basic_info,
			hc.facility_info as hotelcollection_facility_info,
			hc.search_info as hotelcollection_search_info,
			h_website.content_item_data as hotelcollection_website_info
		from activepropertylist apl
			left outer join hotelcollection hc on apl."EANHotelID" = hc.hotel_id
			left outer join hotel h_facility on
				apl.master_provider_id = 18 and 
				apl.master_provider_hotel_id = h_facility.hotel_ref and
				h_facility.provider_id = 18 and
				h_facility.content_item_enum = 5
			left outer join hotel h_general on
				apl.master_provider_id = 18 and 
				apl.master_provider_hotel_id = h_general.hotel_ref and
				h_general.provider_id = 18 and
				h_general.content_item_enum = 1
			left outer join hotel h_website on
				apl.master_provider_id = 18 and 
				apl.master_provider_hotel_id = h_website.hotel_ref and
				h_website.provider_id = 18 and
				h_website.content_item_enum = 7
	`

	if hbeSearchHotels != "" && len(strings.Split(hbeSearchHotels, ",")) > 0 {
		originalQuery += ` where apl."EANHotelID" in (` + hbeSearchHotels + `)`
	}

	rows, err := ormDb.Raw(originalQuery).Rows()

	// rows, err := ormDb.Raw(`
	// 	select
	// 		apl."EANHotelID",
	// 		apl."StarRating",
	// 		h_facility.content_item_data as hotel_facilities,
	// 		h_general.content_item_data as hotel_general,
	// 		hc.basic_info as hotelcollection_basic_info,
	// 		hc.facility_info as hotelcollection_facility_info,
	// 		hc.search_info as hotelcollection_search_info,
	// 		h_website.content_item_data as hotelcollection_website_info
	// 	from activepropertylist apl
	// 		left outer join hotelcollection hc on apl."EANHotelID" = hc.hotel_id
	// 		left outer join hotel h_facility on
	// 			apl.master_provider_id = 18 and
	// 			apl.master_provider_hotel_id = h_facility.hotel_ref and
	// 			h_facility.provider_id = 18 and
	// 			h_facility.content_item_enum = 5
	// 		left outer join hotel h_general on
	// 			apl.master_provider_id = 18 and
	// 			apl.master_provider_hotel_id = h_general.hotel_ref and
	// 			h_general.provider_id = 18 and
	// 			h_general.content_item_enum = 1
	// 		left outer join hotel h_website on
	// 			apl.master_provider_id = 18 and
	// 			apl.master_provider_hotel_id = h_website.hotel_ref and
	// 			h_website.provider_id = 18 and
	// 			h_website.content_item_enum = 7
	// `).Rows()

	if err != nil {
		log.Println("ListBasicWithCallback - ", err)
	}

	defer rows.Close()

	for rows.Next() {

		var hotelBasic HotelBasicInfoSearch

		err = ormDb.ScanRows(rows, &hotelBasic)

		if err != nil {
			log.Println("ListBasicWithCallback - ", err)
		}

		callback(&hotelBasic)
	}

}
