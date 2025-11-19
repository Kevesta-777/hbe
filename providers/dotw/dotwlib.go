package dotw

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"roomres/hbemodels/models"
	"roomres/repository"
	roomresutils "roomres/utils"
	"strconv"
	"strings"
	"time"

	//"github.com/go-errors/errors"

	. "github.com/ahmetb/go-linq"
)

type DotwSettings struct {
	EndPointUrl        string `json:"EndPointUrl"`
	UserName           string `json:"UserName"`
	PasswordMD5        string `json:"PasswordMD5"`
	CompanyCode        string `json:"CompanyCode"`
	DefaultResidency   int    `json:"DefaultResidency"`
	DefaultNationality int    `json:"DefaultNationality"`
	DefaultCurrency    int    `json:"DefaultCurrency"`
}

type DotwClient struct {
	HotelsPerBatch  int
	NumberOfThreads int
	SmartTimeout    int

	Settings *DotwSettings

	CommissionProvider    models.ICommissionProvider
	RepositoryFactory     *repository.RepositoryFactory
	ProviderlogRepository repository.IProviderlogRepository

	Log roomresutils.ILog
}

func NewHotelBookingProvider(hotelProviderSettings *models.HotelProviderSettings, logging roomresutils.ILog) *DotwClient {

	dotwClient := &DotwClient{

		Log: logging,

		SmartTimeout:       hotelProviderSettings.SmartTimeout,
		HotelsPerBatch:     hotelProviderSettings.HotelsPerBatch,
		NumberOfThreads:    hotelProviderSettings.NumberOfThreads,
		CommissionProvider: hotelProviderSettings.CommissionProvider,
		RepositoryFactory:  hotelProviderSettings.RepositoryFactory,

		ProviderlogRepository: hotelProviderSettings.RepositoryFactory.CreateProviderlogRepository(),
	}

	var dotwSettings *DotwSettings

	err := json.Unmarshal([]byte(hotelProviderSettings.Metadata), &dotwSettings)

	if err != nil {
		logging.LogEvent(roomresutils.EventTypeError, "DotW settings", fmt.Sprintf("%s", hotelProviderSettings.Metadata))
	}

	dotwClient.Settings = dotwSettings

	return dotwClient
}

func (m *DotwClient) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "text/xml",
		"Connection":   "close",
	}
}

func (m *DotwClient) InitBasicRequest(basicRequest *BasicRequest) {

	basicRequest.UserName = m.Settings.UserName
	basicRequest.Password = m.Settings.PasswordMD5
	basicRequest.CompanyCode = m.Settings.CompanyCode
	basicRequest.Product = "hotel"
	basicRequest.Source = "1"
}

func (m *DotwClient) NewSearchRequest() *SearchRequest {

	request := &SearchRequest{ActionSearchHotels: &ActionSearchHotels{}}
	request.ActionSearchHotels.ActionName = "searchhotels"

	m.InitBasicRequest(&request.BasicRequest)

	return request
}

func (m *DotwClient) NewHotelSearchRequest() *HotelSearchRequest {

	request := &HotelSearchRequest{ActionGetRooms: &ActionGetRooms{}}
	request.ActionGetRooms.ActionName = "getrooms"

	m.InitBasicRequest(&request.BasicRequest)

	return request
}

func (m *DotwClient) NewSearchBookingRequest() *SearchBookingsRequest {

	request := &SearchBookingsRequest{ActionSearchBookings: &ActionSearchBookings{}}
	request.ActionSearchBookings.ActionName = "searchbookings"

	m.InitBasicRequest(&request.BasicRequest)

	return request
}

func (m *DotwClient) NewBookingDetailRequest() *BookingDetailRequest {

	request := &BookingDetailRequest{ActionBookingDetail: &ActionBookingDetail{}}
	request.ActionBookingDetail.ActionName = "getbookingdetails"

	m.InitBasicRequest(&request.BasicRequest)

	return request
}

func (m *DotwClient) NewBookingSaveRequest() *BookingSaveRequest {

	request := &BookingSaveRequest{ActionBookingSave: &ActionBookingSave{}}
	request.ActionBookingSave.ActionName = "savebooking"

	m.InitBasicRequest(&request.BasicRequest)

	return request
}

func (m *DotwClient) NewBookingConfirmRequest() *BookingConfirmRequest {

	request := &BookingConfirmRequest{ActionBookingConfirm: &ActionBookingConfirm{}}
	request.ActionBookingConfirm.ActionName = "confirmbooking"

	m.InitBasicRequest(&request.BasicRequest)

	return request
}

func (m *DotwClient) NewBookingCancelRequest() *BookingCancelRequest {

	request := &BookingCancelRequest{ActionBookingCancel: &ActionBookingCancel{}}
	request.ActionBookingCancel.ActionName = "cancelbooking"

	m.InitBasicRequest(&request.BasicRequest)

	request.Product = ""

	return request
}

func (m *DotwClient) CancelBooking(bookingCancelRequest *models.BookingCancelRequest) *models.BookingCancelResponse {

	var bookingCancelResponse models.BookingCancelResponse

	for _, bookingRoomRef := range strings.Split(bookingCancelRequest.Ref, "|") {

		_, success := m.CancelBookingRoom(bookingRoomRef, bookingCancelRequest.InternalRef)

		if !success {
			bookingCancelResponse.Status = "Failed"
			return &bookingCancelResponse
		}
	}

	bookingCancelResponse.Status = "200"

	bookingCancelResponse.Ref = bookingCancelRequest.Ref
	bookingCancelResponse.InternalRef = bookingCancelRequest.InternalRef

	return &bookingCancelResponse
}

func (m *DotwClient) CancelBookingRoom(bookingRoomRef string, internalRef string) (string, bool) {

	request := m.NewBookingCancelRequest()

	request.ActionBookingCancel.BookingCancelDetails = &BookingCancelDetails{

		BookingType: 1,
		BookingCode: bookingRoomRef,
	}

	request.ActionBookingCancel.BookingCancelDetails.Confirm = "no"

	response := m.SendBookingCancelRequest(request, internalRef)

	request.ActionBookingCancel.BookingCancelDetails.Confirm = "yes"
	request.ActionBookingCancel.BookingCancelDetails.Service = &RequestService{
		ReferenceNumber: bookingRoomRef,
		PenaltyApplied:  response.Services[0].CancellationPenalty.Charge.Value,
	}

	finalResponse := m.SendBookingCancelRequest(request, internalRef)

	return bookingRoomRef, finalResponse.IsSuccesful()
}

func (m *DotwClient) SendBookingCancelRequest(bookingCancelRequest *BookingCancelRequest, internalRef string) *BookingCancelResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	serializer := roomresutils.NewSerializer(true)
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.EndPointUrl, m.CreateHttpHeaders())

	requestData, err := serializer.Serialize(bookingCancelRequest)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingCancelRequest - serialization", fmt.Sprintf("%v", bookingCancelRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingCancelRequest - serialization", err.Error())
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "DOTW - SendBookingCancelRequest - request", fmt.Sprintf("%s", requestData))
	}

	m.ProviderlogRepository.CreateLogRecord(DotwProviderId, repository.ProviderLogType_BookingCancelRequest, internalRef, string(requestData))

	responseData, errResponse := httpClient.Send(requestData)

	m.ProviderlogRepository.CreateLogRecord(DotwProviderId, repository.ProviderLogType_BookingCancelResponse, internalRef, string(responseData))

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "DOTW - SendBookingCancelRequest - response", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingCancelRequest - response", fmt.Sprintf("%v", bookingCancelRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingCancelRequest - response", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingCancelRequest - response", errResponse.Error())
	}

	var bookingCancelResponse *BookingCancelResponse

	errResponse = xml.Unmarshal(responseData, &bookingCancelResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingCancelRequest - deserialization", fmt.Sprintf("%v", bookingCancelResponse))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingCancelRequest - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingCancelRequest - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingCancelRequest - deserialization", errResponse.Error())
	}

	return bookingCancelResponse
}

func (m *DotwClient) CancelBookingConfirm(bookingCancelConfirmationRequest *models.BookingCancelConfirmationRequest) *models.BookingCancelConfirmationResponse {

	return nil
}

func (m *DotwClient) SendSpecialRequest(bookingSpecialRequestRequest *models.BookingSpecialRequestRequest) *models.BookingSpecialRequestResponse {

	return nil
}

func (m *DotwClient) CheckRateMismatch(hbeBookingRequest *models.BookingRequest, rateBasises []*RateBasis) bool {

	if len(rateBasises) == 0 {
		return false
	}

	var buf bytes.Buffer

	requestedRate := hbeBookingRequest.Total
	returnedRate := rateBasises[0].Total.Value

	passRatesCheck := requestedRate >= returnedRate ||
		(requestedRate < returnedRate &&
			((returnedRate-requestedRate)/requestedRate) <= 0.05)

	if passRatesCheck {
		buf.WriteString("Rates Check Passed  | ")
	} else {
		buf.WriteString("Rates Check Failed  | ")
	}

	buf.WriteString(fmt.Sprintf("Total Rate Requested %.2f  | ", requestedRate))
	buf.WriteString(fmt.Sprintf("Total Rate Returned %.2f  | ", returnedRate))

	requestedCancellationDeadline := hbeBookingRequest.CancellationDeadline
	_, returnedCancellationDeadline := GenerateCancellationPolicyText2(rateBasises[0].CancellationRules)

	passCancellationDeadlineCheck := requestedCancellationDeadline == returnedCancellationDeadline || requestedCancellationDeadline == ""

	var printCancellationDeadlines = func() {
		buf.WriteString(fmt.Sprintf("Cancellation Deadline Requested %s  | ", requestedCancellationDeadline))
		buf.WriteString(fmt.Sprintf("Cancellation Deadline Returned %s  | ", returnedCancellationDeadline))
	}

	if passCancellationDeadlineCheck {

		if requestedCancellationDeadline != "" {

			if returnedCancellationDeadline == "" {
				passCancellationDeadlineCheck = false
			} else {

				requestedCancellationDeadlineTime, _ := time.Parse(roomresutils.LayoutYYYYMMDD, requestedCancellationDeadline)
				returnedCancellationDeadlineTime, _ := time.Parse(roomresutils.LayoutYYYYMMDD, returnedCancellationDeadline)

				if returnedCancellationDeadlineTime.Before(requestedCancellationDeadlineTime) {

					if returnedCancellationDeadlineTime.Before(time.Now().AddDate(0, 0, 9)) {

						passCancellationDeadlineCheck = false
					} else {

						if requestedCancellationDeadlineTime.Sub(returnedCancellationDeadlineTime).Hours()/24.0 > 3 {
							passCancellationDeadlineCheck = false
						}
					}
				}
			}
		}

		if passCancellationDeadlineCheck {
			buf.WriteString("Cancellation Deadline Check Passed  | ")
		} else {
			buf.WriteString("Cancellation Deadline Check Failed  | ")
		}

		printCancellationDeadlines()
	} else {
		buf.WriteString("Cancellation Deadline Check Failed  | ")

		printCancellationDeadlines()
	}

	m.ProviderlogRepository.CreateLogRecord(
		DotwProviderId, repository.ProviderLogType_PriceCheckResponse, hbeBookingRequest.InternalRef, buf.String())

	return true
}

func (m *DotwClient) MakeBooking(hbeBookingRequest *models.BookingRequest) *models.BookingResponse {

	// get dotw country codes from db
	m.PopulateDotwCountryCodes(hbeBookingRequest)

	hotelSearchRequest := m.NewHotelSearchRequest()

	mapping_hbe_bookingrequest_to_getroomsrequest(m.Settings, hbeBookingRequest, hotelSearchRequest)

	hotelSearchResponse := m.SendHotelSearchRequestWithLock(hotelSearchRequest, true, hbeBookingRequest.InternalRef)

	if rateBasises := CheckBookingLocks(hbeBookingRequest, hotelSearchResponse); len(rateBasises) != len(hbeBookingRequest.Hotel.Rooms) {

		bookingResponse := &models.BookingResponse{}

		bookingResponse.BookingStatus = models.BookingStatusFailedRestartEnum
		bookingResponse.ErrorMessages = []*models.ErrorMessage{
			&models.ErrorMessage{Message: "Selected room is not available."}}

		return bookingResponse
	} else {

		m.CheckRateMismatch(hbeBookingRequest, rateBasises)

		request := m.NewBookingConfirmRequest()

		mapping_hbe_bookingconfirmrequest(m.Settings, rateBasises, hbeBookingRequest, request)

		response := m.SendBookingConfirmRequest(request)

		if response.IsSuccesful() {

			bookingResponse := &models.BookingResponse{}

			cxlPolicyText, _, _, _ := GenerateCancellationPolicy(m.CommissionProvider, rateBasises[0], len(hbeBookingRequest.Hotel.Rooms), m.Settings.DefaultCurrency)

			bookingResponse.BookingStatus = models.BookingStatusConfirmedEnum

			bookingCodes, bookingReferenceNumbers, bookingTotal := func() (string, string, float32) {

				var codes, refNumbers bytes.Buffer
				var total float32

				for _, booking := range response.Bookings {

					if codes.Len() > 0 {
						codes.WriteString("|")
					}
					codes.WriteString(booking.BookingCode)

					if refNumbers.Len() > 0 {
						refNumbers.WriteString("|")
					}
					refNumbers.WriteString(booking.BookingReferenceNumber)

					total += booking.Price.Value
				}

				return codes.String(), refNumbers.String(), total
			}()

			bookingResponse.Booking = &models.Booking{
				Ref:                bookingCodes,
				ItineraryId:        "",
				SupplierReference:  bookingReferenceNumbers,
				SupplierName:       "",
				Total:              bookingTotal,
				CancellationPolicy: cxlPolicyText,
			}

			return bookingResponse
		} else {

			bookingResponse := &models.BookingResponse{}

			if response.IsFailure() /*response.Successful == "FALSE"*/ {
				bookingResponse.BookingStatus = models.BookingStatusFailedRestartEnum
			} else {
				bookingResponse.BookingStatus = models.BookingStatusFailedEnum
			}

			bookingResponse.ErrorMessages = []*models.ErrorMessage{
				&models.ErrorMessage{Message: "Selected room is not available."}}

			return bookingResponse
		}
	}
}

func (m *DotwClient) SendBookingConfirmRequest(bookingConfirmRequest *BookingConfirmRequest) *BookingConfirmResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	serializer := roomresutils.NewSerializer(true)
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.EndPointUrl, m.CreateHttpHeaders())

	requestData, err := serializer.Serialize(bookingConfirmRequest)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingConfirmRequest - serialization", fmt.Sprintf("%v", bookingConfirmRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingConfirmRequest - serialization", err.Error())
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "DOTW - SendBookingConfirmRequest - request", fmt.Sprintf("%s", requestData))
	}

	m.ProviderlogRepository.CreateLogRecord(DotwProviderId, repository.ProviderLogType_BookingMakeRequest, bookingConfirmRequest.ActionBookingConfirm.BookingRequestDetails.InternalBookingRef, string(requestData))

	//responseData, errResponse := httpClient.Send(requestData)

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			RequestBodySpecified: true,
			RequestBody:          requestData,
			Timeout:              120 * time.Second,
		})

	responseData, errResponse := httpResponse.ResponseBody, httpResponse.Err

	m.ProviderlogRepository.CreateLogRecord(DotwProviderId, repository.ProviderLogType_BookingMakeResponse, bookingConfirmRequest.ActionBookingConfirm.BookingRequestDetails.InternalBookingRef, string(responseData))

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "DOTW - SendBookingConfirmRequest - response", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingConfirmRequest - response", fmt.Sprintf("%v", bookingConfirmRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingConfirmRequest - response", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingConfirmRequest - response", errResponse.Error())
	}

	var bookingConfirmResponse *BookingConfirmResponse

	errResponse = xml.Unmarshal(responseData, &bookingConfirmResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingConfirmRequest - deserialization", fmt.Sprintf("%v", bookingConfirmResponse))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingConfirmRequest - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingConfirmRequest - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingConfirmRequest - deserialization", errResponse.Error())
	}

	return bookingConfirmResponse
}

func (m *DotwClient) SendBookingSaveRequest(bookingSaveRequest *BookingSaveRequest) *BookingSaveResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	serializer := roomresutils.NewSerializer(true)
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.EndPointUrl, m.CreateHttpHeaders())

	requestData, err := serializer.Serialize(bookingSaveRequest)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingSaveRequest - serialization", fmt.Sprintf("%v", bookingSaveRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingSaveRequest - serialization", err.Error())
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "DOTW - SendBookingSaveRequest - request", fmt.Sprintf("%s", requestData))
	}

	responseData, errResponse := httpClient.Send(requestData)

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "DOTW - SendBookingSaveRequest - response", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingSaveRequest - response", fmt.Sprintf("%v", bookingSaveRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingSaveRequest - response", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingSaveRequest - response", errResponse.Error())
	}

	var bookingSaveResponse *BookingSaveResponse

	errResponse = xml.Unmarshal(responseData, &bookingSaveResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingSaveRequest - deserialization", fmt.Sprintf("%v", bookingSaveResponse))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingSaveRequest - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingSaveRequest - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingSaveRequest - deserialization", errResponse.Error())
	}

	return bookingSaveResponse
}

func (m *DotwClient) SendHotelSearchRequestWithLock(hotelSearchRequest *HotelSearchRequest, lock bool, internalBookingRef string) *HotelSearchResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	serializer := roomresutils.NewSerializer(true)
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.EndPointUrl, m.CreateHttpHeaders())

	requestData, err := serializer.Serialize(hotelSearchRequest)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendHotelSearchRequest - serialization", fmt.Sprintf("%v", hotelSearchRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendHotelSearchRequest - serialization", err.Error())
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) || (lock && logScope.AllowLogging(roomresutils.EventTypeInfo1)) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "DOTW - SendHotelSearchRequest - request", fmt.Sprintf("%s", requestData))
	}

	if lock {
		m.ProviderlogRepository.CreateLogRecord(
			DotwProviderId, repository.ProviderLogType_PriceCheckRequest, internalBookingRef, string(requestData))
	}

	responseData, errResponse := httpClient.Send(requestData)

	if lock {
		m.ProviderlogRepository.CreateLogRecord(
			DotwProviderId, repository.ProviderLogType_PriceCheckResponse, internalBookingRef, string(responseData))
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) || (lock && logScope.AllowLogging(roomresutils.EventTypeInfo1)) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "DOTW - SendHotelSearchRequest - response", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendHotelSearchRequest - response", fmt.Sprintf("%v", hotelSearchRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendHotelSearchRequest - response", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendHotelSearchRequest - response", errResponse.Error())
	}

	var hotelSearchResponse *HotelSearchResponse

	errResponse = xml.Unmarshal(responseData, &hotelSearchResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SearchRequestBatch - deserialization", fmt.Sprintf("%v", hotelSearchRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SearchRequestBatch - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SearchRequestBatch - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SearchRequestBatch - deserialization", errResponse.Error())
	}

	return hotelSearchResponse
}

func (m *DotwClient) SendSearchBookingsRequest(searchBookingsRequest *SearchBookingsRequest) *SearchBookingsResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	serializer := roomresutils.NewSerializer(true)
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.EndPointUrl, m.CreateHttpHeaders())

	requestData, err := serializer.Serialize(searchBookingsRequest)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendSearchBookingsRequest - serialization", fmt.Sprintf("%v", searchBookingsRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendSearchBookingsRequest - serialization", err.Error())
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "DOTW - SendSearchBookingsRequest - request", fmt.Sprintf("%s", requestData))
	}

	responseData, errResponse := httpClient.Send(requestData)

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "DOTW - SendSearchBookingsRequest - response", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendSearchBookingsRequest - response", fmt.Sprintf("%v", searchBookingsRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendSearchBookingsRequest - response", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendSearchBookingsRequest - response", errResponse.Error())
	}

	var searchBookingsResponse *SearchBookingsResponse

	errResponse = xml.Unmarshal(responseData, &searchBookingsResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendSearchBookingsRequest - deserialization", fmt.Sprintf("%v", searchBookingsResponse))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendSearchBookingsRequest - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendSearchBookingsRequest - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendSearchBookingsRequest - deserialization", errResponse.Error())
	}

	return searchBookingsResponse
}

func (m *DotwClient) SendHotelSearchRequest(hotelSearchRequest *HotelSearchRequest) *HotelSearchResponse {
	return m.SendHotelSearchRequestWithLock(hotelSearchRequest, false, "")
}

func (m *DotwClient) SearchRequestBatch(searchRequest *SearchRequest) *SearchResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	serializer := roomresutils.NewSerializer(true)
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.EndPointUrl, m.CreateHttpHeaders())

	//availabilityRequest.IdsElement = roomresutils.SerializeArrayInt(availabilityRequest.Ids)
	// serialize HotelIds into FieldValues

	requestData, err := serializer.Serialize(searchRequest)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SearchRequestBatch - serialization", fmt.Sprintf("%v", searchRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SearchRequestBatch - serialization", err.Error())
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "DOTW - SearchRequestBatch - request", fmt.Sprintf("%s", requestData))
	}

	responseData, errResponse := httpClient.Send(requestData)

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "DOTW - SearchRequestBatch - response", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SearchRequestBatch - response", fmt.Sprintf("%v", searchRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SearchRequestBatch - response", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SearchRequestBatch - response", errResponse.Error())
	}

	var searchResponse *SearchResponse

	errResponse = xml.Unmarshal(responseData, &searchResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SearchRequestBatch - deserialization", fmt.Sprintf("%v", searchRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SearchRequestBatch - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SearchRequestBatch - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SearchRequestBatch - deserialization", errResponse.Error())
	}

	return searchResponse
}

func (m *DotwClient) SearchRequestBatchChannel(closableChannel *roomresutils.ClosableChannel, searchRequest *SearchRequest) {

	defer func() {
		if err := recover(); err != nil {

			m.Log.LogEvent(roomresutils.EventTypeError, "DOTW - SearchRequestBatchChannel", fmt.Sprintf("%v", err))

			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	searchResponse := m.SearchRequestBatch(searchRequest)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- searchResponse
	})
}

func (m *DotwClient) SplitSearchRequest(searchRequest *SearchRequest) []*SearchRequest {

	searchRequestsCities := m.SplitSearchRequestByCity(searchRequest)

	searchRequests := []*SearchRequest{}

	for _, searchRequestCity := range searchRequestsCities {

		searchRequestSizes := m.SplitSearchRequestBySize(searchRequestCity)

		searchRequests = append(searchRequests, searchRequestSizes...)
	}

	return searchRequests
}

func (m *DotwClient) SplitSearchRequestByCity(searchRequest *SearchRequest) []*SearchRequest {

	searchRequests := []*SearchRequest{}

	cityHotels := map[string]*SearchRequest{}

	for _, supplierHotelId := range searchRequest.ActionSearchHotels.HotelIds {

		_, cityCode := ExtractDotwHotelId(supplierHotelId)

		if _, ok := cityHotels[cityCode]; !ok {
			cityHotels[cityCode] = searchRequest.Clone()
			cityHotels[cityCode].ActionSearchHotels.CityCode = cityCode
			cityHotels[cityCode].ActionSearchHotels.HotelIds = []string{}
		}

		cityHotels[cityCode].ActionSearchHotels.HotelIds = append(cityHotels[cityCode].ActionSearchHotels.HotelIds, supplierHotelId)
	}

	From(cityHotels).Select(func(item interface{}) interface{} {
		return item.(KeyValue).Value.(*SearchRequest)
	}).ToSlice(&searchRequests)

	return searchRequests
}

func (m *DotwClient) SplitSearchRequestBySize(searchRequest *SearchRequest) []*SearchRequest {

	batches := []*SearchRequest{}

	var counter int = 0
	for counter < len(searchRequest.ActionSearchHotels.HotelIds) {

		var batch *SearchRequest

		roomresutils.Clone(searchRequest, &batch)

		var batchSize int = m.HotelsPerBatch
		if counter+m.HotelsPerBatch > len(searchRequest.ActionSearchHotels.HotelIds) {

			batchSize = len(searchRequest.ActionSearchHotels.HotelIds) - counter
		}

		batch.ActionSearchHotels.HotelIds = searchRequest.ActionSearchHotels.HotelIds[counter : counter+batchSize]

		batches = append(batches, batch)

		counter += batchSize
	}

	return batches
}

func (m *DotwClient) SearchRequestBatches(searchRequests []*SearchRequest) (combinedResponse *SearchResponse) {

	closableChannel := roomresutils.NewClosableChannel()

	var responses []*SearchResponse

	var i int = 0
	var maxBatches int = m.NumberOfThreads

	if len(searchRequests) < maxBatches {
		maxBatches = len(searchRequests)
	}

	for i < maxBatches {
		go m.SearchRequestBatchChannel(closableChannel, searchRequests[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = m.SmartTimeout

	for len(responses) < len(searchRequests) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:

			if response == nil {
				responses = append(responses, nil)
			} else {
				responses = append(responses, response.(*SearchResponse))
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

		if i < len(searchRequests) {
			go m.SearchRequestBatchChannel(closableChannel, searchRequests[i])
			i++
		}
	}

	if len(responses) < len(searchRequests) {
		m.Log.LogEvent(roomresutils.EventTypeInfo2,
			"DOTW - SendSearchRequest ",
			fmt.Sprintf("%d - %d", len(searchRequests), len(responses)),
		)
	}

	combinedSearchResponse := &SearchResponse{Items: []*SearchResultItem{}}

	for _, response := range responses {

		if response != nil && response.Items != nil {
			combinedSearchResponse.Items =
				append(
					combinedSearchResponse.Items,
					response.Items...,
				)
		}
	}

	return combinedSearchResponse
}

func (m *DotwClient) PopulateDotwCountryCodes(bookingRequest *models.BookingRequest) {

	indexedCountryCodes := map[string]int{}

	for _, hbeRoom := range bookingRequest.Hotel.Rooms {

		for _, hbeGuest := range hbeRoom.Guests {

			key := strings.ToUpper(hbeGuest.CountryOfPassport)
			if _, ok := indexedCountryCodes[key]; !ok {
				indexedCountryCodes[key] = 0
			}

			key = strings.ToUpper(hbeGuest.CountryOfNationality)
			if _, ok := indexedCountryCodes[key]; !ok {
				indexedCountryCodes[key] = 0
			}
		}
	}

	uniqueCodes := []string{}

	for key, _ := range indexedCountryCodes {
		uniqueCodes = append(uniqueCodes, key)
	}

	countryRepository := m.RepositoryFactory.CreateCountryIntRepository()
	countries := countryRepository.GetByCodes(uniqueCodes)
	for _, country := range countries {
		indexedCountryCodes[strings.ToUpper(country.Code)] = country.DotwCode
	}

	for _, hbeRoom := range bookingRequest.Hotel.Rooms {

		for i, _ := range hbeRoom.Guests {

			hbeRoom.Guests[i].CountryOfResidencyInternalCode = func() string {
				code, _ := indexedCountryCodes[strings.ToUpper(hbeRoom.Guests[i].CountryOfPassport)]
				return strconv.Itoa(code)
			}()

			hbeRoom.Guests[i].CountryOfNationalityInternalCode = func() string {
				code, _ := indexedCountryCodes[strings.ToUpper(hbeRoom.Guests[i].CountryOfNationality)]
				return strconv.Itoa(code)
			}()
		}
	}
}

func (m *DotwClient) SearchRequest(hbeHotelSearchRequest *models.HotelSearchRequest) *models.HotelSearchResponse {

	if len(hbeHotelSearchRequest.RequestedRooms) > 5 {
		return &models.HotelSearchResponse{}
	}

	/*
		// before the maxCapacityRoom

		if models.CheckDifferentCapacities(hbeHotelSearchRequest.RequestedRooms) {
			return &models.HotelSearchResponse{}
		}
	*/

	maxCapacityRoom := models.FindMaxCapacityRoomRequest(hbeHotelSearchRequest.RequestedRooms)

	if maxCapacityRoom.Children > 4 || len(maxCapacityRoom.ChildAges) > 4 {
		return &models.HotelSearchResponse{}
	}

	if len(hbeHotelSearchRequest.HotelIds) == 1 && (len(hbeHotelSearchRequest.SpecificRoomRefs) > 0 || hbeHotelSearchRequest.Details) {

		hotelSearchRequest := m.NewHotelSearchRequest()

		mapping_hbe_to_getroomsrequest(m.Settings, hbeHotelSearchRequest, hotelSearchRequest)

		hotelSearchResponse := m.SendHotelSearchRequest(hotelSearchRequest)

		hbeHotelSearchResponse := &models.HotelSearchResponse{}

		mapping_getroomsresponse_to_hbe(m.CommissionProvider, hotelSearchRequest, hotelSearchResponse, hbeHotelSearchRequest, hbeHotelSearchResponse, m.Settings.DefaultCurrency)

		return hbeHotelSearchResponse

	} else {

		searchRequest := m.NewSearchRequest()

		mapping_hbe_to_searchrequest(m.Settings, hbeHotelSearchRequest, searchRequest)

		batches := m.SplitSearchRequest(searchRequest)

		indexRequestsByHotelId := func() map[string]*SearchRequest {

			result := map[string]*SearchRequest{}

			for _, batch := range batches {

				batch.ActionSearchHotels.PopulateRequestedHotelIds()

				for _, hotelId := range batch.ActionSearchHotels.RequestedResult.Filters.Condition.Conditions[0].FieldValues {

					result[hotelId] = batch
				}
			}

			return result
		}()

		response := m.SearchRequestBatches(batches)

		hotelSearchResponse := &models.HotelSearchResponse{}

		mapping_searchresponse_to_hbe(response, hbeHotelSearchRequest, hotelSearchResponse, indexRequestsByHotelId)

		return hotelSearchResponse
	}
}

func (m *DotwClient) GetRoomCxl(roomCxlRequest *models.RoomCxlRequest) *models.RoomCxlResponse {
	return nil
}

func (m *DotwClient) GetBookingInfo(request *models.BookingInfoRequest) *models.BookingInfoResponse {
	bookingDetailRequest := m.NewBookingDetailRequest()
	bookingDetailRequest.ActionBookingDetail.BookingsDetailRequestParam = &BookingsDetailRequestParam{
		BookingType: 1,
		BookingCode: request.BookingId,
	}

	response := m.SendBookingDetailRequest(bookingDetailRequest)

	return mapping_bookingdetail_hbe(response)
}

func (m *DotwClient) ListBookingReport(request *models.BookingReportRequest) *models.BookingReportResponse {
	searBookingsRequest := m.NewSearchBookingRequest()

	mapping_hbe_to_searchbookingsrequest(request, searBookingsRequest)

	searchBookingsResponse := m.SendSearchBookingsRequest(searBookingsRequest)

	bookingDetailRequests := []*BookingDetailRequest{}
	if searchBookingsResponse.Bookings != nil && len(searchBookingsResponse.Bookings) > 0 {

		for _, booking := range searchBookingsResponse.Bookings {
			bookingDetailRequest := m.NewBookingDetailRequest()
			bookingDetailRequest.ActionBookingDetail.BookingsDetailRequestParam = &BookingsDetailRequestParam{
				BookingType: 1,
				BookingCode: booking.BookingCode,
			}
			bookingDetailRequests = append(bookingDetailRequests, bookingDetailRequest)
		}
	}
	bookingDetailResponses := m.SendBookingDetailRequests(bookingDetailRequests)

	hbeBookingReportResponse := &models.BookingReportResponse{}

	mapping_searchbookingsresponse_to_hbe(searchBookingsResponse, bookingDetailResponses, hbeBookingReportResponse)

	return hbeBookingReportResponse
}

// local functions
func (m *DotwClient) SendBookingDetailRequests(requests []*BookingDetailRequest) []*BookingDetailResponse {
	closableChannel := roomresutils.NewClosableChannel()

	var responses []*BookingDetailResponse

	var i int = 0
	var maxBatches int = m.NumberOfThreads

	if len(requests) < maxBatches {
		maxBatches = len(requests)
	}

	for i < maxBatches {
		go m.SendBookingDetailRequestChannel(closableChannel, requests[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = m.SmartTimeout

	for len(responses) < len(requests) {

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

		if i < len(requests) {
			go m.SendBookingDetailRequestChannel(closableChannel, requests[i])
			i++
		}
	}

	return responses
}

func (m *DotwClient) SendBookingDetailRequestChannel(closableChannel *roomresutils.ClosableChannel, request *BookingDetailRequest) {

	defer func() {
		if err := recover(); err != nil {
			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	response := m.SendBookingDetailRequest(request)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- response
	})
}

func (m *DotwClient) SendBookingDetailRequest(request *BookingDetailRequest) *BookingDetailResponse {
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	serializer := roomresutils.NewSerializer(true)
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.EndPointUrl, m.CreateHttpHeaders())

	requestData, err := serializer.Serialize(request)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingDetailRequest - serialization", fmt.Sprintf("%v", request))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingDetailRequest - serialization", err.Error())
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "DOTW - SendBookingDetailRequest - request", fmt.Sprintf("%s", requestData))
	}

	responseData, errResponse := httpClient.Send(requestData)

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "DOTW - SendBookingDetailRequest - response", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingDetailRequest - response", fmt.Sprintf("%v", request))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingDetailRequest - response", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingDetailRequest - response", errResponse.Error())
	}

	var response *BookingDetailResponse

	errResponse = xml.Unmarshal(responseData, &response)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingDetailRequest - deserialization", fmt.Sprintf("%v", response))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingDetailRequest - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingDetailRequest - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(roomresutils.EventTypeError, "DOTW - SendBookingDetailRequest - deserialization", errResponse.Error())
	}

	return response
}

func (m *DotwClient) FindBookingInfo(request *models.FindBookingInfoRequest) *models.BookingInfoResponse {
	return &models.BookingInfoResponse{HotelPhoneNumber: ""}
}

func (m *DotwClient) Init() {

}
