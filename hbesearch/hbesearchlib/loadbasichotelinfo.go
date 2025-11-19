package hbesearchlib

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"roomres/model/hotelcollection"
	"roomres/model/hotelprovidercontent"
	"roomres/repository"
	"strconv"
)

type HotelLocalStore struct {
	Items map[int]*models.HotelBasicInfo
}

func NewHotelLocalStore(HbeSearchHotels string) *HotelLocalStore {
	return &HotelLocalStore{Items: map[int]*models.HotelBasicInfo{}}
}

/*
func (m *HotelLocalStore) Load(hotelRepository repository.IHotelRepository) {

	fmt.Print("requesting hotels \n")

	hotels := hotelRepository.ListAllHotels()

	fmt.Printf("loaded hotels hotels %d \n", len(hotels))

	for _, hotel := range hotels {

		hotelBasicInfo := &models.HotelBasicInfo{
			HotelId:    hotel.HotelId,
			StarRating: hotel.StarRating,
		}

		m.Items[hotelBasicInfo.HotelId] = hotelBasicInfo
	}
}
*/

func (m *HotelLocalStore) Load(
	hotelRepository repository.IHotelRepository,
	hotelFacilityRepository repository.IHotelFacilityRepository,
	hotelCategoryRepository repository.IHotelCategoryRepository,
	hotelAccessibilityRepository repository.IHotelAccessibilityRepository,
	// searchRestrictionRule repository.ISearchRestrictionRuleRepository,
	hbeSearchHotels string,
) {

	fmt.Print("requesting hotels \n")

	hotelFacilityGroups := hotelFacilityRepository.MapAllGroupByCode()
	hotelCategoryGroups := hotelCategoryRepository.MapAllGroupByCode()
	hotelAccessibilityGroups := hotelAccessibilityRepository.MapAllGroupByCode()

	//fmt.Println("hotelAccessibilityGroups:", hotelAccessibilityGroups)
	var counter = 0

	var basicHotelCallback = func(hotelBasic *repository.HotelBasicInfoSearch) {

		hotelBasicInfo := &models.HotelBasicInfo{
			HotelId:     hotelBasic.HotelId,
			StarRating:  hotelBasic.StarRating,
			CountryCode: hotelBasic.CountryCode,
		}

		if hotelBasic.HotelFacilitiesJson.Valid && hotelBasic.HotelFacilitiesJson.String != "" {

			var facilities *hotelprovidercontent.Facilities

			err := json.Unmarshal([]byte(hotelBasic.HotelFacilitiesJson.String), &facilities)

			if err == nil {

				for _, facility := range facilities.Facilities {

					if groupCode, ok := hotelFacilityGroups[facility.Code]; ok {

						hotelBasicInfo.Facilities = append(hotelBasicInfo.Facilities, strconv.Itoa(groupCode))
					}

					if groupCode, ok := hotelAccessibilityGroups[facility.Code]; ok {

						hotelBasicInfo.Accessibilities = append(hotelBasicInfo.Accessibilities, strconv.Itoa(groupCode))
					}
				}

				for _, facility := range facilities.CombinedRoomFacilities {

					if groupCode, ok := hotelFacilityGroups["r-"+facility.Code]; ok {

						hotelBasicInfo.Facilities = append(hotelBasicInfo.Facilities, strconv.Itoa(groupCode))
					}

					if groupCode, ok := hotelAccessibilityGroups["r-"+facility.Code]; ok {

						hotelBasicInfo.Accessibilities = append(hotelBasicInfo.Accessibilities, strconv.Itoa(groupCode))
					}
				}
			}
		}

		var hotelCategoryCode = "0"

		if hotelBasic.HotelGeneralJson.Valid && hotelBasic.HotelGeneralJson.String != "" {

			var generalInfo *hotelprovidercontent.General

			err := json.Unmarshal([]byte(hotelBasic.HotelGeneralJson.String), &generalInfo)

			if err == nil && generalInfo.Category != "" {

				hotelCategoryCode = generalInfo.Category
			}
		}

		if groupCode, ok := hotelCategoryGroups[hotelCategoryCode]; ok {

			hotelBasicInfo.PropertyType = strconv.Itoa(groupCode)

		} else {
			hotelBasicInfo.PropertyType = strconv.Itoa(hotelCategoryGroups["0"])
		}

		if hotelBasic.HotelCollectionSearchInfo.Valid && hotelBasic.HotelCollectionSearchInfo.String != "" {

			searchInfo, err := hotelcollection.NewSearchInfoFromJson(hotelBasic.HotelCollectionSearchInfo.String)

			if err == nil && searchInfo != nil && searchInfo.Container != nil {

				hotelBasicInfo.SearchInfo = searchInfo
			}
		}

		if hotelBasic.HotelCollectionWebsiteInfo.Valid && hotelBasic.HotelCollectionWebsiteInfo.String != "" {

			var websiteInfo *hotelprovidercontent.WebsiteHotelContent

			err := json.Unmarshal([]byte(hotelBasic.HotelCollectionWebsiteInfo.String), &websiteInfo)

			if err == nil && websiteInfo.GuestRating != nil {

				hotelBasicInfo.GuestOverallRating = strconv.FormatFloat(websiteInfo.GuestRating.OverallRating, 'f', 1, 64)
			}
		}

		counter++

		if counter%1000 == 0 {
			fmt.Println("HotelLocalStore loaded ", counter)
		}

		m.Items[hotelBasicInfo.HotelId] = hotelBasicInfo
	}

	hotelRepository.ListBasicWithCallback(basicHotelCallback, hbeSearchHotels)
}
