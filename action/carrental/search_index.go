package carrental

// import "roomres/model/carrental"

// func (m *CarRentalAction) ListNameSearchIndexes(request *carrental.CarRentalSearchIndexRequest) *carrental.CarRentalSearchIndexResponse {

// 	response := &carrental.CarRentalSearchIndexResponse{}

// 	indexes := m.CarRentalIndexRepository.Search(request.DestinationCode, request.Query)

// 	for _, index := range indexes {

// 		response.Items = append(response.Items, &carrental.CarRentalSearchIndex{
// 			Code: index.CarRentalCode,
// 			Name: index.CarRentalName,
// 		})
// 	}

// 	return response
// }
