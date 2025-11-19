package dida

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"roomres/repository"

	roomresutils "roomres/utils"
)

func (m *DidaClient) SendBookRequest(bookingRequest *CreateBookingRequest) *CreateBookingResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.CreateBookingEndPoint, m.CreateHttpHeaders())

	requestData, err := json.Marshal(bookingRequest)

	fmt.Printf("requestUrl=%s\n", m.CreateBookingEndPoint)
	fmt.Printf("requestData=%s\n", requestData)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "HB SendBookRequest - serialization", fmt.Sprintf("%v", bookingRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "HB SendBookRequest - serialization", err.Error())
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendBookRequest - request data", fmt.Sprintf("%s", requestData))
	}

	m.ProviderlogRepository.CreateLogRecord(DidaProviderId, repository.ProviderLogType_BookingMakeRequest, bookingRequest.ClientReference, string(requestData))

	httpResponse, errResponseA := httpClient.Send(requestData)

	m.ProviderlogRepository.CreateLogRecord(DidaProviderId, repository.ProviderLogType_BookingMakeResponse, bookingRequest.ClientReference, string(httpResponse))

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendBookRequest - response data", fmt.Sprintf("%s", httpResponse))
	}

	if errResponseA != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookRequest - requested data", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookRequest - response error", errResponseA.Error())
	}

	var bookResponse CreateBookingResponse

	fmt.Printf("httpResponse = %s\n", httpResponse)

	errResponse := json.Unmarshal(
		httpResponse,
		&bookResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookRequest - deserialization", fmt.Sprintf("%v", bookingRequest))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookRequest - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookRequest - deserialization", fmt.Sprintf("%s", httpResponse))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookRequest - deserialization", errResponse.Error())
	}

	if bookResponse.CreateBookingResponseSuccess == nil { //it is not from success code(201)
		errorResp := &DidaResponseError{}
		errResponse = json.Unmarshal(httpResponse, errorResp)
		if errResponse != nil {
			logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingRequest - deserialize error(ErrorResponse)", errResponse.Error())
			return nil
		}
		bookResponse.ErrorType = (*ErrorType)(errorResp.Error)
	}

	return &bookResponse
}

func (m *DidaClient) SendCancelRequest(bookingCancelRequest *models.BookingCancelRequest) *CancelBookingResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	cancelRequest := &CancelBookingRequest{}

	cancelRequest.CommonHeader.Header = &Header{
		ClientID:   m.ClientID,
		LicenseKey: m.LicenseKey,
	}
	cancelRequest.BookingID = bookingCancelRequest.Ref

	httpClient := roomresutils.NewIntegrationHttp(m.CancelBookingEndpoint, m.CreateHttpHeaders())
	requestData, err := json.Marshal(cancelRequest)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "CancelBooking - serialization", fmt.Sprintf("%s", bookingCancelRequest.InternalRef))
		logScope.LogEvent(roomresutils.EventTypeError, "CancelBooking - serialization", err.Error())
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, "CancelBooking - request data", fmt.Sprintf("%s", cancelRequest))
	}

	m.ProviderlogRepository.CreateLogRecord(DidaProviderId, repository.ProviderLogType_BookingCancelRequest, bookingCancelRequest.InternalRef, string(requestData))

	responseData, errResponse := httpClient.Send(requestData)

	m.ProviderlogRepository.CreateLogRecord(DidaProviderId, repository.ProviderLogType_BookingCancelResponse, bookingCancelRequest.InternalRef, fmt.Sprintf("%s", responseData))

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, "CancelBooking - response data", fmt.Sprintf("%s", responseData))
	}

	var cancelResponse CancelBookingResponse

	errResponse = json.Unmarshal(responseData, &cancelResponse)

	if errResponse != nil {

		logScope.LogEvent(roomresutils.EventTypeError, "CancelBooking - deserialization", bookingCancelRequest.InternalRef)
		logScope.LogEvent(roomresutils.EventTypeError, "CancelBooking - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "CancelBooking - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(roomresutils.EventTypeError, "CancelBooking - deserialization", errResponse.Error())
	}

	return &cancelResponse
}

func (m *DidaClient) SendSearchBooking(request *SearchBookingRequest) *SearchBookingResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.SearchBookingEndPoint, m.CreateHttpHeaders())

	requestData, err := json.Marshal(request)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "SearchBookingRequest - serialization", fmt.Sprintf("%v", request))
		logScope.LogEvent(roomresutils.EventTypeError, "SearchBookingRequest - serialization", err.Error())
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "SearchBookingRequest - request data", fmt.Sprintf("%s", requestData))
	}

	responseData, errResponse := httpClient.Send(requestData)

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "SearchBookingRequest - response data", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "SearchBookingRequest - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "SearchBookingRequest - response", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(roomresutils.EventTypeError, "SearchBookingRequest - error", errResponse.Error())
	}

	var searchBookingResponse *SearchBookingResponse

	errResponse = json.Unmarshal(responseData, &searchBookingResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "SearchBookingRequest - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "SearchBookingRequest - response", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(roomresutils.EventTypeError, "SearchBookingRequest - unmarshal error", errResponse.Error())
	}

	return searchBookingResponse
}

func mapping_hbe_to_cancelconfirmationrequest(hbeBookingCancelConfirmationRequest *models.BookingCancelConfirmationRequest, cancelBookingConfirmRequest *CancelBookingConfirmRequest) {

	cancelBookingConfirmRequest.BookingID = hbeBookingCancelConfirmationRequest.Ref
	cancelBookingConfirmRequest.ConfirmID = hbeBookingCancelConfirmationRequest.CancelRef
}

func mapping_cancelconfirmationresponse_to_hbe(cancelBookingConfirmResponse *CancelBookingConfirmResponse, hbeCancelConfirmationResponse *models.BookingCancelConfirmationResponse) {

	if cancelBookingConfirmResponse == nil {
		return
	}

	cancelBookingConfirmResult := cancelBookingConfirmResponse.CancelBookingConfirmResponseSuccess

	if cancelBookingConfirmResult == nil {
		hbeCancelConfirmationResponse.Status = "Failed"
		return
	} else {
		hbeCancelConfirmationResponse.Status = "200"

		if cancelBookingConfirmResponse.ErrorType != nil {

			hbeCancelConfirmationResponse.ErrorMessages = []*models.ErrorMessage{}

			hbeErrorMessage := &models.ErrorMessage{}
			mapping_errormessage_to_hbe(cancelBookingConfirmResponse.ErrorType, hbeErrorMessage)

			hbeCancelConfirmationResponse.ErrorMessages = append(hbeCancelConfirmationResponse.ErrorMessages, hbeErrorMessage)
		}
	}
}
