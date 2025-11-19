package bokun

import (
	"fmt"
	roomresutils "roomres/utils"
	"time"
)

func GetDateTimeString() string {
	return time.Now().UTC().Format(roomresutils.LayoutYYYYMMDDHHMMSS)
}

func GenerateSignature(accessKey, secretKey, dateStr, method, path string) string {
	str := fmt.Sprintf("%s%s%s%s", dateStr, accessKey, method, path)

	return roomresutils.GetHmacSHA1(str, secretKey)
}

func getRequestByCountry(searchRequest *ActivityQuery) []*ActivityQuery {
	result := []*ActivityQuery{}

	countries := []string{}
	difficulties := []string{}
	activityCategories := []string{}
	for _, filter := range searchRequest.FacetFilters {
		if filter.Name == "country" {
			countries = append(countries, filter.Values...)
		} else if filter.Name == "difficulty" {
			difficulties = append(difficulties, filter.Values...)
		} else if filter.Name == "activityCategories" {
			activityCategories = append(activityCategories, filter.Values...)
		}
	}

	if len(countries) == 0 {
		return []*ActivityQuery{searchRequest}
	}

	for _, country := range countries {
		result = append(result, &ActivityQuery{
			Page:              searchRequest.Page,
			PageSize:          searchRequest.PageSize,
			Participants:      searchRequest.Participants,
			ParticipantsByAge: searchRequest.ParticipantsByAge,
			EndDate:           searchRequest.EndDate,
			StartDate:         searchRequest.StartDate,
			SortField:         "BEST_SELLING_GLOBAL",
			FacetFilters: []*FacetFilter{
				{
					Name:   "country",
					Values: []string{country},
				},
				{
					Name:   "difficulty",
					Values: difficulties,
				},
				{
					Name:   "activityCategories",
					Values: activityCategories,
				},
			},
		})
	}

	return result
}
