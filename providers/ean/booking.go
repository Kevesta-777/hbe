package ean

import (
	"encoding/json"
	"fmt"
	"roomres/utils"
)

func (m *EanClient) SendBookingRequest(bookingRequest *BookingRequest) (*HotelRoomReservationServiceResponse, string) {

	logScope := m.Log.StartLogScope(utils.LogScopeRef{})

	httpClient := utils.NewIntegrationHttp(m.Settings.BookingEndPoint, nil)

	requestedUrlParams := bookingRequest.GenerateRequestedUrl()

	if logScope.AllowLogging(utils.EventTypeInfo1) {

		logScope.LogEvent(utils.EventTypeInfo1, m.GetProviderName()+" BookingRequest - request data", fmt.Sprintf("%s", requestedUrlParams))
	}

	httpResponse := httpClient.SendRequest(&utils.IntegrationHttpRequest{Method: "POST", UrlParameters: requestedUrlParams, RequestBodySpecified: false})

	if logScope.AllowLogging(utils.EventTypeInfo1) {

		logScope.LogEvent(utils.EventTypeInfo1, m.GetProviderName()+" BookingRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	if httpResponse.Err != nil {
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" BookingRequest - request", fmt.Sprintf("%s", requestedUrlParams))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" BookingRequest - request", httpResponse.Err.Error())
	}

	var serviceResponse HotelRoomReservationServiceResponse

	preProcessedBody := []byte(
		utils.ConvertValuesToArray([]string{"confirmationNumbers"},
			utils.ConvertObjectsToArray(
				[]string{"HotelRoomResponse", "HotelSummary", "RateInfo", "Surcharge", "ValueAdd", "BedType", "Room"},
				string(httpResponse.ResponseBody)),
		))

	errResponse := json.Unmarshal(
		preProcessedBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" BookingRequest - deserialization", fmt.Sprintf("%v", bookingRequest))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" BookingRequest - deserialization", fmt.Sprintf("%s", requestedUrlParams))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" BookingRequest - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" BookingRequest - deserialization", errResponse.Error())
	}

	serviceResponse.RequestString = fmt.Sprintf("%s", requestedUrlParams)
	serviceResponse.ResponseString = fmt.Sprintf("%s", httpResponse.ResponseBody)

	return &serviceResponse, string(httpResponse.ResponseBody)
}
