package hbesearchlib

import (
	"fmt"
	"roomres/hbemodels/models"
	"roomres/utils"
	"strconv"
)

func (m *HbeSearchEngine) FilterByDestinationAndFacilities(
	hotelSearchRequest *models.HotelSearchRequest,
	hotelSearchItems *models.HotelSearchItems) *models.HotelSearchItems {

	if hotelSearchRequest.Filter == nil ||
		(len(hotelSearchRequest.Filter.Facilities) == 0 &&
			len(hotelSearchRequest.Filter.Pois) == 0 &&
			len(hotelSearchRequest.Filter.Neighbours) == 0 &&
			len(hotelSearchRequest.Filter.PropertyTypes) == 0 &&
			len(hotelSearchRequest.Filter.Accessibilities) == 0) {

		return hotelSearchItems
	}

	originalHotelIds := []string{}

	for _, item := range hotelSearchItems.Items {

		originalHotelIds = append(originalHotelIds, item.SystemHotelId)
	}

	items := []*utils.SetItem{}

	items = append(
		items,
		m.GetAutocompleteSets(hotelSearchRequest.Filter.Neighbours)...,
	)

	items = append(
		items,
		m.GetAutocompleteSets(hotelSearchRequest.Filter.Pois)...,
	)

	destinationSetItems := utils.CalculateSetUnion(utils.RemoveEmptySets(&utils.SetContainer{Items: items}))

	facilitySetItems := m.GetFacilityFilterSet(hotelSearchRequest, originalHotelIds)

	accessibilitySetItems := m.GetAccessibilityFilterSet(hotelSearchRequest, originalHotelIds)

	propertyTypeSetItems := m.GetPropertyTypeFilterSet(hotelSearchRequest, originalHotelIds)

	var result *utils.SetItem

	if len(destinationSetItems.Elements) == 0 {

		fmt.Println("filter dest=0", len(propertyTypeSetItems.Elements), len(facilitySetItems.Elements), len(accessibilitySetItems.Elements))

		result = utils.CalculateSetIntersection(
			&utils.SetContainer{
				Items: []*utils.SetItem{
					propertyTypeSetItems,
					facilitySetItems,
					accessibilitySetItems,
				},
			})

	} else {

		fmt.Println("filter dest=", len(destinationSetItems.Elements), len(propertyTypeSetItems.Elements), len(facilitySetItems.Elements), len(accessibilitySetItems.Elements))

		result = utils.CalculateSetIntersection(
			&utils.SetContainer{
				Items: []*utils.SetItem{
					destinationSetItems,
					propertyTypeSetItems,
					facilitySetItems,
					accessibilitySetItems,
				},
			})
	}

	filteredHotelIdMap := map[string]int{}
	for _, element := range result.Elements {
		filteredHotelIdMap[element] = 1
	}

	filteredHotelSearchItems := []*models.HotelSearchItem{}

	for _, item := range hotelSearchItems.Items {

		if _, ok := filteredHotelIdMap[item.SystemHotelId]; ok {
			filteredHotelSearchItems = append(filteredHotelSearchItems, item)
		}
	}

	return &models.HotelSearchItems{Items: filteredHotelSearchItems}
}

func (m *HbeSearchEngine) GetAutocompleteSets(autocompleteIds []string) []*utils.SetItem {

	items := []*utils.SetItem{}

	autocompleteRepository := m.RepositoryFactory.CreateAutocompleteRepository()

	for _, autocompleteIdStr := range autocompleteIds {

		autocompleteId, _ := strconv.ParseInt(autocompleteIdStr, 10, 64)

		var autocomplete = autocompleteRepository.Get(autocompleteId)

		if autocomplete != nil {
			items = append(
				items,
				&utils.SetItem{Elements: autocomplete.GetHotelIds()},
			)
		}
	}

	return items
}

func (m *HbeSearchEngine) GetFacilityFilterSet(hotelSearchRequest *models.HotelSearchRequest, originalHotelIds []string) *utils.SetItem {

	if len(hotelSearchRequest.Filter.Facilities) == 0 {
		return &utils.SetItem{Elements: originalHotelIds}
	}

	var result []string

	for _, hotelId := range originalHotelIds {

		hotelIdInt, _ := strconv.Atoi(hotelId)

		if hotel, ok := m.HotelLocalStore.Items[hotelIdInt]; ok {

			var found = 0
			for _, hotelFacilityId := range hotel.Facilities {

				for _, requestedFacilityId := range hotelSearchRequest.Filter.Facilities {

					if hotelFacilityId == requestedFacilityId {
						found++
						break
					}
				}
			}

			if found == len(hotelSearchRequest.Filter.Facilities) {
				result = append(result, hotelId)
			}
		}
	}

	return &utils.SetItem{Elements: result}
}

func (m *HbeSearchEngine) GetAccessibilityFilterSet(hotelSearchRequest *models.HotelSearchRequest, originalHotelIds []string) *utils.SetItem {

	if len(hotelSearchRequest.Filter.Accessibilities) == 0 {
		return &utils.SetItem{Elements: originalHotelIds}
	}

	var result []string

	for _, hotelId := range originalHotelIds {

		hotelIdInt, _ := strconv.Atoi(hotelId)

		if hotel, ok := m.HotelLocalStore.Items[hotelIdInt]; ok {

			var found = 0
			for _, hotelAccessibilityId := range hotel.Accessibilities {

				for _, requestedAccessibilityId := range hotelSearchRequest.Filter.Accessibilities {

					if hotelAccessibilityId == requestedAccessibilityId {
						found++
						break
					}
				}
			}

			if found == len(hotelSearchRequest.Filter.Accessibilities) {
				result = append(result, hotelId)
			}
		}
	}

	return &utils.SetItem{Elements: result}
}

func (m *HbeSearchEngine) GetPropertyTypeFilterSet(hotelSearchRequest *models.HotelSearchRequest, originalHotelIds []string) *utils.SetItem {

	if len(hotelSearchRequest.Filter.PropertyTypes) == 0 {
		return &utils.SetItem{Elements: originalHotelIds}
	}

	var result []string

	for _, hotelId := range originalHotelIds {

		hotelIdInt, _ := strconv.Atoi(hotelId)

		if hotel, ok := m.HotelLocalStore.Items[hotelIdInt]; ok {

			for _, propertyType := range hotelSearchRequest.Filter.PropertyTypes {

				if hotel.PropertyType == propertyType {
					result = append(result, hotelId)
					break
				}
			}
		}
	}

	return &utils.SetItem{Elements: result}
}
