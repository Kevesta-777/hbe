package attraction

import (
	"roomres/model"
)

func (m *AttractionAction) SearchAttractionsMultiCodeFiltered(searchRequest *model.AttractionMultiCodeSearchRequest) *model.AttractionSearchResponse {
	searchResponse := m.AttractionClient.SearchRequestWithMultiCodes(searchRequest)
	return m.ApplySearchMarkups(
		searchResponse,
	)
}
