package getaroom

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	roomresutils "roomres/utils"
)

func (m *GetaroomClient) GetBookingInfo(request *models.BookingInfoRequest) *models.BookingInfoResponse {

	hbeBookingInfo := &models.BookingInfoResponse{}

	var itineraryInfo = m.SendBookingInfoRequest(request)

	if itineraryInfo != nil {

		mapping_bookinginfo_to_hbe(itineraryInfo, hbeBookingInfo)
	}

	return hbeBookingInfo
}

func (m *GetaroomClient) FindBookingInfo(request *models.FindBookingInfoRequest) *models.BookingInfoResponse {
	return &models.BookingInfoResponse{HotelPhoneNumber: ""}
}

func (m *GetaroomClient) SendBookingInfoRequest(request *models.BookingInfoRequest) *ItineraryInfo {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	bookingInfoUrl := m.Settings.BookingCancellationEndPoint + "/" + request.BookingId + ".json?" +
		"api_key=" + m.Settings.ApiKey + "&auth_token=" + m.Settings.SecretKey

	logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendBookingInfoRequest - request", fmt.Sprintf("%s", bookingInfoUrl))

	httpClient := roomresutils.NewIntegrationHttp(bookingInfoUrl, m.CreateHttpSearchHeaders())
	httpResponse := httpClient.SendRequestWithCompression(
		&roomresutils.IntegrationHttpRequest{
			Method: "GET",
		})

	body := httpResponse.ResponseBody

	logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendBookingInfoRequest - response", fmt.Sprintf("%s", body))

	if httpResponse.Err != nil {

		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingInfoRequest error", httpResponse.Err.Error())
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingInfoRequest error", fmt.Sprintf("%s", body))

		return nil
	}

	var itineraryInfo *ItineraryInfo
	conv_error := json.Unmarshal(body, &itineraryInfo)
	if conv_error != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+"  SendBookingInfoRequest - request", conv_error.Error())

		return nil
	}

	return itineraryInfo
}
