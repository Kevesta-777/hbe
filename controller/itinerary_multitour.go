package controller

import (
	"roomres/model"
)

func (m *ItineraryController) CreateMultiTourItinerary(itineraryRequest *model.MultiTourItineraryRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary, err := m.ItineraryAction.CreateMultiTourItinerary(itineraryRequest)

	return &JsonResponse{
		Body:  itinerary,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) AddMultiTourBookingToItinerary(itineraryRequest *model.MultiTourItineraryRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary, err := m.ItineraryAction.AddMultiTourBookingToItinerary(itineraryRequest)

	if err == nil {
		return &JsonResponse{
			Body: itinerary,
		}
	} else {
		return &JsonResponse{
			Body:  nil,
			Error: &JsonResponseError{Message: err.Error()},
		}
	}
}

func (m *ItineraryController) CreateItineraryMultiTourHold(multitourHoldRequest *model.MultiTourHoldRequest) *JsonResponse {

	if multitourHoldRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itineraryConfirmation := m.ItineraryAction.CreateMultiTourHold(multitourHoldRequest)

	return &JsonResponse{
		Body: itineraryConfirmation,
	}
}
