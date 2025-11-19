package attraction

import "roomres/model/attraction"

func (m *AttractionAction) ListNameSearchIndexes(request *attraction.AttractionSearchIndexRequest) *attraction.AttractionSearchIndexResponse {

	response := &attraction.AttractionSearchIndexResponse{}

	indexes := m.AttractionIndexRepository.Search(request.DestinationCode, request.Query)

	for _, index := range indexes {

		response.Items = append(response.Items, &attraction.AttractionSearchIndex{
			Code: index.AttractionCode,
			Name: index.AttractionName,
		})
	}

	return response
}
