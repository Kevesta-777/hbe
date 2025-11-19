package dida

import (
	"encoding/json"
	"fmt"
	"roomres/repository"

	roomresutils "roomres/utils"
)

func (m *DidaClient) SendCheckRateRequest(searchRequest *PriceConfirmRequest, internalBookingRef string) *PriceSearchResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.PriceConfirmEndPoint, m.CreateHttpHeaders())

	requestData, err := json.Marshal(searchRequest)
	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "Dida SendCheckRateRequest - serialization", fmt.Sprintf("%v", searchRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "Dida SendCheckRateRequest - serialization", err.Error())
	}
	fmt.Printf("httpRequest = %s\n\n", requestData)

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendCheckRateRequest - request data", fmt.Sprintf("%s", requestData))
	}

	if internalBookingRef != "" {
		m.ProviderlogRepository.CreateLogRecord(
			DidaProviderId, repository.ProviderLogType_PriceCheckRequest, internalBookingRef, string(requestData))
	}

	httpResponse, errResponseA := httpClient.Send(requestData)

	if internalBookingRef != "" {
		m.ProviderlogRepository.CreateLogRecord(
			DidaProviderId, repository.ProviderLogType_PriceCheckResponse, internalBookingRef, string(httpResponse))
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendCheckRateRequest - response data", fmt.Sprintf("%s", httpResponse))
	}

	if errResponseA != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCheckRateRequest - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCheckRateRequest - request", errResponseA.Error())
	}

	var originResponse PriceConfirmResponse

	fmt.Printf("httpResponse = %s\n\n", httpResponse)

	errResponse := json.Unmarshal(
		httpResponse,
		&originResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - deserialization", fmt.Sprintf("%v", searchRequest))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - deserialization", fmt.Sprintf("%s", httpResponse))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - deserialization", errResponse.Error())
	}

	if originResponse.PriceConfirmResponseSuccess == nil || originResponse.PriceConfirmResponseSuccess.PriceDetails == nil || originResponse.PriceConfirmResponseSuccess.PriceDetails.HotelList == nil {
		return nil
	}

	serviceResponse := PriceSearchResponse{
		PriceSearchResponseSuccess: &PriceSearchResponseSuccess{
			PriceDetails: originResponse.PriceConfirmResponseSuccess.PriceDetails,
			// PriceDetails: &PriceDetail{
			// 	HotelList: originResponse.PriceConfirmResponseSuccess.PriceDetails.HotelList,
			// },
		},
	}

	return &serviceResponse
}
