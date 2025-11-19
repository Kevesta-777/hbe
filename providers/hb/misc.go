package hb

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"strings"
	"time"

	roomresutils "roomres/utils"
)

func (m *HBClient) GetBookingInfo(request *models.BookingInfoRequest) *models.BookingInfoResponse {

	bookingDetailResponse := m.SendBookingDetailRequest(request.BookingId)

	response := &models.BookingInfoResponse{}
	// ret, _ := json.Marshal(bookingDetailResponse)

	mapping_bookingdetailresponse_to_hbe(bookingDetailResponse, response)

	// ret, _ = json.Marshal(response)

	return response
}

func (m *HBClient) GetHotelContent(request *HotelContentRequest) *HotelContentResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.ContentEndPoint, m.CreateHttpHeaders())

	requestedUrlParams := request.GenerateUrlParams()

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetHotelContent - request data", fmt.Sprintf("%s - %s", m.ContentEndPoint, requestedUrlParams))
	}

	httpResponse := httpClient.SendRequest(&roomresutils.IntegrationHttpRequest{Method: "GET", UrlParameters: requestedUrlParams, RequestBodySpecified: false})

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetHotelContent - response data", fmt.Sprintf("%s", httpResponse))
	}

	var serviceResponse HotelContentResponse

	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetHotelContent - deserialization", fmt.Sprintf("%v", request))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetHotelContent - deserialization", fmt.Sprintf("%s", requestedUrlParams))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetHotelContent - deserialization", fmt.Sprintf("%s", httpResponse))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetHotelContent - deserialization", errResponse.Error())
	}

	return &serviceResponse
}

func (m *HBClient) ListBookingReport(request *models.BookingReportRequest) *models.BookingReportResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	endPoint := strings.Replace(m.SearchEndPoint, "/hotels", "", 1)

	httpClient := roomresutils.NewIntegrationHttp(endPoint, m.CreateHttpHeaders())

	reportRequest := &BookingReportRequest{}

	mapping_hbe_to_bookingreportrequest(request, reportRequest)

	requestedUrlParams := reportRequest.GenerateUrlParams()

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" BookingReportRequest - request data", fmt.Sprintf("%s - %s", endPoint, requestedUrlParams))
	}

	httpResponse := httpClient.SendRequest(&roomresutils.IntegrationHttpRequest{Method: "GET", UrlParameters: requestedUrlParams, RequestBodySpecified: false})

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" BookingReportRequest - response data", fmt.Sprintf("%s", httpResponse))
	}

	var reportResponse BookingReportResponse

	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&reportResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" BookingReportRequest - deserialization", fmt.Sprintf("%v", request))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" BookingReportRequest - deserialization", fmt.Sprintf("%s", requestedUrlParams))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" BookingReportRequest - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" BookingReportRequest - deserialization", errResponse.Error())
	}

	bookingIds := []string{}
	response := &models.BookingReportResponse{}

	if reportResponse.Bookings == nil {
		return response
	}

	for _, book := range reportResponse.Bookings.Items {
		bookingIds = append(bookingIds, book.Reference)
	}

	bookingDetails := m.SendBookingDetailRequests(bookingIds)

	m.mapping_bookingreportresponse_to_hbe(bookingDetails, response, m.Destinations)

	return response
}

func (m *HBClient) LoadDestinations(request *DestinationRequest) *DestinationResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.ContentEndPoint, m.CreateHttpHeaders())

	requestedUrlParams := request.GenerateUrlParams()

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" LoadDestinations - request data", fmt.Sprintf("%s - %s", m.ContentEndPoint, requestedUrlParams))
	}

	httpResponse := httpClient.SendRequest(&roomresutils.IntegrationHttpRequest{Method: "GET", UrlParameters: requestedUrlParams, RequestBodySpecified: false})

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" LoadDestinations - response data", fmt.Sprintf("%s", httpResponse))
	}

	var serviceResponse DestinationResponse

	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" LoadDestinations - deserialization", fmt.Sprintf("%v", request))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" LoadDestinations - deserialization", fmt.Sprintf("%s", requestedUrlParams))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" LoadDestinations - deserialization", fmt.Sprintf("%s", httpResponse))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" LoadDestinations - deserialization", errResponse.Error())
	}

	return &serviceResponse
}

func (m *HBClient) LoadAllDestinations() *DestinationResponse {

	response := &DestinationResponse{Destinations: []*Destination{}}
	request := &DestinationRequest{IndexFrom: 1}

	for {

		request.IndexTo = request.IndexFrom + 999

		localResponse := m.LoadDestinations(request)

		if len(localResponse.Destinations) > 0 {
			response.Destinations = append(response.Destinations, localResponse.Destinations...)

			request.IndexFrom += len(response.Destinations)
		} else {
			break
		}
	}

	return response
}

func (m *HBClient) Init() {

	response := m.LoadAllDestinations()

	m.Destinations = map[string]*Destination{}

	for _, destination := range response.Destinations {
		m.Destinations[strings.ToUpper(destination.Code)] = destination
	}

	//fmt.Printf("%v", m.Destinations)
}

//local functions
func (m *HBClient) SendBookingDetailRequests(bookingIds []string) []*BookingDetailResponse {

	closableChannel := NewClosableChannel()

	var responses []*BookingDetailResponse

	var i int = 0
	var maxBatches int = m.NumberOfThreads

	if len(bookingIds) < maxBatches {
		maxBatches = len(bookingIds)
	}
	for i < maxBatches {
		go m.SendBookingDetailRequestChannel(closableChannel, bookingIds[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = 30000

	for len(responses) < len(bookingIds) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			if response == nil {
				responses = append(responses, nil)
			} else {
				responses = append(responses, response.(*BookingDetailResponse))
			}
		case <-time.After(time.Duration(float64(time.Second) * remaining)):
			break
		}

		time2 := time.Now()
		duration := time2.Sub(time1)

		totalTime = time.Duration(float64(time.Second) * (totalTime.Seconds() + duration.Seconds()))

		if totalTime.Seconds() >= float64(smartTimeout) {
			closableChannel.Close()
			break
		}

		if i < len(bookingIds) {
			go m.SendBookingDetailRequestChannel(closableChannel, bookingIds[i])
			i++
		}
	}

	return responses
}

func (m *HBClient) SendBookingDetailRequestChannel(closableChannel *ClosableChannel, bookingId string) {

	defer func() {
		if err := recover(); err != nil {
			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	bookingReportResponse := m.SendBookingDetailRequest(bookingId)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- bookingReportResponse
	})
}

func (m *HBClient) SendBookingDetailRequest(bookId string) *BookingDetailResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	fmt.Printf("Called SendBookingDetailRequest = %s\n", bookId)

	endPoint := strings.Replace(m.SearchEndPoint, "/hotels", "", 1)

	httpClient := roomresutils.NewIntegrationHttp(endPoint, m.CreateHttpHeaders())

	detailRequest := &BookingDetailRequest{
		BookingId: bookId,
	}

	requestedUrlParams := detailRequest.GenerateUrlParams()

	fmt.Printf("requestedUrlParams = %s\n", requestedUrlParams)

	httpResponse := httpClient.SendRequest(&roomresutils.IntegrationHttpRequest{Method: "GET", UrlParameters: requestedUrlParams, RequestBodySpecified: false})

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendBookingDetailRequest - response data", fmt.Sprintf("%s", httpResponse))
	}

	var detailResponse BookingDetailResponse

	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&detailResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingDetailRequest - deserialization", fmt.Sprintf("%s", bookId))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingDetailRequest - deserialization", fmt.Sprintf("%s", requestedUrlParams))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" BookingRSendBookingDetailRequesteportRequest - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingDetailRequest - deserialization", errResponse.Error())
	}
	return &detailResponse
}
