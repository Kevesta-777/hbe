package ean

import (
	"encoding/json"
	"fmt"
	"roomres/utils"
)

func (m *EanClient) GetListOfHotels(hotelListByGeoCodesRequest *HotelListByGeoCodesRequest) *SearchResponse {

	logScope := m.Log.StartLogScope(utils.LogScopeRef{})

	httpClient := utils.NewIntegrationHttp(m.SearchEndPoint, nil)

	requestedUrlParams := hotelListByGeoCodesRequest.GenerateRequestedUrl()

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, m.GetProviderName()+" GetListOfHotels - request data", fmt.Sprintf("%s", requestedUrlParams))
	}

	httpResponse := httpClient.SendRequest(&utils.IntegrationHttpRequest{Method: "GET", UrlParameters: requestedUrlParams, RequestBodySpecified: false})

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, m.GetProviderName()+" GetListOfHotels - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	if httpResponse.Err != nil {
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" GetListOfHotels - request", fmt.Sprintf("%s", requestedUrlParams))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" GetListOfHotels - request", httpResponse.Err.Error())
	}

	var serviceResponse ServiceResponse

	//time1 := time.Now()

	preProcessedBody := []byte(utils.ConvertObjectsToArray(
		[]string{"HotelSummary", "RateInfo"},
		string(httpResponse.ResponseBody)))

	//time2 := time.Now()
	//logScope.LogEvent(roomresutils.EventTypeError, "SendSearchRequest - deserialization", fmt.Sprintf("%s - %s", time1.Format("006-01-02T15:04:05.999999-07:00"), time2.Format("006-01-02T15:04:05.999999-07:00")))

	errResponse := json.Unmarshal(
		preProcessedBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendSearchRequest - deserialization", fmt.Sprintf("%v", hotelListByGeoCodesRequest))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendSearchRequest - deserialization", fmt.Sprintf("%s", requestedUrlParams))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendSearchRequest - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendSearchRequest - deserialization", errResponse.Error())
	}

	return serviceResponse.HotelListResponse
}
