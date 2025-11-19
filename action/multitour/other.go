package multitour

import (
	"fmt"
	"roomres/bokun"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *MultiTourAction) GetDestinations() *model.MultiTourDestinationResponse {
	destinations := m.MultitourDestinationRepository.Search()
	regions := m.MultitourDestinationRepository.SearchAllRegions()
	cities := m.MultitourCityRepository.Search()

	result := &model.MultiTourDestinationResponse{
		Destinations: []*model.MultiTourDestination{},
		Regions:      []*model.MultiTourRegion{},
		Cities:       []*model.MultiTourCity{},
	}
	for _, item := range destinations {
		result.Destinations = append(result.Destinations, &model.MultiTourDestination{
			ID:             item.Id,
			Title:          item.Title,
			Code:           item.Code,
			AvailableCount: item.AvailableCount,
			RegionId:       item.RegionId,
		})
	}
	for _, item := range regions {
		result.Regions = append(result.Regions, &model.MultiTourRegion{
			ID:        item.Id,
			Name:      item.Name,
			SortIndex: item.SortIndex,
		})
	}

	for _, item := range cities {
		result.Cities = append(result.Cities, &model.MultiTourCity{
			ID:            item.Id,
			DestinationID: item.DestinationId,
			Title:         item.Title,
			Code:          item.Code,
		})
	}

	return result
}

func (m *MultiTourAction) RefreshDestinations() {
	fmt.Println("refreshDestinations - starting")
	requests := []*bokun.ActivityQuery{}
	requests = append(requests, &bokun.ActivityQuery{
		Page:         1,
		PageSize:     10,
		StartDate:    time.Now().AddDate(0, 1, 0).Format(utils.LayoutYYYYMMDD),
		EndDate:      time.Now().AddDate(1, 1, 0).Format(utils.LayoutYYYYMMDD),
		FacetFilters: []*bokun.FacetFilter{},
	})
	resp := m.BokunApiClient.SearchRequest(requests)

	availableCountries := resp.Result.TermFacets.Country.Entries
	destinations := m.MultitourDestinationRepository.SearchAll()

	for _, country := range availableCountries {
		found := false
		for _, dest := range destinations {
			if dest.Code == country.Term {
				found = true
				break
			}
		}

		if !found {
			fmt.Println("Found new country", country.Title, country.Term)
			destinations = append(destinations, &repository.MultitourDestination{
				Title:          country.Title,
				Code:           country.Term,
				AvailableCount: 0,
			})
		}
	}

	for _, dest := range destinations {
		//check if dest has activities
		requests := []*bokun.ActivityQuery{}
		requests = append(requests, &bokun.ActivityQuery{
			Page:      1,
			PageSize:  100,
			StartDate: time.Now().AddDate(0, 1, 0).Format(utils.LayoutYYYYMMDD),
			EndDate:   time.Now().AddDate(1, 1, 0).Format(utils.LayoutYYYYMMDD),
			FacetFilters: []*bokun.FacetFilter{
				{
					Excluded: false,
					Name:     "country",
					Values:   []string{dest.Code},
				},
			},
		})
		resp := m.BokunApiClient.SearchRequest(requests)

		//update with counts
		if resp.Result.TotalHits == 0 {
			resp.Result.TotalHits = -1
		}

		fmt.Println("checking", dest.Code, dest.AvailableCount, resp.Result.TotalHits)
		if dest.AvailableCount != resp.Result.TotalHits {
			//update count
			fmt.Println("update destination", dest.Code, dest.AvailableCount, resp.Result.TotalHits)

			dest.AvailableCount = resp.Result.TotalHits
			m.MultitourDestinationRepository.Save(dest)
		}
		time.Sleep(time.Duration(time.Second * 5))
	}
	fmt.Println("refreshDestinations - completed")
}

func (m *MultiTourAction) RefreshCities() {
	fmt.Println("RefreshCities - starting")

	destinations := m.MultitourDestinationRepository.SearchAll()
	cities := m.MultitourCityRepository.SearchAll()
	for _, destination := range destinations {
		requests := []*bokun.ActivityQuery{}
		requests = append(requests, &bokun.ActivityQuery{
			Page:      1,
			PageSize:  10,
			StartDate: time.Now().AddDate(0, 1, 0).Format(utils.LayoutYYYYMMDD),
			EndDate:   time.Now().AddDate(1, 1, 0).Format(utils.LayoutYYYYMMDD),
			FacetFilters: []*bokun.FacetFilter{
				{
					Name:   "country",
					Values: []string{destination.Code},
				},
			},
		})
		resp := m.BokunApiClient.SearchRequest(requests)
		availableCities := resp.Result.TermFacets.City.Entries

		for _, city := range availableCities {
			var found *repository.MultitourCity = nil
			for _, item := range cities {
				if item.Code == city.Term {
					found = item
					break
				}
			}

			if found == nil {
				fmt.Println("Found new city", city.Title, city.Term, city.Count)
				m.MultitourCityRepository.Save(&repository.MultitourCity{
					Title:          city.Title,
					Code:           city.Term,
					DestinationId:  destination.Id,
					AvailableCount: city.Count,
				})
			} else if found.AvailableCount != city.Count {
				fmt.Println("Update city", city.Title, city.Term, city.Count)
				found.AvailableCount = city.Count
				m.MultitourCityRepository.Save(found)
			}
		}
	}

	fmt.Println("refreshCity - completed")
}
