package local

import (
	"fmt"
	"roomres/repository"
	"strconv"
	"sync"
)

func (m *LocalContentAction) RefreshAutocompleteRegions() {

	var wg sync.WaitGroup
	var maxWg = 10
	var countWg = 0

	regionIds := m.AutocompleteRepository.ListDistinctRegionIds()

	for i, id := range regionIds {

		wg.Add(1)
		countWg++


		go func(i int, id int64) {

			var region, regionJson = m.DownloadRegionByIdWithRetries(fmt.Sprintf("%d", id), PropertyMappingsOnlyOptions)

			if region == nil {
				wg.Done()
				return
			}

			regionId, err := strconv.ParseInt(region.Id, 10, 64)

			if err != nil {
				//log.Fatal(err)

				fmt.Printf("region %d not found \n", id)
				wg.Done()
				return
			}

			//fmt.Println("return :", regionId, id)

			m.RapidRegionRepository.SaveDetailsOnly(&repository.RapidRegionDetailOnly{
				Id:      regionId,
				Details: regionJson,
			})

			if i%1000 == 0 {
				fmt.Println("Processed:", i)
			}

			wg.Done()
		}(i, id)

		if countWg == maxWg {
			wg.Wait()
			countWg = 0
		}
	}

	wg.Wait()
}
