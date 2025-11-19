package controller

import (
	"roomres/model"
)

func (m *ItineraryController) CloneItineraryPreRequest(itineraryRequest *model.ItineraryClonePreRequest) *JsonResponse {

	itinerary, _ := m.ItineraryCloneAction.CloneItineraryPreRequest(itineraryRequest)

	return &JsonResponse{
		Body: itinerary,
	}
}

func (m *ItineraryController) ItineraryCloneStep1Open(request *model.RequestItineraryCloneStep1Open) *JsonResponse {

	ret, err := m.ItineraryCloneAction.ItineraryCloneStep1Open(request)

	return &JsonResponse{
		Body:  ret,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) ItineraryCloneStep1Confirm(request *model.RequestItineraryCloneStep1Confirm) *JsonResponse {

	ret, err := m.ItineraryCloneAction.ItineraryCloneStep1Confirm(request)

	return &JsonResponse{
		Body:  ret,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) ItineraryCloneStep2Open(request *model.RequestItineraryCloneStep2Open) *JsonResponse {

	ret, err := m.ItineraryCloneAction.ItineraryCloneStep2Open(request)

	return &JsonResponse{
		Body:  ret,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) ItineraryCloneStep2Confirm(request *model.RequestItineraryCloneStep2Confirm) *JsonResponse {

	ret, err := m.ItineraryCloneAction.ItineraryCloneStep2Confirm(request)

	return &JsonResponse{
		Body:  ret,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) CloneItineraryComplete(itineraryRequest *model.ItineraryCloneRequest) *JsonResponse {

	itinerary, _ := m.ItineraryCloneAction.CloneItinerary(itineraryRequest)
	m.RestrictItineraryData(itinerary)
	m.SetTransferDetail(itinerary)

	return &JsonResponse{
		Body: itinerary,
	}
}
func (m *ItineraryController) GetItineraryCloneUnavailbleInformation(id int) *JsonResponse {

	result := m.ItineraryCloneAction.GetItineraryCloneUnavailbleInformation(id)

	return &JsonResponse{
		Body: result,
	}
}
