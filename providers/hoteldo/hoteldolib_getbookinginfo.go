package hoteldo

import (
	"encoding/xml"
	"fmt"
	"roomres/hbemodels/models"
	roomresutils "roomres/utils"
)

func (m *HotelDoClient) GetBookingInfo(request *models.BookingInfoRequest) *models.BookingInfoResponse {
	sendRequest := &BookingInfoRequest{
		BookingId: request.BookingId,
	}

	bookingInfoResponse := &models.BookingInfoResponse{}
	response, err := m.GetBookingInfoRequest(sendRequest)
	if err != nil {
		fmt.Printf("Error = %s", err.Error())
		return bookingInfoResponse
	}

	mapping_bookinginfo_to_hbe(
		response,
		request,
		bookingInfoResponse,
	)

	return bookingInfoResponse
}

func (m *HotelDoClient) GetBookingInfoRequest(bookingRequest *BookingInfoRequest) (*ItineraryResponse, error) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.GetItineraryEndpoint, m.CreateHttpBookingHeaders())

	urlParameters := fmt.Sprintf("?a=%s&l=ing&bn=%s&c=US",
		m.Settings.AffiliateID, bookingRequest.BookingId)

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetBookingInfoRequest - request data", fmt.Sprintf("%s%s", m.Settings.GetItineraryEndpoint, urlParameters))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	var bookingInfoResponse ItineraryResponse

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingInfoRequest - request data", fmt.Sprintf("%s %s", m.Settings.GetItineraryEndpoint, urlParameters))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingInfoRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingInfoRequest - response error", fmt.Sprintf("%s", httpResponse.Err))
		return &bookingInfoResponse, httpResponse.Err
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetBookingInfoRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	errResponse := xml.Unmarshal(
		httpResponse.ResponseBody,
		&bookingInfoResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingInfoRequest - request data", fmt.Sprintf("%s %s", m.Settings.GetItineraryEndpoint, urlParameters))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingInfoRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingInfoRequest - deserialization error", fmt.Sprintf("%s", errResponse.Error()))
		return &bookingInfoResponse, errResponse
	}

	return &bookingInfoResponse, nil
}
