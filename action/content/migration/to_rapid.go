package migration

import (
	"fmt"
	"roomres/repository"
	"strconv"
	"strings"
)

func(m *MigrationAction) ConvertAutocompleteToRapidIds() {

	eanToRapidMappingsIndex := m.ReadEanToRapidMappings()

	fmt.Println("eanToRapidMappingsIndex ", len(eanToRapidMappingsIndex))

	counter := 0

	var convertRapidIds = func(autocomplete *repository.Autocomplete) {

		eanHotelIds := autocomplete.GetHotelIntIds()
		rapidHotelIds := []string{}

		for _, eanHotelId := range eanHotelIds {

			if eanHotelId >= int64(repository.EanHotelIdStart) {
				rapidHotelIds = append(rapidHotelIds, strconv.Itoa(int(eanHotelId)))
			} else if rapidIds, ok := eanToRapidMappingsIndex[int(eanHotelId)]; ok {
				for _, rId := range rapidIds {
					rapidHotelIds = append(rapidHotelIds, strconv.Itoa(rId))
					break
				}
			}
		}

		rapidHotelIdsStr := strings.Join(rapidHotelIds, ",")
		rapidHotelIdsCount := len(rapidHotelIds)

		if counter % 1000 == 0 {
			fmt.Println("convertRapidIds ", counter, " ", autocomplete.Id, " ", rapidHotelIdsStr)
		}

		counter++

		err := m.AutocompleteRepository.UpdateTempRapidIds(autocomplete.Id, rapidHotelIdsStr, rapidHotelIdsCount)

		if err != nil {
			fmt.Println(err)
		}
	}

	m.AutocompleteRepository.ListAllCallback(convertRapidIds)
}


func (m *MigrationAction) ReadEanToRapidMappings() map[int][]int {

	eanToRapidMappings := m.HotelRapidMappingRepository.ListAll()

	eanToRapidMappingsIndex := map[int][]int{}

	for _, mapping := range eanToRapidMappings {

		if _, ok := eanToRapidMappingsIndex[mapping.HotelId]; !ok {
			eanToRapidMappingsIndex[mapping.HotelId] = []int{}
		}

		eanToRapidMappingsIndex[mapping.HotelId] = append(eanToRapidMappingsIndex[mapping.HotelId], mapping.RapidHotelId)
	}

	return eanToRapidMappingsIndex
}