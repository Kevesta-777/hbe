package controller

import "roomres/model"

func (m *BookingController) UpdateAttractionCustomerInfo(request *model.AttractionCustomerInfoUpdateRequest) *JsonResponse {

	response := m.BookingAction.UpdateAttractionCustomerInfo(request)

	return &JsonResponse{
		Body: response,
	}
}
