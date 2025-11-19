package autocomplete

import (
	"fmt"
	"roomres/model"
	"sort"
	"strings"
)

var AutocompleteRegionSortingIndex = map[string]int{
	"HIGH LEVEL REGION": 1,
	"AREAS":             2,
	"PROVINCE (STATE)":  3,
	"CITIES":            4,
	"LANDMARKS":         5,
	"AIRPORTS":          6,
	"STATIONS":          7,
	"HOTELS":            8,
}

const AutocompleteRegionSortingIndexDefault int = 100

func (m *AutocompleteAction) GetDestinatonsByHotelId(hotelId int) *model.AutocompleteDestinationResponse {

	response := &model.AutocompleteDestinationResponse{}

	autocompleteItems := m.AutocompleteRepository.ListByHotelIdIndexed(hotelId)

	sort.Slice(autocompleteItems, func(i, j int) bool {

		indexI, okI := AutocompleteRegionSortingIndex[strings.ToUpper(autocompleteItems[i].Type)]
		indexJ, okJ := AutocompleteRegionSortingIndex[strings.ToUpper(autocompleteItems[j].Type)]

		if !okI {
			indexI = AutocompleteRegionSortingIndexDefault
		}

		if !okJ {
			indexJ = AutocompleteRegionSortingIndexDefault
		}

		return indexI < indexJ
	})

	for _, item := range autocompleteItems {

		response.Destinations = append(response.Destinations, &model.AutocompleteDestination{
			Id:   item.Id,
			Name: fmt.Sprintf("%s, %s, %s", item.Destination, item.Country, item.City),
			Type: strings.ToUpper(item.Type),
		})
	}

	return response
}
