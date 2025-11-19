package controller

import (
	"roomres/model"
)

func (m *ItineraryController) GetPageList(searchRequest *model.ItineraryReportSearch) *JsonResponse {

	itineraryReport := m.ItineraryAction.GetReportPage(searchRequest)

	return &JsonResponse{
		Body: itineraryReport,
	}
}

func (m *ItineraryController) GetItineraryReportDetail(request *model.ItineraryReportDetailRequest) *JsonResponse {

	itineraryReport := m.ItineraryAction.GetItineraryReport(request.Id)

	return &JsonResponse{
		Body: itineraryReport,
	}
}

func (m *ItineraryController) EnableTemplateAccessType(request *model.ItineraryReportDetailRequest) *JsonResponse {

	err := m.ItineraryAction.EnableTemplateAccessType(request.Id)
	if err != nil {
		return &JsonResponse{
			Body: false,
		}
	}
	return &JsonResponse{
		Body: true,
	}
}

func (m *ItineraryController) DisableTemplateAccessType(request *model.ItineraryReportDetailRequest) *JsonResponse {

	err := m.ItineraryAction.DisableTemplateAccessType(request.Id)

	if err != nil {
		return &JsonResponse{
			Body: false,
		}
	}
	return &JsonResponse{
		Body: true,
	}
}

func (m *ItineraryController) SetTemplateAccess(request *model.SetTemplateRequest) *JsonResponse {

	err := m.ItineraryAction.SetTemplateAccess(request)

	if err != nil {
		return &JsonResponse{
			Body: false,
		}
	}
	return &JsonResponse{
		Body: true,
	}
}

func (m *ItineraryController) StartItineraryRange(request *model.ItineraryRangeRequest) *JsonResponse {

	result, err := m.ItineraryRangeAction.StartItineraryRange(request)

	if err != nil {
		return &JsonResponse{
			Error: &JsonResponseError{
				Message: err.Error(),
			},
		}
	}

	return &JsonResponse{
		Body: result,
	}
}

func (m *ItineraryController) StopItineraryRange(request *model.ItineraryRangeRequest) *JsonResponse {

	result, err := m.ItineraryRangeAction.StopItineraryRange(request)
	if err != nil {
		return &JsonResponse{
			Error: &JsonResponseError{
				Message: err.Error(),
			},
		}
	}

	return &JsonResponse{
		Body: result,
	}
}
