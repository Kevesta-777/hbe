package booking

import (
	"encoding/json"
	"fmt"
	roomresutils "roomres/utils"
)

func (m *BookingClient) FindBooking(detailRequest *BookingDetailRequest) []*Booking {
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BookingDetailEndPoint, m.CreateBookingHttpHeaders())

	requestData, _ := json.Marshal(detailRequest)

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" FindBooking - request data", fmt.Sprintf("%s", string(requestData)))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          requestData,
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" FindBooking - request", fmt.Sprintf("%s", string(requestData)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" FindBooking - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" FindBooking - error", httpResponse.Err.Error())

		return nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" FindBooking - response data", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
	}

	//fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	detailResponse := &BookingDetailResponse{}

	errResponse := json.Unmarshal(httpResponse.ResponseBody, detailResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" FindBooking - request", fmt.Sprintf("%s", string(requestData)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" FindBooking - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" FindBooking - json.Unmarshal", errResponse.Error())

		return nil
	}

	//check if current bookingId exists in result
	if detailResponse == nil || detailResponse.Bookings == nil || len(detailResponse.Bookings) == 0 {
		return nil
	}

	return detailResponse.Bookings
}
