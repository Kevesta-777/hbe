package local

import (
	"bytes"
	"encoding/json"
	"fmt"
	"roomres/model/rapid"
	"roomres/repository"
	"strconv"
	"strings"
)

func (m *LocalContentAction) MapHotelsToAutocomplete() {

	type AutocompleteHotelListUnprepared struct {
		Autocomplete *repository.Autocomplete

		HotelIds []int
		Changed  bool
	}

	customHotelRapidMappingsMap := func() map[int][]int {

		var customHotelRapidMappings = m.HotelRapidMappingRepository.ListCustom()

		customHotelRapidMappingsMap := map[int][]int{}

		for _, mapping := range customHotelRapidMappings {

			if _, ok := customHotelRapidMappingsMap[mapping.RapidHotelId]; !ok {
				customHotelRapidMappingsMap[mapping.RapidHotelId] = []int{}
			}

			customHotelRapidMappingsMap[mapping.RapidHotelId] = append(customHotelRapidMappingsMap[mapping.RapidHotelId], mapping.HotelId)
		}

		return customHotelRapidMappingsMap
	}()

	fmt.Println("customHotelRapidMappingsMap loaded", len(customHotelRapidMappingsMap))

	var rapidRegions = m.RapidRegionRepository.ListAllDetailsOnly() // rapid hotel ids

	fmt.Println("rapidRegions loaded", len(rapidRegions))

	/*
		autocompleteHotelListsMap := func() map[int64][]*AutocompleteHotelListUnprepared {

			var autocompleteHotelLists = m.AutocompleteRepository.ListHotelLists()
			autocompleteHotelListsMap := map[int64][]*AutocompleteHotelListUnprepared{}

			for _, item := range autocompleteHotelLists {

				if _, ok := autocompleteHotelListsMap[item.RegionId]; !ok {
					autocompleteHotelListsMap[item.RegionId] = []*AutocompleteHotelListUnprepared{}
				}

				itemU := &AutocompleteHotelListUnprepared{
					AutocompleteHotelList: item,
				}

				for _, s := range strings.Split(item.HotelIdsList, ",") {

					id, err := strconv.Atoi(s)

					if err != nil {
						fmt.Println("Corrupted hotelID", s, err)
						continue
					}

					itemU.HotelIds = append(itemU.HotelIds, id)
				}

				item.HotelIdsList = ""

				autocompleteHotelListsMap[item.RegionId] = append(autocompleteHotelListsMap[item.RegionId], itemU)
			}

			return autocompleteHotelListsMap
		}()


		fmt.Println("autocomplete autocompleteHotelListsMap loaded", len(autocompleteHotelListsMap))

	*/
	for i, rapidRegion := range rapidRegions {

		items := m.AutocompleteRepository.ListByRegionId(rapidRegion.Id)

		if len(items) > 0 {

			autocompleteItems := []*AutocompleteHotelListUnprepared{}

			for _, item := range items {

				itemU := &AutocompleteHotelListUnprepared{
					Autocomplete: item,
				}

				for _, s := range strings.Split(item.HotelIdsList, ",") {

					id, err := strconv.Atoi(s)

					if err != nil {
						//fmt.Println("Corrupted hotelID", item.Id, s, err)
						continue
					}

					itemU.HotelIds = append(itemU.HotelIds, id)
				}

				item.HotelIdsList = ""

				autocompleteItems = append(autocompleteItems, itemU)
			}

			regionDetails := m.RapidRegionRepository.GetDetailsOnly(rapidRegion.Id)

			var region *rapid.Region

			err := json.Unmarshal([]byte(regionDetails.Details), &region)

			if err != nil {
				fmt.Println("Error unmarshall region", rapidRegion.Id, err)
			}

			for _, rapidId := range region.PropertyIdsExpanded {

				id, _ := strconv.Atoi(rapidId)

				if hotelIds, ok := customHotelRapidMappingsMap[id]; ok {

					if len(hotelIds) == 0 {
						continue
					}

					for _, autocompleteItem := range autocompleteItems {

						autocompleteItem.HotelIds = append(autocompleteItem.HotelIds, hotelIds[0])
						autocompleteItem.Changed = true

						//fmt.Println("Found", autocompleteItem.Autocomplete.Id, hotelIds[0])
					}
				}
			}

			for _, autocompleteItem := range autocompleteItems {

				if !autocompleteItem.Changed {
					continue
				}

				// check uniqueness
				uniqueIndex := map[int]int{}
				uniqueList := []int{}
				for _, id := range autocompleteItem.HotelIds {

					if _, ok := uniqueIndex[id]; ok {
						continue
					}

					uniqueList = append(uniqueList, id)
				}

				autocompleteItem.HotelIds = uniqueList


				autocompleteItemToCreate := &repository.AutocompleteHotelList{
					Id:       autocompleteItem.Autocomplete.Id,
					RegionId: autocompleteItem.Autocomplete.RegionId,
					HotelIdsList: func() string {

						var ids bytes.Buffer

						for _, id := range autocompleteItem.HotelIds {

							if ids.Len() > 0 {
								ids.WriteString(",")
							}

							ids.WriteString(strconv.Itoa(id))
						}

						return ids.String()
					}(),
					EanHotelCount: len(autocompleteItem.HotelIds),
				}

				m.AutocompleteRepository.CreateAutocompleteHotelList(autocompleteItemToCreate)

			}

		}

		if i%100 == 0 {
			fmt.Println("Processed ", i)
		}
	}

}
