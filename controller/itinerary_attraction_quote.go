package controller

import "roomres/model"

func (m *ItineraryController) GetAttractionQuote(request *model.RequestAttractionQuoteByGuid) *JsonResponse {

	ret, err := m.ItineraryAttractionQuoteAction.GetCustomerQuote(request)

	return &JsonResponse{
		Body:  ret,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) GetAttractionQuoteStep2(request *model.RequestAttractionQuoteStep2) *JsonResponse {

	ret, err := m.ItineraryAttractionQuoteAction.GetAttractionQuoteStep2(request)

	return &JsonResponse{
		Body:  ret,
		Error: GenerateJsonError(err),
	}
}
func (m *ItineraryController) GetAttractionQuoteStep3(request *model.RequestAttractionQuoteStep3) *JsonResponse {

	ret, err := m.ItineraryAttractionQuoteAction.GetAttractionQuoteStep3(request)

	return &JsonResponse{
		Body:  ret,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) ConfirmAttractionQuoteBooking(request *model.RequestAttractionQuoteBookingConfirm) *JsonResponse {

	ret, err := m.ItineraryAttractionQuoteAction.ConfirmAttractionQuoteBooking(request)

	return &JsonResponse{
		Body:  ret,
		Error: GenerateJsonError(err),
	}
}
