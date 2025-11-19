package controller

import (
	"roomres/model"
)

func (m *ItineraryController) CreateAttractionUpsell(itineraryRequest *model.AttractionUpsellRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	err, event := m.ItineraryAction.CreateAttractionUpsell(itineraryRequest)

	return &JsonResponse{
		Error: GenerateJsonError(err),
		Body:  event,
	}
}

func (m *ItineraryController) CancelAttractionUpsell(request *model.CancelAttractionUpsellRequest) *JsonResponse {

	if request.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	err := m.ItineraryAction.CancelAttractionUpsell(request)

	return &JsonResponse{
		Error: GenerateJsonError(err),
	}
}
