package attraction

import (
	"roomres/model"
	"roomres/model/attraction"
	"roomres/utils"
	"sync"
)

func (m *AttractionAction) SearchAttractionsFiltered(searchRequest *model.AttractionSearchRequest) *model.AttractionSearchResponse {

	return m.ApplySearchMarkups(
		m.RemoveMissingContentActivities(
			m.AddMissingContent(
				m.ApplyPagination(
					searchRequest,
					m.CombinedSearchResults(m.SearchAttractionsAllPages(searchRequest)),
				),
			),
		),
	)
}

func (m *AttractionAction) RemoveMissingContentActivities(response *model.AttractionSearchResponse) *model.AttractionSearchResponse {

	if response.Result == nil {
		return response
	}

	var validActivites []*model.ActivitySimple

	for _, activity := range response.Result.Activities {

		if activity.Content != nil && activity.Content.Images != nil && len(activity.Content.Images) > 0 {

			validActivites = append(validActivites, activity)
		}
	}

	response.Result.Activities = validActivites

	return response
}

func (m *AttractionAction) AddMissingContent(response *model.AttractionSearchResponse) *model.AttractionSearchResponse {

	if response.Result == nil {
		return response
	}

	missingContentActivities := map[string]*model.ActivitySimple{}

	for _, activity := range response.Result.Activities {

		if activity.Content.Name == "" || activity.Content.Images == nil || len(activity.Content.Images) == 0 {

			missingContentActivities[activity.Code] = activity
		}
	}

	if len(missingContentActivities) == 0 {
		return response
	}

	activityContentRequest := &attraction.ActivityContentRequest{
		Codes:        []*attraction.ActivityCode{},
		LanguageCode: "en",
	}

	for _, activity := range missingContentActivities {

		activityContentRequest.Codes = append(activityContentRequest.Codes, &attraction.ActivityCode{
			ActivityCode:  activity.Code,
			ModalityCodes: []string{activity.TopModalityCode},
		})
	}

	/*
		err, activityContentResponse := m.AttractionClient.GetActivityContent(activityContentRequest)

		if err != nil {
			return response
		}
	*/

	activityContentResponse := m.RetreiveContent(activityContentRequest)

	for _, content := range activityContentResponse.ActivitiesContent {

		if activity, ok := missingContentActivities[content.ActivityCode]; ok {

			activity.Content = m.AttractionClient.MappingActivityContent(content)
		}
	}

	return response
}

func (m *AttractionAction) RetreiveContent(activityContentRequest *attraction.ActivityContentRequest) *attraction.ActivityContentResponse {

	var wg sync.WaitGroup
	var mu sync.Mutex

	response := &attraction.ActivityContentResponse{ActivitiesContent: []*attraction.ActivityContent{}}

	retreiveContent := func(activityContentRequest *attraction.ActivityContentRequest, index int) {

		defer func() {
			if err := recover(); err != nil {

				wg.Done()

				return
			}
		}()

		singleRequest := &attraction.ActivityContentRequest{
			Codes:        []*attraction.ActivityCode{activityContentRequest.Codes[index]},
			LanguageCode: activityContentRequest.LanguageCode,
		}

		err, activityContentResponse := m.AttractionClient.GetActivityContent(singleRequest)

		if err == nil && activityContentResponse != nil && len(activityContentResponse.ActivitiesContent) > 0 {

			mu.Lock()
			response.ActivitiesContent = append(response.ActivitiesContent, activityContentResponse.ActivitiesContent[0])
			mu.Unlock()
		}

		wg.Done()

		return
	}

	for i := range activityContentRequest.Codes {

		wg.Add(1)

		go retreiveContent(activityContentRequest, i)
	}

	wg.Wait()

	return response
}

func (m *AttractionAction) SearchAttractionsAllPages(searchRequest *model.AttractionSearchRequest) []*model.AttractionSearchResponse {

	pageSize := 100
	pageIndex := 1
	totalActivites := 0
	results := []*model.AttractionSearchResponse{}

	var searchRequestCopy *model.AttractionSearchRequest
	utils.Clone(searchRequest, &searchRequestCopy)

	for true {

		searchRequestCopy.PageIndex = pageIndex
		searchRequestCopy.PageSize = pageSize

		var result = m.AttractionClient.SearchRequest(searchRequestCopy)

		if result == nil || result.Result == nil {
			break
		}

		results = append(results, result)

		if len(result.Result.Activities) == 0 || result.Result.Pagination == nil {
			break
		}

		totalActivites += len(result.Result.Activities)

		if result.Result.Pagination.TotalItems <= totalActivites {
			break
		}

		pageIndex++
	}

	return results
}

func (m *AttractionAction) CombinedSearchResults(results []*model.AttractionSearchResponse) *model.AttractionSearchResponse {

	if len(results) == 0 || results[0] == nil || results[0].Result == nil {
		return nil
	}

	combinedResult := results[0]

	for i, result := range results {

		if i == 0 || result.Result == nil {
			continue
		}

		combinedResult.Result.Activities = append(combinedResult.Result.Activities, result.Result.Activities...)
	}

	return combinedResult
}

func (m *AttractionAction) FilterAdultsAndChildren(searchRequest *model.AttractionSearchRequest, result *model.AttractionSearchResponse) *model.AttractionSearchResponse {

	filteredActivities := []*model.ActivitySimple{}

	for _, activity := range result.Result.Activities {

		allowed := true

		for _, requestedPax := range searchRequest.Paxes {

			allowedRequestedPax := false

			for _, allowedPax := range activity.PaxAmounts {

				if requestedPax.Age >= allowedPax.AgeFrom && requestedPax.Age <= allowedPax.AgeTo {
					allowedRequestedPax = true
					break
				}
			}

			if !allowedRequestedPax {
				allowed = false
				break
			}
		}

		if allowed {
			filteredActivities = append(filteredActivities, activity)
		}
	}

	result.Result.Activities = filteredActivities

	return result
}

func (m *AttractionAction) ApplyPagination(searchRequest *model.AttractionSearchRequest, result *model.AttractionSearchResponse) *model.AttractionSearchResponse {

	if result == nil || result.Result == nil {
		return &model.AttractionSearchResponse{
			Result: &model.AttractionSearchResult{
				Pagination: &model.ActivityPagination{
					ItemsPerPage: 0,
					Page:         searchRequest.PageIndex,
					TotalItems:   0,
				},
				Activities: []*model.ActivitySimple{},
			},
		}
	}

	foundActivitesCount := len(result.Result.Activities)
	requestedPageIndex := searchRequest.PageIndex - 1
	requestedPageSize := searchRequest.PageSize

	result.Result.Pagination.TotalItems = foundActivitesCount
	result.Result.Pagination.Page = searchRequest.PageIndex
	result.Result.Pagination.ItemsPerPage = searchRequest.PageSize

	if foundActivitesCount == 0 {
		return result
	}

	fromIndex := requestedPageIndex * requestedPageSize
	toIndex := fromIndex + requestedPageSize

	if toIndex > foundActivitesCount {
		toIndex = foundActivitesCount
	}

	result.Result.Activities = result.Result.Activities[fromIndex:toIndex]

	//fmt.Printf("pagination %d, %d,  %v, %v \n", fromIndex, toIndex,  *result.Result.Pagination, *searchRequest)

	return result
}
