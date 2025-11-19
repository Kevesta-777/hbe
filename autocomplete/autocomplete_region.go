package autocomplete

import (
	"fmt"
	"roomres/repository"
	"roomres/model/rapid"
	"strconv"
	"strings"
)

func (m *AutocompleteManager) CheckSingleLetterHotel(autocomplete *repository.AutocompleteRegion) bool {

	if autocomplete.Type != DestType_Hotels {
		return false
	}

	singleWords := strings.Split(autocomplete.Destination, " ")

	for _, word := range singleWords {

		if len(strings.TrimSpace(word)) == 1 {
			return true
		}
	}

	return false
}

func (m *AutocompleteManager) AddAutocompleteRegion(autocomplete *repository.AutocompleteRegion) {

	if autocomplete.FreeTextIndexEnglish == "" || autocomplete.EanHotelCount == 0 {
		return
	}

	indexedText := m.AddDestination(autocomplete.FreeTextIndexEnglish)

	if indexedText == nil {
		return
	}

	if m.CheckSingleLetterHotel(autocomplete) {
		m.SingleLetterHotelsTmp = append(m.SingleLetterHotelsTmp, &SingleLetterHotel{
			Autocomplete: autocomplete,
			Destination:  indexedText,
		})
	}

	var (
		region *rapid.Region
		err error
	)

	if autocomplete.RapidRegionId.Valid && autocomplete.RapidRegionDetails.Valid {

		region, err = rapid.NewRegionFromJson(autocomplete.RapidRegionDetails.String)

		if err != nil {
			fmt.Println("region, err = rapid.NewRegionFromJson(autocomplete.RapidRegionDetails.String) ", err)
		}

		if err == nil && region.Valid() && region.AssociationsAll != nil && len(region.AssociationsAll) > 0  {

			pois := region.GetAssociations(rapid.RegionType_point_of_interest)

			/*if region.Id == "3341" {
				fmt.Println(region.Id, pois)
			}

			 */

			if len(pois) > 0 {

				if indexedText.RelatedInfo == nil {
					indexedText.RelatedInfo = &RelatedAutocompleteInfo{}
				}

				for _, poiRegionId := range pois {

					id, err := strconv.ParseInt(poiRegionId, 10, 64)

					if err == nil {

						indexedText.RelatedInfo.PoiIds = append(indexedText.RelatedInfo.PoiIds, id)
					}
				}

				//fmt.Printf("prepared1 %v %d %v\n", autocomplete, indexedText.Id, indexedText.RelatedInfo.PoiIds)
			}
		}

	}

	if autocomplete.RegionId > 0 {

		if _, ok := m.DestinationsByRegionIdDictTmp[autocomplete.RegionId]; !ok {
			m.DestinationsByRegionIdDictTmp[autocomplete.RegionId] = []*IndexedText{}
		}

		m.DestinationsByRegionIdDictTmp[autocomplete.RegionId] = append(
			m.DestinationsByRegionIdDictTmp[autocomplete.RegionId], indexedText)
	}

	indexedText.Id = autocomplete.Id
	indexedText.NumOfHotels = autocomplete.EanHotelCount
	indexedText.Lat = autocomplete.Latitude
	indexedText.Lon = autocomplete.Longitude

	addKeyword := func(keyword string) int {

		var (
			id int
			ok bool
		)

		if id, ok = m.AllKeywordsDictTmp[keyword]; !ok {
			id = len(m.AllKeywordsDictTmp) + 1
			m.AllKeywordsDictTmp[keyword] = id
		}

		return id
	}

	indexedText.StateEnum = addKeyword(autocomplete.State)
	indexedText.CityEnum = addKeyword(autocomplete.City)
	indexedText.CountryEnum = addKeyword(autocomplete.Country)
	indexedText.DestinationEnum = addKeyword(autocomplete.Destination)
	indexedText.AirportCodeEnum = addKeyword(autocomplete.AirportCode)
	indexedText.AirportNameEnum = addKeyword(autocomplete.AirportName)
	indexedText.TypeEnum = addKeyword(autocomplete.Type)

	if autocomplete.Type == DestType_Hotels {

		hotelId, err := strconv.Atoi(autocomplete.HotelIdsList)

		if err == nil {
			indexedText.HotelId = hotelId
		}
	}
}

func (m *AutocompleteManager) PostLoading() {

	for _, destination := range m.Destinations {

		if destination.RelatedInfo != nil {

			for _, id := range destination.RelatedInfo.PoiIds {

				if items, ok := m.DestinationsByRegionIdDictTmp[id]; ok && len(items) > 0 {

					destination.RelatedInfo.POIs = append(destination.RelatedInfo.POIs, items[0])
				}
			}

			destination.RelatedInfo.PoiIds = nil

			//fmt.Printf("prepared2 %d %v\n", destination.Id, destination.RelatedInfo.POIs)
		}
	}
}

