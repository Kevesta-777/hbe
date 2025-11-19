package action

import (
	"fmt"
	"roomres/model/rapid"
	"roomres/repository"
	"strconv"
)

func(m *SearchFilterAction) ListPois(autocompleteId int64) []*repository.AutocompleteShort {

	items := []*repository.AutocompleteShort{}

	autocompleteRegionIds := m.AutocompleteRepository.ListSimilarRegionIds(autocompleteId)

	for _, regionId := range autocompleteRegionIds {

		var regionDb = m.RapidRegionRepository.Get(regionId)

		if regionDb != nil {

			region, err := rapid.NewRegionFromJson(regionDb.Details)

			if err != nil {
				fmt.Println("ListPois ", err)
			}

			if err == nil && region.Valid() && region.AssociationsAll != nil && len(region.AssociationsAll) > 0  {

				pois := region.GetAssociations(rapid.RegionType_point_of_interest)

				for _, poi := range pois {

					poiRegionId, _ := strconv.ParseInt(poi, 10, 64)

					poiAutocompletes := m.AutocompleteRepository.ListShortByRegion(poiRegionId)

					if len(poiAutocompletes) > 0 {
						items = append(items, poiAutocompletes[0])
					}
				}

				if len(items) > 0 {

					break
				}
			}

		}
	}

	return items
}
