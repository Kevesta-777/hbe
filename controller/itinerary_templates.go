package controller

import (
	"roomres/model"
)

func (m *ItineraryController) SearchTemplates(itinerarySearchRequest *model.ItinerarySearchRequest) *JsonResponse {

	if itinerarySearchRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerarySearchResponse := m.ItineraryAction.SearchTemplates(itinerarySearchRequest)

	return &JsonResponse{
		Body: itinerarySearchResponse,
	}
}

func (m *ItineraryController) SearchTemplatesDraft(itinerarySearchRequest *model.ItinerarySearchRequest) *JsonResponse {

	if itinerarySearchRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerarySearchResponse := m.ItineraryAction.SearchTemplatesDraft(itinerarySearchRequest)

	return &JsonResponse{
		Body: itinerarySearchResponse,
	}
}

func (m *ItineraryController) SearchGlobalTemplates(itinerarySearchRequest *model.ItinerarySearchRequest) *JsonResponse {

	if itinerarySearchRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerarySearchResponse := m.ItineraryAction.SearchGlobalTemplates(itinerarySearchRequest, m.Context.Agency.ProfileId)

	return &JsonResponse{
		Body: itinerarySearchResponse,
	}
}

func (m *ItineraryController) GetAgencyLogos() *JsonResponse {

	logos := m.ItineraryAction.GetAgencyLogos()

	return &JsonResponse{
		Body: logos,
	}
}

func (m *ItineraryController) CreateTemplateItinerary(request *model.ItineraryTemplateRequest) *JsonResponse {

	itinerary, _ := m.ItineraryTemplateAction.CreateTemplateItinerary(request)

	return &JsonResponse{
		Body: itinerary,
	}
}

func (m *ItineraryController) FinalizeTemplateItinerary(request *model.ItineraryTemplateRequest) *JsonResponse {

	itinerary, _ := m.ItineraryTemplateAction.FinalizeTemplateItinerary(request)

	return &JsonResponse{
		Body: itinerary,
	}
}

func (m *ItineraryController) CheckTemplateName(request *model.RequestTemplateNameCheck) *JsonResponse {

	ret := m.ItineraryTemplateAction.CheckTemplateName(request)

	return &JsonResponse{
		Body: ret,
	}
}
