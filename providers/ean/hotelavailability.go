package ean

import (
	"encoding/json"
	"fmt"
	"roomres/utils"
)

func (m *EanClient) SendHotelRoomAvailabilityRequest(searchRequest *HotelRoomAvailabilityRequest) *HotelRoomAvailabilityResponse {

	logScope := m.Log.StartLogScope(utils.LogScopeRef{})

	httpClient := utils.NewIntegrationHttp(m.SearchEndPoint, nil)

	requestedUrlParams := searchRequest.GenerateRequestedUrl()

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, m.GetProviderName()+" HotelRoomAvailabilityRequest - request data", fmt.Sprintf("%s", requestedUrlParams))
	}

	httpResponse := httpClient.SendRequest(&utils.IntegrationHttpRequest{Method: "GET", UrlParameters: requestedUrlParams, RequestBodySpecified: false})

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, m.GetProviderName()+" HotelRoomAvailabilityRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	if httpResponse.Err != nil {
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" HotelRoomAvailabilityRequest - request", fmt.Sprintf("%s", requestedUrlParams))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" HotelRoomAvailabilityRequest - request", httpResponse.Err.Error())
	}

	var serviceResponse HotelRoomAvailabilityServiceResponse

	//time1 := time.Now()

	preProcessedBody := []byte(utils.ConvertObjectsToArray(
		[]string{"HotelRoomResponse", "HotelSummary", "RateInfo", "Surcharge", "ValueAdd", "BedType", "Room"},
		string(httpResponse.ResponseBody)))

	//time2 := time.Now()
	//logScope.LogEvent(roomresutils.EventTypeError, "SendSearchRequest - deserialization", fmt.Sprintf("%s - %s", time1.Format("006-01-02T15:04:05.999999-07:00"), time2.Format("006-01-02T15:04:05.999999-07:00")))

	errResponse := json.Unmarshal(
		preProcessedBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" HotelRoomAvailabilityRequest - deserialization", fmt.Sprintf("%v", searchRequest))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" HotelRoomAvailabilityRequest - deserialization", fmt.Sprintf("%s", requestedUrlParams))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" HotelRoomAvailabilityRequest - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" HotelRoomAvailabilityRequest - deserialization", errResponse.Error())
	}

	if serviceResponse.HotelRoomAvailabilityResponse != nil {
		serviceResponse.HotelRoomAvailabilityResponse.RequestString = fmt.Sprintf("%s", requestedUrlParams)
		serviceResponse.HotelRoomAvailabilityResponse.ResponseString = fmt.Sprintf("%s", httpResponse.ResponseBody)
		return serviceResponse.HotelRoomAvailabilityResponse
	} else {
		return &HotelRoomAvailabilityResponse{}
	}
}
