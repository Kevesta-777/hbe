package controller

import "roomres/model"

func (m *ItineraryController) ItineraryCreateAndConfirm(itineraryRequest *model.ItineraryCreateAndConfirmRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	if itineraryRequest.PaymentMethodId > 0 {
		paymentMethod := m.PaymentAction.GetPaymentMethod(itineraryRequest.PaymentMethodId)

		if paymentMethod.AgencyId != m.Context.Agency.Id {
			return &JsonResponse{
				Error: &JsonResponseError{Message: "Operation is not allowed"},
			}
		}
	}

	itinerary, err := m.ItineraryAction.ItineraryCreateAndConfirm(itineraryRequest)

	return &JsonResponse{
		Body:  itinerary,
		Error: GenerateJsonError(err),
	}
}
