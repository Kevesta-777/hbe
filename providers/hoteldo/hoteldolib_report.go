package hoteldo

import (
	"encoding/xml"
	"fmt"
	"roomres/hbemodels/models"
	roomresutils "roomres/utils"
)

func (m *HotelDoClient) ListBookingReport(request *models.BookingReportRequest) *models.BookingReportResponse {
	sendRequest := &BookingListRequest{
		FromDate: request.BookingDateFrom.Format("20060102"),
		ToDate:   request.BookingDateTo.Format("20060102"),
	}

	response := m.SendBookReportRequest(sendRequest)

	bookingReportResponse := &models.BookingReportResponse{}

	mapping_bookingreport_to_hbe(
		response,
		request,
		bookingReportResponse,
	)

	return bookingReportResponse
}
func (m *HotelDoClient) FindBookingInfo(request *models.FindBookingInfoRequest) *models.BookingInfoResponse {
	return &models.BookingInfoResponse{HotelPhoneNumber: ""}
}

func (m *HotelDoClient) SendBookReportRequest(bookingRequest *BookingListRequest) *BookingListResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.GetBookingsByDateEndpoint, m.CreateHttpBookingHeaders())

	urlParameters := fmt.Sprintf("?asoc=%s&from=%s&to=%s&lang=ing&type=&sort=&bychangedate=N&lang=ing",
		m.Settings.AffiliateID, bookingRequest.FromDate, bookingRequest.ToDate)

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendBookReportRequest - request data", fmt.Sprintf("%s%s", m.Settings.GetBookingsByDateEndpoint, urlParameters))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	var bookReportResponse BookingListResponse

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookReportRequest - request data", fmt.Sprintf("%s %s", m.Settings.GetBookingsByDateEndpoint, urlParameters))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookReportRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookReportRequest - response error", fmt.Sprintf("%s", httpResponse.Err))
		return &bookReportResponse
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendBookReportRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	errResponse := xml.Unmarshal(
		httpResponse.ResponseBody,
		&bookReportResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookReportRequest - request data", fmt.Sprintf("%s %s", m.Settings.GetBookingsByDateEndpoint, urlParameters))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookReportRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookReportRequest - deserialization error", fmt.Sprintf("%s", errResponse.Error()))
	}

	return &bookReportResponse
}
