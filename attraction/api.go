package attraction

import (
	"bytes"
	"encoding/json"
	"fmt"
	"roomres/model/attraction"
	"roomres/repository"
	roomresutils "roomres/utils"
	"strings"
)

const AttractionProviderId = 20

func (m *AttractionClient) SendContentAPIForCountry() (error, *attraction.CountryResponse) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	url := fmt.Sprintf("%s/%s",
		m.Settings.ContentApiEndPoint,
		"countries/en",
	)
	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendContentAPIForCountry - request", fmt.Sprintf("%s", url))
	}

	httpClient := roomresutils.NewIntegrationHttp(url, m.CreateHttpHeaders())

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendContentAPIForCountry - request", fmt.Sprintf("%s", url))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendContentAPIForCountry - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendContentAPIForCountry - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	var serviceResponse attraction.CountryResponse

	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendContentAPIForCountry - request", fmt.Sprintf("%v", url))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendContentAPIForCountry - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendContentAPIForCountry - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, &serviceResponse
}

func (m *AttractionClient) SendContentAPIForDestination(country string) (error, *attraction.DestinationResponse) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	url := fmt.Sprintf("%s/%s/%s",
		m.Settings.ContentApiEndPoint,
		"destinations/en/",
		country,
	)
	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendContentAPIForDestination - request", fmt.Sprintf("%s", url))
	}

	httpClient := roomresutils.NewIntegrationHttp(url, m.CreateHttpHeaders())

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendContentAPIForDestination - request", fmt.Sprintf("%s", url))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendContentAPIForDestination - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendContentAPIForDestination - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	var serviceResponse attraction.DestinationResponse

	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendContentAPIForDestination - request", fmt.Sprintf("%s", url))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendContentAPIForDestination - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendContentAPIForDestination - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, &serviceResponse
}

func (m *AttractionClient) SendContentAPIForSegments() (error, *attraction.SegmentResponse) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	url := fmt.Sprintf("%s/%s",
		m.Settings.ContentApiEndPoint,
		"segments/en",
	)
	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendContentAPIForSegments - request", fmt.Sprintf("%s", url))
	}

	httpClient := roomresutils.NewIntegrationHttp(url, m.CreateHttpHeaders())

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendContentAPIForSegments - request", fmt.Sprintf("%s", url))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendContentAPIForSegments - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendContentAPIForSegments - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	var serviceResponse attraction.SegmentResponse

	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendContentAPIForSegments - request", fmt.Sprintf("%s", url))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendContentAPIForSegments - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendContentAPIForSegments - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, &serviceResponse
}

func (m *AttractionClient) SearchActivity(searchRequest *attraction.SearchRequest) (error, *attraction.SearchResponse) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ActivityApiEndPoint+"/activities", m.CreateHttpHeadersSearch())

	requestData, _ := json.Marshal(searchRequest)
	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SearchActivity - request", fmt.Sprintf("%s", requestData))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBody:          requestData,
			RequestBodySpecified: true,
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SearchActivity - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SearchActivity - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SearchActivity - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	var serviceResponse attraction.SearchResponse

	body, err := roomresutils.RetrieveCompressedDataByReader(httpResponse.Response.Header, bytes.NewReader(httpResponse.ResponseBody))

	var errResponse error

	if err != nil {
		errResponse = err
	} else {

		errResponse = json.Unmarshal(
			body,
			&serviceResponse)
	}

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SearchActivity - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SearchActivity - response", fmt.Sprintf("%s", body))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SearchActivity - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, &serviceResponse
}

func (m *AttractionClient) GetActivityContent(activityContentRequest *attraction.ActivityContentRequest) (error, *attraction.ActivityContentResponse) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ContentApiEndPoint+"/activities", m.CreateHttpHeaders())

	requestData, _ := json.Marshal(activityContentRequest)
	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetActivityContent - request", fmt.Sprintf("%s", requestData))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBody:          requestData,
			RequestBodySpecified: true,
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetActivityContent - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetActivityContent - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetActivityContent - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	var serviceResponse attraction.ActivityContentResponse

	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetActivityContent - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetActivityContent - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetActivityContent - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, &serviceResponse
}

func (m *AttractionClient) GetActivityDetail(detailRequest *attraction.DetailRequest) (error, *attraction.DetailResponse) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ActivityApiEndPoint+"/activities/details/full", m.CreateHttpHeaders())

	requestData, _ := json.Marshal(detailRequest)
	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetActivityDetail - request", fmt.Sprintf("%s", requestData))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBody:          requestData,
			RequestBodySpecified: true,
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetActivityDetail - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetActivityDetail - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetActivityDetail - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	var serviceResponse attraction.DetailResponse

	body, err := roomresutils.RetrieveCompressedDataByReader(httpResponse.Response.Header, bytes.NewReader(httpResponse.ResponseBody))

	var errResponse error

	if err != nil {
		errResponse = err
	} else {

		errResponse = json.Unmarshal(
			body,
			&serviceResponse)
	}

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetActivityDetail - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetActivityDetail - response", fmt.Sprintf("%s", body))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetActivityDetail - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, &serviceResponse
}

func (m *AttractionClient) RetrievePickups(pickupRequest *attraction.RetrievePickupRequest) (error, *attraction.RetrievePickupResponse) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ActivityApiEndPoint+"/activities/excursions/retrievePickups", m.CreateHttpHeaders())

	requestData, _ := json.Marshal(pickupRequest)
	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetActivityDetail - request", fmt.Sprintf("%s", requestData))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBody:          requestData,
			RequestBodySpecified: true,
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" RetrievePickups - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" RetrievePickups - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" RetrievePickups - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	var serviceResponse attraction.RetrievePickupResponse

	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" RetrievePickups - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" RetrievePickups - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" RetrievePickups - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, &serviceResponse
}

func (m *AttractionClient) PreBookingConfirm(detailRequest *attraction.PreConfirmRequest) (error, *attraction.BookingDetailResponse) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ActivityApiEndPoint+"/bookings/en/preconfirm", m.CreateHttpHeaders())

	requestData, _ := json.Marshal(detailRequest)
	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" PreBookingConfirm - request", fmt.Sprintf("%s", requestData))
	}
	m.ProviderLogRepository.CreateLogRecord(AttractionProviderId, repository.ProviderLogType_PriceCheckRequest, m.GetBookingId(detailRequest.ClientReference), string(requestData))
	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "PUT",
			UrlParameters:        "",
			RequestBody:          requestData,
			RequestBodySpecified: true,
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" PreBookingConfirm - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" PreBookingConfirm - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}
	m.ProviderLogRepository.CreateLogRecord(AttractionProviderId, repository.ProviderLogType_PriceCheckResponse, m.GetBookingId(detailRequest.ClientReference), string(httpResponse.ResponseBody))
	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" PreBookingConfirm - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	var serviceResponse attraction.BookingDetailResponse

	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" PreBookingConfirm - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" PreBookingConfirm - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" PreBookingConfirm - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, &serviceResponse
}

func (m *AttractionClient) BookingConfirm(confirmRequest *attraction.ConfirmRequest) (error, *attraction.BookingDetailResponse) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ActivityApiEndPoint+"/bookings", m.CreateHttpHeaders())

	requestData, _ := json.Marshal(confirmRequest)
	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" BookingConfirm - request", fmt.Sprintf("%s", requestData))
	}
	m.ProviderLogRepository.CreateLogRecord(AttractionProviderId, repository.ProviderLogType_BookingMakeRequest, m.GetBookingId(confirmRequest.ClientReference), string(requestData))
	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "PUT",
			UrlParameters:        "",
			RequestBody:          requestData,
			RequestBodySpecified: true,
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" BookingConfirm - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" BookingConfirm - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}
	m.ProviderLogRepository.CreateLogRecord(AttractionProviderId, repository.ProviderLogType_BookingMakeResponse, m.GetBookingId(confirmRequest.ClientReference), string(httpResponse.ResponseBody))
	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" BookingConfirm - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	var serviceResponse attraction.BookingDetailResponse

	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" BookingConfirm - request", fmt.Sprintf("%v", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" BookingConfirm - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" BookingConfirm - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, &serviceResponse
}

func (m *AttractionClient) BookingCancel(cancelRequest *attraction.CancelRequest) (error, *attraction.BookingDetailResponse) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(
		fmt.Sprintf("%s/bookings/%s/%s", m.Settings.ActivityApiEndPoint, cancelRequest.Language, cancelRequest.ClientReference),
		m.CreateHttpHeaders())

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" BookingCancel - request", fmt.Sprintf("%s", httpClient.EndPoint))
	}
	requestData, _ := json.Marshal(cancelRequest)
	m.ProviderLogRepository.CreateLogRecord(AttractionProviderId, repository.ProviderLogType_BookingCancelRequest, m.GetBookingId(cancelRequest.ClientReference), string(requestData))
	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "DELETE",
			UrlParameters:        "?cancellationFlag=CANCELLATION",
			RequestBodySpecified: false,
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" BookingCancel - request", fmt.Sprintf("%s", httpClient.EndPoint))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" BookingCancel - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}
	m.ProviderLogRepository.CreateLogRecord(AttractionProviderId, repository.ProviderLogType_BookingCancelResponse, m.GetBookingId(cancelRequest.ClientReference), string(httpResponse.ResponseBody))
	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" BookingCancel - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	var serviceResponse attraction.BookingDetailResponse

	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" BookingCancel - request", fmt.Sprintf("%v", httpClient.EndPoint))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" BookingCancel - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" BookingCancel - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, &serviceResponse
}

func (m *AttractionClient) GetBookingDetail(reference string) (error, *attraction.BookingDetailResponse) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	url := fmt.Sprintf("%s/%s/%s",
		m.Settings.ActivityApiEndPoint,
		"bookings/en",
		reference,
	)

	httpClient := roomresutils.NewIntegrationHttp(url, m.CreateHttpHeaders())

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingDetail - request", fmt.Sprintf("%s", url))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingDetail - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetBookingDetail - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	var serviceResponse attraction.BookingDetailResponse

	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingDetail - request", fmt.Sprintf("%v", url))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingDetail - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingDetail - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, &serviceResponse
}
func (m *AttractionClient) GetBookingId(clientReference string) string {
	if strings.Contains(clientReference, "RoomRes") {
		return strings.ReplaceAll(clientReference, "RoomRes", "")
	}
	return clientReference
}
