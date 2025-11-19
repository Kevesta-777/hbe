package attraction

import (
	model "roomres/model"
	"roomres/model/attraction"
)

func (m *AttractionClient) SearchRequestWithMultiCodes(attractionSearchRequest *model.AttractionMultiCodeSearchRequest) *model.AttractionSearchResponse {
	searchRequest := &attraction.SearchRequest{
		Filters:  []*attraction.SearchFilter{},
		From:     attractionSearchRequest.From,
		To:       attractionSearchRequest.To,
		Language: "en",
		Pagination: &attraction.Pagination{
			ItemsPerPage: attractionSearchRequest.PageSize,
			Page:         attractionSearchRequest.PageIndex,
		},
		Paxes: attractionSearchRequest.Paxes,
		Order: "DEFAULT",
	}

	searchFilterItems := []*attraction.SearchFilterItem{}
	if len(attractionSearchRequest.ActivityCodes) > 0 {
		for _, code := range attractionSearchRequest.ActivityCodes {
			searchFilterItems = append(searchFilterItems, &attraction.SearchFilterItem{
				Type:  "service",
				Value: code,
			})
		}
	}

	searchRequest.Filters = append(searchRequest.Filters, &attraction.SearchFilter{
		SearchFilterItems: searchFilterItems,
	})

	err, response := m.SearchActivity(searchRequest)

	if err != nil {
		return &model.AttractionSearchResponse{
			Error: err,
		}
	}

	searchResult := &model.AttractionSearchResult{}
	m.MappingSearchResponse(response, searchResult)

	return &model.AttractionSearchResponse{
		Result: searchResult,
	}
}
