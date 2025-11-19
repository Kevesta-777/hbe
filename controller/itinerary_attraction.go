package controller

import (
	"roomres/model"
	"roomres/repository"
)

// func (m *ItineraryController) ConfirmSingleAttraction(bookingRequest *repository.ConfirmSingleBookingRequest) *JsonResponse {
// 	bookingRequest.UserId = m.Context.User.Id
// 	itineraryConfirmation := m.ItineraryAction.ConfirmSingleAttraction(bookingRequest)

// 	return &JsonResponse{
// 		Body: itineraryConfirmation,
// 	}
// }

func (m *ItineraryController) CreateAttractionItinerary(itineraryRequest *model.AttractionItineraryRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary, err := m.ItineraryAction.CreateAttractionItinerary(itineraryRequest)

	return &JsonResponse{
		Body:  itinerary,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) AddAttractionBookingToItinerary(itineraryRequest *model.AttractionItineraryRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary, err := m.ItineraryAction.AddAttractionBookingToItinerary(itineraryRequest)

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

func (m *ItineraryController) CreateItineraryAttractionHold(attractionHoldRequest *model.AttractionHoldRequest) *JsonResponse {

	if attractionHoldRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itineraryConfirmation := m.ItineraryAction.CreateAttractionHold(attractionHoldRequest)

	return &JsonResponse{
		Body: itineraryConfirmation,
	}
}

// func (m *ItineraryController) DeleteItineraryAttraction(itineraryRequest *repository.ItineraryBookingRequest) *JsonResponse {

// 	if itineraryRequest.AgencyId != m.Context.Agency.Id {
// 		return &JsonResponse{
// 			Error: &JsonResponseError{Message: "Operation is not allowed"},
// 		}
// 	}

// 	itinerary, err := m.ItineraryAction.DeleteItineraryAttraction(itineraryRequest)

// 	m.RestrictItineraryData(itinerary)
// 	m.SetAttractionDetail(itinerary)

// 	return &JsonResponse{
// 		Body:  itinerary,
// 		Error: GenerateJsonError(err),
// 	}
// }

func (m *ItineraryController) CancelAttraction(request *repository.ItineraryBookingRequest) *JsonResponse {

	if request.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary := m.ItineraryAction.CancelAttraction(request)

	m.RestrictItineraryData(itinerary)
	m.SetAttractionDetail(itinerary)

	return &JsonResponse{
		Body: itinerary,
	}
}

func (m *ItineraryController) DeleteAttraction(request *repository.ItineraryBookingRequest) *JsonResponse {

	if request.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary := m.ItineraryAction.DeleteAttraction(request)

	m.RestrictItineraryData(itinerary)
	m.SetAttractionDetail(itinerary)

	return &JsonResponse{
		Body: itinerary,
	}
}
