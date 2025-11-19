package controller

import (
	"roomres/model"
	"roomres/repository"
)

func (m *ItineraryController) CreateCarRentalItinerary(itineraryRequest *model.CarRentalItineraryRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary, err := m.ItineraryAction.CreateCarRentalItinerary(itineraryRequest)

	return &JsonResponse{
		Body:  itinerary,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) AddCarRentalBookingToItinerary(itineraryRequest *model.CarRentalItineraryRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary, err := m.ItineraryAction.AddCarRentalBookingToItinerary(itineraryRequest)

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

func (m *ItineraryController) CreateItineraryCarRentalHold(carrentalHoldRequest *model.CarRentalHoldRequest) *JsonResponse {

	if carrentalHoldRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itineraryConfirmation := m.ItineraryAction.CreateCarRentalHold(carrentalHoldRequest)

	return &JsonResponse{
		Body: itineraryConfirmation,
	}
}

func (m *ItineraryController) CancelCarRental(request *repository.ItineraryBookingRequest) *JsonResponse {

	if request.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary := m.ItineraryAction.CancelCarRental(request)

	m.RestrictItineraryData(itinerary)
	m.SetCarRentalDetail(itinerary)

	return &JsonResponse{
		Body: itinerary,
	}
}

func (m *ItineraryController) DeleteCarRental(request *repository.ItineraryBookingRequest) *JsonResponse {

	if request.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary := m.ItineraryAction.DeleteCarRental(request)

	m.RestrictItineraryData(itinerary)
	m.SetCarRentalDetail(itinerary)

	return &JsonResponse{
		Body: itinerary,
	}
}
