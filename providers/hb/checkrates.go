package hb

import (
	"encoding/json"
	"fmt"
	"roomres/repository"

	roomresutils "roomres/utils"
)

func (m *HBClient) SendCheckRateRequest(searchRequest *CheckRateRequest, internalBookingRef string) *AvailabilityResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.CheckRatesEndPoint, m.CreateHttpHeaders())

	requestData, err := json.Marshal(searchRequest)
	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "HB SendCheckRateRequest - serialization", fmt.Sprintf("%v", searchRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "HB SendCheckRateRequest - serialization", err.Error())
	}
	fmt.Printf("httpRequest = %s\n\n", requestData)

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendCheckRateRequest - request data", fmt.Sprintf("%s", requestData))
	}

	if internalBookingRef != "" {
		m.ProviderlogRepository.CreateLogRecord(
			HBProviderId, repository.ProviderLogType_PriceCheckRequest, internalBookingRef, string(requestData))
	}

	httpResponse, errResponseA := httpClient.Send(requestData)

	if internalBookingRef != "" {
		m.ProviderlogRepository.CreateLogRecord(
			HBProviderId, repository.ProviderLogType_PriceCheckResponse, internalBookingRef, string(httpResponse))
	}


	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendCheckRateRequest - response data", fmt.Sprintf("%s", httpResponse))
	}

	if errResponseA != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCheckRateRequest - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCheckRateRequest - request", errResponseA.Error())
	}

	var originResponse CheckRateResponse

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
	hotels := []*Hotel{}
	if originResponse.Hotel != nil {
		hotels = append(hotels, originResponse.Hotel)
	}
	serviceResponse := AvailabilityResponse{
		Hotels: &ResponseHotels{
			Hotels: hotels,
		},
	}

	return &serviceResponse
}
