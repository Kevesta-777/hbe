package controller

import (
	"roomres/model"
)

func (m *ItineraryController) CustomerQuoteStep1Open(request *model.RequestItineraryCustomerUrlStep1Open) *JsonResponse {
	//check security
	securityInfo := m.SecurityAction.GetItinerarySecurityInfo(request.ItineraryId)
	if securityInfo == nil || !securityInfo.Allow(request.AgencyId, request.UserId, m.Context.Profile.Id) {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Invalid Access"},
		}
	}

	ret, err := m.ItineraryCustomerUrlAction.CustomerQuoteStep1Open(request)

	return &JsonResponse{
		Body:  ret,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) GetCustomerQuoteWithItinerary(request *model.RequestItineraryQuote) *JsonResponse {
	//check security
	securityInfo := m.SecurityAction.GetItinerarySecurityInfo(request.ItineraryId)
	if securityInfo == nil || !securityInfo.Allow(request.AgencyId, request.UserId, m.Context.Profile.Id) {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Invalid Access"},
		}
	}

	ret, err := m.ItineraryCustomerUrlAction.GetCustomerQuoteWithItinerary(request)

	return &JsonResponse{
		Body:  ret,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) CreateItineraryDefaultQuota(request *model.RequestItineraryDefaultQuota) *JsonResponse {
	//check security
	securityInfo := m.SecurityAction.GetItinerarySecurityInfo(request.ItineraryId)
	if securityInfo == nil || !securityInfo.Allow(request.AgencyId, request.UserId, m.Context.Profile.Id) {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Invalid Access"},
		}
	}

	ret, err := m.ItineraryCustomerUrlAction.CreateItineraryDefaultQuota(request)

	return &JsonResponse{
		Body:  ret,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) CustomerQuoteStep1Confirm(request *model.RequestItineraryCustomerUrlStep1Confirm) *JsonResponse {
	//check security
	securityInfo := m.SecurityAction.GetItinerarySecurityInfo(request.ItineraryId)
	if securityInfo == nil || !securityInfo.Allow(request.AgencyId, request.UserId, m.Context.Profile.Id) {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Invalid Access"},
		}
	}

	if request.ShowTemplateCustomize {
		if !m.Context.Agency.SettingsCheckCustomizedQuotes() {
			return &JsonResponse{
				Error: &JsonResponseError{Message: "Invalid Access"},
			}
		}
	}

	ret, err := m.ItineraryCustomerUrlAction.CustomerQuoteStep1Confirm(request)

	return &JsonResponse{
		Body:  ret,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) UpdateCustomerQuote(request *model.RequestItineraryCustomerUrlStep1Confirm) *JsonResponse {
	//check security
	securityInfo := m.SecurityAction.GetItinerarySecurityInfo(request.ItineraryId)
	if securityInfo == nil || !securityInfo.Allow(request.AgencyId, request.UserId, m.Context.Profile.Id) {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Invalid Access"},
		}
	}

	ret, err := m.ItineraryCustomerUrlAction.UpdateCustomerQuote(request)

	return &JsonResponse{
		Body:  ret,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) GetFbInterQuotePage(guid string) *JsonResponse {

	ret, err := m.ItineraryCustomerUrlAction.GetFbInterQuotePage(guid)

	return &JsonResponse{
		Body:  ret.GetPageHtml(),
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) GetCustomerQuote(guid string) *JsonResponse {

	ret, err := m.ItineraryCustomerUrlAction.GetCustomerQuote(guid)

	return &JsonResponse{
		Body:  ret,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) LikeCustomerQuote(request *model.RequestCustomerQuoteLike) *JsonResponse {

	ret := m.ItineraryCustomerUrlAction.LikeCustomerQuote(request)

	return &JsonResponse{
		Body: ret,
	}
}

func (m *ItineraryController) CustomizeCloneQuote1(request *model.RequestCustomizeQuote1) *JsonResponse {

	err, ret := m.ItineraryCustomerUrlAction.CustomizeCloneQuote1(request)

	return &JsonResponse{
		Body:  ret,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) CustomizeCloneQuote2(request *model.RequestCustomizeQuote2) *JsonResponse {

	err, ret := m.ItineraryCustomerUrlAction.CustomizeCloneQuote2(request)

	return &JsonResponse{
		Body:  ret,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) CustomizeCloneQuoteErrorReport(request *model.RequestCustomizeQuoteErrorReport) *JsonResponse {

	err, ret := m.ItineraryCustomerUrlAction.CustomizeCloneQuoteErrorReport(request)

	return &JsonResponse{
		Body:  ret,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) ItineraryVoucherFromQuote(id int) *JsonResponse {

	coupon := m.ItineraryCustomerUrlAction.ItineraryVoucherFromQuote(id)

	return &JsonResponse{
		Body: coupon,
	}
}
