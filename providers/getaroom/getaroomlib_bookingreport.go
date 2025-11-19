package getaroom

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	roomresutils "roomres/utils"
	"time"
)

func (m *GetaroomClient) CreateBasicAuthorizationHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type":  "application/json",
		"Authorization": roomresutils.GetBasicAuthorizationHeader(m.Settings.ApiKey, m.Settings.SecretKey),
	}
}

func (m *GetaroomClient) ListBookingReport(request *models.BookingReportRequest) *models.BookingReportResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	bookedStartAt := request.BookingDateFrom.Format(roomresutils.LayoutYYYY_MM_DD_T_HH_MM_SSZ)
	bookedEndAt := request.BookingDateTo.Format(roomresutils.LayoutYYYY_MM_DD_T_HH_MM_SSZ)

	requestUrl := "?booked_at_start="+bookedStartAt+"&booked_at_end="+bookedEndAt

	httpClient := roomresutils.NewIntegrationHttp(
		m.Settings.BookingReportEndPoint,
		m.CreateBasicAuthorizationHttpHeaders())

	logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" ListBookingReport - request", fmt.Sprintf("%s", requestUrl))

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "GET",
			UrlParameters:        requestUrl,
			RequestBodySpecified: false,
			Timeout: 120*time.Second,
		})

	logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" ListBookingReport - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" ListBookingReport - error", httpResponse.Err.Error())
	}

	var items []*BookingReportItem
	err := json.Unmarshal(httpResponse.ResponseBody, &items)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" ListBookingReport Parse- error", err.Error())
	}

	response := &models.BookingReportResponse{
		Bookings: []*models.BookingReport{},
	}

	for _, item := range items {

		hbeItem := &models.BookingReport{}

		mapping_bookingreportitem_to_hbe(item, hbeItem)

		response.Bookings = append(response.Bookings, hbeItem)
	}

	return response
}
