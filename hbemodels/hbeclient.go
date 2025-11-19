package hbemodels

import (
	"encoding/json"
	"fmt"
	"os"
	"roomres/hbemodels/models"
	"roomres/rrcontext"
	"roomres/utils"
)

type HbeClient struct {
	HbeHostUrl   string
	HbeSignature string
	Context      *rrcontext.Context
}

func NewHbeClientWithDefaults(context *rrcontext.Context) *HbeClient {

	return &HbeClient{
		HbeHostUrl:   os.Getenv("ROOMRES_HBE_HOST"),
		HbeSignature: os.Getenv("HBE_SIGNATURE"),
		Context:      context,
	}
}

func (m *HbeClient) SearchRequest(hotelSearchRequest *models.HotelSearchRequest) *models.HotelSearchResponse {

	return m.SendSearchRequest(hotelSearchRequest)
}

func (m *HbeClient) SendSearchRequest(searchRequest *models.HotelSearchRequest) *models.HotelSearchResponse {

	logScope := m.Context.Log.StartLogScope(utils.LogScopeRef{})

	httpClient := utils.NewIntegrationHttp(
		m.HbeHostUrl+"/search",
		map[string]string{
			"Hbe-Signature": m.HbeSignature,
		})

	requestData, err := json.Marshal(searchRequest)

	if err != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Search - serialization", fmt.Sprintf("%v", searchRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Search - serialization", err.Error())
	}

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, "HBE Search - request data", fmt.Sprintf("%s", requestData))
	}

	responseData, errResponse := httpClient.Send(requestData)

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, "HBE Search - response data", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Search - request", fmt.Sprintf("%v", searchRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Search - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(utils.EventTypeError, "HBE Search - request", errResponse.Error())
	}

	//if searchRequest.UserId == 503 {
	//	logScope.LogEvent(utils.EventTypeInfo1, "HBE Search - deserialization", fmt.Sprintf("%s", responseData))
	//}

	var searchResponse *models.HotelSearchResponse

	errResponse = json.Unmarshal(responseData, &searchResponse)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Search - deserialization", fmt.Sprintf("%v", searchRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Search - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(utils.EventTypeError, "HBE Search - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(utils.EventTypeError, "HBE Search - deserialization", errResponse.Error())
	}

	return searchResponse
}

func (m *HbeClient) SendBookingRequest(bookingRequest *models.BookingRequest) *models.BookingResponse {

	logScope := m.Context.Log.StartLogScope(utils.LogScopeRef{})

	httpClient := utils.NewIntegrationHttp(
		m.HbeHostUrl+"/makebooking",
		map[string]string{
			"Hbe-Signature": m.HbeSignature,
		})

	requestData, err := json.Marshal(bookingRequest)

	if err != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Request - serialization", fmt.Sprintf("%v", bookingRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Request - serialization", err.Error())
	}

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, "HBE Booking Request - request data", fmt.Sprintf("%s", requestData))
	}

	responseData, errResponse := httpClient.Send(requestData)

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, "HBE Booking Request - response data", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Request - request", fmt.Sprintf("%v", bookingRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Request - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Request - request", errResponse.Error())
	}

	var bookingResponse *models.BookingResponse

	errResponse = json.Unmarshal(responseData, &bookingResponse)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Response - deserialization", fmt.Sprintf("%v", bookingRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Response - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Response - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Response - deserialization", errResponse.Error())
	}

	return bookingResponse
}

func (m *HbeClient) SendBookingInfoRequest(bookingRequest *models.BookingInfoRequest) *models.BookingInfoResponse {

	logScope := m.Context.Log.StartLogScope(utils.LogScopeRef{})

	httpClient := utils.NewIntegrationHttp(
		m.HbeHostUrl+"/getbookinginfo",
		map[string]string{
			"Hbe-Signature": m.HbeSignature,
		})

	requestData, err := json.Marshal(bookingRequest)

	if err != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Info Request - serialization", fmt.Sprintf("%v", bookingRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Info Request - serialization", err.Error())
	}

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, "HBE Booking Info Request - request data", fmt.Sprintf("%s", requestData))
	}

	responseData, errResponse := httpClient.Send(requestData)

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, "HBE Booking Info Request - response data", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Info Request - request", fmt.Sprintf("%v", bookingRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Info Request - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Info Request - request", errResponse.Error())
	}

	var bookingInfoResponse *models.BookingInfoResponse

	errResponse = json.Unmarshal(responseData, &bookingInfoResponse)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Info Response - deserialization", fmt.Sprintf("%v", bookingRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Info Response - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Info Response - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Info Response - deserialization", errResponse.Error())
	}

	return bookingInfoResponse
}

func (m *HbeClient) SendFindBookingInfoRequest(bookingRequest *models.FindBookingInfoRequest) *models.BookingInfoResponse {

	logScope := m.Context.Log.StartLogScope(utils.LogScopeRef{})

	httpClient := utils.NewIntegrationHttp(
		m.HbeHostUrl+"/findbookinginfo",
		map[string]string{
			"Hbe-Signature": m.HbeSignature,
		})

	requestData, err := json.Marshal(bookingRequest)

	if err != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Find Booking Info Request - serialization", fmt.Sprintf("%v", bookingRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Find Booking Info Request - serialization", err.Error())
	}

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, "HBE Find Booking Info Request - request data", fmt.Sprintf("%s", requestData))
	}

	responseData, errResponse := httpClient.Send(requestData)

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, "HBE Find Booking Info Request - response data", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Find Booking Info Request - request", fmt.Sprintf("%v", bookingRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Find Booking Info Request - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(utils.EventTypeError, "HBE Find Booking Info Request - request", errResponse.Error())
	}

	var bookingInfoResponse *models.BookingInfoResponse

	errResponse = json.Unmarshal(responseData, &bookingInfoResponse)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Info Response - deserialization", fmt.Sprintf("%v", bookingRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Info Response - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Info Response - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Info Response - deserialization", errResponse.Error())
	}

	return bookingInfoResponse
}

func (m *HbeClient) SendSpecialRequest(specialRequestRequest *models.BookingSpecialRequestRequest) *models.BookingSpecialRequestResponse {

	logScope := m.Context.Log.StartLogScope(utils.LogScopeRef{})

	httpClient := utils.NewIntegrationHttp(
		m.HbeHostUrl+"/sendspecialrequest",
		map[string]string{
			"Hbe-Signature": m.HbeSignature,
		})

	requestData, err := json.Marshal(specialRequestRequest)

	if err != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Send Special Request Request - serialization", fmt.Sprintf("%v", specialRequestRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Send Special Request Request - serialization", err.Error())
	}

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, "HBE Send Special Request Request - request data", fmt.Sprintf("%s", requestData))
	}

	responseData, errResponse := httpClient.Send(requestData)

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, "HBE Send Special Request Request - response data", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Send Special Request Request - request", fmt.Sprintf("%v", specialRequestRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Send Special Request Request - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(utils.EventTypeError, "HBE Send Special Request Request - request", errResponse.Error())
	}

	var specialRequestResponse *models.BookingSpecialRequestResponse

	errResponse = json.Unmarshal(responseData, &specialRequestResponse)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Info Response - deserialization", fmt.Sprintf("%v", specialRequestRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Info Response - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Info Response - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Info Response - deserialization", errResponse.Error())
	}

	return specialRequestResponse
}

func (m *HbeClient) CancelBooking(bookingCancelRequest *models.BookingCancelRequest) *models.BookingCancelResponse {

	logScope := m.Context.Log.StartLogScope(utils.LogScopeRef{})

	httpClient := utils.NewIntegrationHttp(
		m.HbeHostUrl+"/requestbookingcancellation",
		map[string]string{
			"Hbe-Signature": m.HbeSignature,
		})

	requestData, err := json.Marshal(bookingCancelRequest)

	if err != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Cancel Request - serialization", fmt.Sprintf("%v", bookingCancelRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Cancel Request - serialization", err.Error())
	}

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, "HBE Booking Cancel Request - request data", fmt.Sprintf("%s", requestData))
	}

	responseData, errResponse := httpClient.Send(requestData)

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, "HBE Booking Cancel Request - response data", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Cancel Request - request", fmt.Sprintf("%v", bookingCancelRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Cancel Request - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Cancel Request - request", errResponse.Error())
	}

	var response *models.BookingCancelResponse

	errResponse = json.Unmarshal(responseData, &response)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Cancel Response - deserialization", fmt.Sprintf("%v", bookingCancelRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Cancel Response - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Cancel Response - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Cancel Response - deserialization", errResponse.Error())
	}

	return response
}

func (m *HbeClient) CancelBookingConfirm(bookingCancelConfirmationRequest *models.BookingCancelConfirmationRequest) *models.BookingCancelConfirmationResponse {

	logScope := m.Context.Log.StartLogScope(utils.LogScopeRef{})

	httpClient := utils.NewIntegrationHttp(
		m.HbeHostUrl+"/confirmbookingcancellation",
		map[string]string{
			"Hbe-Signature": m.HbeSignature,
		})

	requestData, err := json.Marshal(bookingCancelConfirmationRequest)

	if err != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Cancel Confirm Request - serialization", fmt.Sprintf("%v", bookingCancelConfirmationRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Cancel Confirm Request - serialization", err.Error())
	}

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, "HBE Booking Cancel Confirm Request - request data", fmt.Sprintf("%s", requestData))
	}

	responseData, errResponse := httpClient.Send(requestData)

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, "HBE Booking Cancel Confirm Request - response data", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Cancel Confirm Request - request", fmt.Sprintf("%v", bookingCancelConfirmationRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Cancel Confirm Request - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Cancel Confirm Request - request", errResponse.Error())
	}

	var response *models.BookingCancelConfirmationResponse

	errResponse = json.Unmarshal(responseData, &response)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Cancel Confirm Response - deserialization", fmt.Sprintf("%v", bookingCancelConfirmationRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Cancel Confirm Response - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Cancel Confirm Response - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(utils.EventTypeError, "HBE Booking Cancel Confirm Response - deserialization", errResponse.Error())
	}

	return response
}

func (m *HbeClient) SendListBookingReportRequest(reportRequest *models.BookingReportRequest) *models.BookingReportResponse {

	logScope := m.Context.Log.StartLogScope(utils.LogScopeRef{})

	httpClient := utils.NewIntegrationHttp(
		m.HbeHostUrl+"/listbookingreport",
		map[string]string{
			"Hbe-Signature": m.HbeSignature,
		})

	requestData, err := json.Marshal(reportRequest)

	if err != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE BookingReport Request - serialization", fmt.Sprintf("%v", reportRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE BookingReport Request - serialization", err.Error())
	}

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, "HBE BookingReport Request - request data", fmt.Sprintf("%s", requestData))
	}

	responseData, errResponse := httpClient.Send(requestData)

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, "HBE BookingReport Request - response data", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE BookingReport Request - request", fmt.Sprintf("%v", reportRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE BookingReport Request - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(utils.EventTypeError, "HBE BookingReport Request - request", errResponse.Error())
	}

	var reportResponse *models.BookingReportResponse

	errResponse = json.Unmarshal(responseData, &reportResponse)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE BookingReport Response - deserialization", fmt.Sprintf("%v", reportRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE BookingReport Response - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(utils.EventTypeError, "HBE BookingReport Response - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(utils.EventTypeError, "HBE BookingReport Response - deserialization", errResponse.Error())
	}

	return reportResponse
}

func (m *HbeClient) SendRoomCxlRequest(request *models.RoomCxlRequest) *models.RoomCxlResponse {

	logScope := m.Context.Log.StartLogScope(utils.LogScopeRef{})

	httpClient := utils.NewIntegrationHttp(
		m.HbeHostUrl+"/getroomcxl",
		map[string]string{
			"Hbe-Signature": m.HbeSignature,
		})

	requestData, err := json.Marshal(request)

	if err != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE SendRoomCxlRequest - serialization", fmt.Sprintf("%v", request))
		logScope.LogEvent(utils.EventTypeError, "HBE SendRoomCxlRequest - serialization", err.Error())
	}

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, "HBE SendRoomCxlRequest - request data", fmt.Sprintf("%s", requestData))
	}

	responseData, errResponse := httpClient.Send(requestData)

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, "HBE SendRoomCxlRequest - response data", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE SendRoomCxlRequest - request", fmt.Sprintf("%v", request))
		logScope.LogEvent(utils.EventTypeError, "HBE SendRoomCxlRequest - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(utils.EventTypeError, "HBE SendRoomCxlRequest - request", errResponse.Error())
	}

	var response *models.RoomCxlResponse

	errResponse = json.Unmarshal(responseData, &response)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE SendRoomCxlRequest - deserialization", fmt.Sprintf("%v", request))
		logScope.LogEvent(utils.EventTypeError, "HBE SendRoomCxlRequest - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(utils.EventTypeError, "HBE SendRoomCxlRequest - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(utils.EventTypeError, "HBE SendRoomCxlRequest - deserialization", errResponse.Error())
	}

	return response
}
