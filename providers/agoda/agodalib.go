package agoda

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	repository "roomres/repository"
	roomresutils "roomres/utils"
	"strconv"
	"time"
)

type AgodaSettings struct {
	HotelsPerBatch  int `json:"HotelsPerBatch"`
	NumberOfThreads int `json:"NumberOfThreads"`
	SmartTimeout    int `json:"SmartTimeout"`

	SiteId                                  string `json:"SiteId"`
	ApiKey                                  string `json:"ApiKey"`
	SearchEndPoint                          string `json:"SearchEndPoint"`
	PriceCheckEndPoint                      string `json:"PriceCheckEndPoint"`
	BookingEndPoint                         string `json:"BookingEndPoint"`
	BookingCancellationEndPoint             string `json:"BookingCancellationEndPoint"`
	BookingCancellationConfirmationEndPoint string `json:"BookingCancellationConfirmationEndPoint"`
	SpecialRequestEndPoint                  string `json:"SpecialRequestEndPoint"`
	BookingDetailEndPoint                   string `json:"BookingDetailEndPoint"`
	BookingReportEndPoint                   string `json:"BookingReportEndPoint"`

	UserName string `json:"UserName"`
	Password string `json:"SecretKey"`

	CountryCode string `json:"CountryCode"`
	Currency    string `json:"Currency"`
	Language    string `json:"Language"`

	CreditCardInfo *models.CreditCardInfo `json:"CreditCard"`
}
type AgodaClient struct {
	HotelsPerBatch  int
	NumberOfThreads int

	SiteId string
	ApiKey string

	SearchEndPoint                          string
	PriceCheckEndPoint                      string
	BookingConfirmationEndPoint             string
	BookingCancellationEndPoint             string
	BookingCancellationConfirmationEndPoint string
	BookingSpecialRequestEndPoint           string
	BookingDetailsEndpoint                  string
	BookingReportEndpoint                   string

	ProfileCurrency    string
	ProfileUserCountry string
	ProfileLanguage    string

	CreditCardInfo *models.CreditCardInfo

	CommissionProvider models.ICommissionProvider
	RepositoryFactory  *repository.RepositoryFactory

	ProviderlogRepository repository.IProviderlogRepository

	Log roomresutils.ILog

	ProviderActivityLogTaskQueueManager *roomresutils.TaskManager
}

func NewHotelBookingProvider(hotelProviderSettings *models.HotelProviderSettings, logging roomresutils.ILog) *AgodaClient {
	var agodaSettings AgodaSettings
	err := json.Unmarshal([]byte(hotelProviderSettings.Metadata), &agodaSettings)
	if err != nil {
		fmt.Printf("Error : Agoda settings : %s, %s", hotelProviderSettings.Metadata, err)
	}

	agodaClient := &AgodaClient{

		Log: logging,

		SearchEndPoint:                          agodaSettings.SearchEndPoint,
		PriceCheckEndPoint:                      agodaSettings.PriceCheckEndPoint,
		BookingConfirmationEndPoint:             agodaSettings.BookingEndPoint,
		BookingCancellationEndPoint:             agodaSettings.BookingCancellationEndPoint,
		BookingCancellationConfirmationEndPoint: agodaSettings.BookingCancellationConfirmationEndPoint,
		BookingSpecialRequestEndPoint:           agodaSettings.SpecialRequestEndPoint,
		BookingDetailsEndpoint:                  agodaSettings.BookingDetailEndPoint,
		BookingReportEndpoint:                   agodaSettings.BookingReportEndPoint,

		ProfileCurrency:    agodaSettings.Currency,
		ProfileUserCountry: agodaSettings.CountryCode,
		ProfileLanguage:    agodaSettings.Language,
		CreditCardInfo:     agodaSettings.CreditCardInfo,

		SiteId:             agodaSettings.SiteId,
		ApiKey:             agodaSettings.ApiKey,
		HotelsPerBatch:     agodaSettings.HotelsPerBatch,
		NumberOfThreads:    agodaSettings.NumberOfThreads,
		CommissionProvider: hotelProviderSettings.CommissionProvider,
		RepositoryFactory:  hotelProviderSettings.RepositoryFactory,

		ProviderlogRepository: hotelProviderSettings.RepositoryFactory.CreateProviderlogRepository(),

		ProviderActivityLogTaskQueueManager: hotelProviderSettings.ProviderActivityLogTaskQueueManager,
	}

	return agodaClient
}

func (m *AgodaClient) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "application/json",
		"Authorization": fmt.Sprintf(
			"%[1]s:%[2]s",
			m.SiteId,
			m.ApiKey)}
}

func (m *AgodaClient) NewCancelRequest() *CancelRequest {
	cancelRequest := &CancelRequest{}
	return cancelRequest
}

func (m *AgodaClient) CancelBooking(bookingCancelRequest *models.BookingCancelRequest) *models.BookingCancelResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	cancelRequest := m.NewCancelRequest()

	cancelRequest.Ref, _ = strconv.Atoi(bookingCancelRequest.Ref)
	httpClient := roomresutils.NewIntegrationHttp(m.BookingCancellationEndPoint, m.CreateHttpHeaders())
	requestData, err := json.Marshal(cancelRequest)

	if err != nil {

		logScope.LogEvent(roomresutils.EventTypeError, "CancelBooking - serialization", fmt.Sprintf("%v", bookingCancelRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "CancelBooking - serialization", err.Error())
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "CancelBooking - request data", fmt.Sprintf("%s", requestData))
	}

	m.ProviderlogRepository.CreateLogRecord(AgodaProviderId, repository.ProviderLogType_BookingCancelRequest, bookingCancelRequest.InternalRef, string(requestData))

	responseData, errResponse := httpClient.Send(requestData)

	m.ProviderlogRepository.CreateLogRecord(AgodaProviderId, repository.ProviderLogType_BookingCancelResponse, bookingCancelRequest.InternalRef, string(responseData))

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "CancelBooking - response data", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {

		logScope.LogEvent(roomresutils.EventTypeError, "CancelBooking - request", fmt.Sprintf("%v", bookingCancelRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "CancelBooking - response", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "CancelBooking - error", errResponse.Error())
	}

	var cancelResponse *CancelResponse

	errResponse = json.Unmarshal(responseData, &cancelResponse)

	if errResponse != nil {

		logScope.LogEvent(roomresutils.EventTypeError, "CancelBooking - deserialization", fmt.Sprintf("%v", bookingCancelRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "CancelBooking - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "CancelBooking - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(roomresutils.EventTypeError, "CancelBooking - deserialization", errResponse.Error())
	}

	hbeCancelResponse := &models.BookingCancelResponse{}

	mapping_cancelresponse_to_hbe(cancelResponse, hbeCancelResponse, bookingCancelRequest)

	return hbeCancelResponse
}

func (m *AgodaClient) NewCancelConfirmationRequest() *CancelConfirmationRequest {

	cancelConfirmationRequest := &CancelConfirmationRequest{}

	return cancelConfirmationRequest
}

func (m *AgodaClient) CancelBookingConfirm(bookingCancelConfirmationRequest *models.BookingCancelConfirmationRequest) *models.BookingCancelConfirmationResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	cancelConfirmationRequest := m.NewCancelConfirmationRequest()

	mapping_hbe_to_cancelconfirmationrequest(bookingCancelConfirmationRequest, cancelConfirmationRequest)

	httpClient := roomresutils.NewIntegrationHttp(m.BookingCancellationConfirmationEndPoint, m.CreateHttpHeaders())

	requestData, err := json.Marshal(cancelConfirmationRequest)

	if err != nil {

		logScope.LogEvent(roomresutils.EventTypeError, "CancelBookingConfirm - serialization", fmt.Sprintf("%v", cancelConfirmationRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "CancelBookingConfirm - serialization", err.Error())
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "CancelBookingConfirm - request data", fmt.Sprintf("%s", requestData))
	}

	m.ProviderlogRepository.CreateLogRecord(AgodaProviderId, repository.ProviderLogType_BookingCancelConfirmationRequest, bookingCancelConfirmationRequest.InternalRef, string(requestData))

	responseData, errResponse := httpClient.Send(requestData)

	m.ProviderlogRepository.CreateLogRecord(AgodaProviderId, repository.ProviderLogType_BookingCancelConfirmationResponse, bookingCancelConfirmationRequest.InternalRef, string(responseData))

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "CancelBookingConfirm - response data", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {

		logScope.LogEvent(roomresutils.EventTypeError, "CancelBooking - request", fmt.Sprintf("%v", cancelConfirmationRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "CancelBooking - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "CancelBooking - request", errResponse.Error())
	}

	var cancelConfirmationResponse *CancelConfirmationResponse

	errResponse = json.Unmarshal(responseData, &cancelConfirmationResponse)

	if errResponse != nil {

		logScope.LogEvent(roomresutils.EventTypeError, "CancelBookingConfirm - deserialization", fmt.Sprintf("%v", bookingCancelConfirmationRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "CancelBookingConfirm - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "CancelBookingConfirm - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(roomresutils.EventTypeError, "CancelBookingConfirm - deserialization", errResponse.Error())

	}

	hbeCancelConfimationResponse := &models.BookingCancelConfirmationResponse{}

	mapping_cancelconfirmationresponse_to_hbe(cancelConfirmationResponse, hbeCancelConfimationResponse)

	return hbeCancelConfimationResponse
}

func (m *AgodaClient) NewSpecialRequestRequest() *SpecialRequestRequest {

	specialRequestRequest := &SpecialRequestRequest{}

	return specialRequestRequest
}

func (m *AgodaClient) SendSpecialRequest(bookingSpecialRequestRequest *models.BookingSpecialRequestRequest) *models.BookingSpecialRequestResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	specialRequestRequest := m.NewSpecialRequestRequest()

	specialRequestRequest.BookingId, _ = strconv.Atoi(bookingSpecialRequestRequest.Ref)
	specialRequestRequest.SpecialRequest = bookingSpecialRequestRequest.SpecialRequest

	httpClient := roomresutils.NewIntegrationHttp(m.BookingSpecialRequestEndPoint, m.CreateHttpHeaders())

	requestData, err := json.Marshal(specialRequestRequest)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "SendSpecialRequest - serialization", fmt.Sprintf("%v", specialRequestRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "SendSpecialRequest - serialization", err.Error())
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "SendSpecialRequest - request data", fmt.Sprintf("%s", requestData))
	}

	m.ProviderlogRepository.CreateLogRecord(AgodaProviderId, repository.ProviderLogType_SpecialRequestRequest, bookingSpecialRequestRequest.InternalRef, string(requestData))

	responseData, errResponse := httpClient.Send(requestData)

	m.ProviderlogRepository.CreateLogRecord(AgodaProviderId, repository.ProviderLogType_SpecialRequestResponse, bookingSpecialRequestRequest.InternalRef, string(responseData))

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "SendSpecialRequest - response data", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "SendSpecialRequest - request", fmt.Sprintf("%v", specialRequestRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "SendSpecialRequest - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "SendSpecialRequest - request", errResponse.Error())
	}

	var specialRequestResponse *SpecialRequestResponse

	errResponse = json.Unmarshal(responseData, &specialRequestResponse)

	if errResponse != nil {

		logScope.LogEvent(roomresutils.EventTypeError, "SendSpecialRequest - deserialization", fmt.Sprintf("%v", specialRequestRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "SendSpecialRequest - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "SendSpecialRequest - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(roomresutils.EventTypeError, "SendSpecialRequest - deserialization", errResponse.Error())
	}

	hbeBookingSpecialRequestResponse := &models.BookingSpecialRequestResponse{}

	mapping_specialrequestresponse_to_hbe(specialRequestResponse, hbeBookingSpecialRequestResponse)

	return hbeBookingSpecialRequestResponse
}

func (m *AgodaClient) NewBookingDetailsRequest() *BookingDetailsRequest {

	bookingDetailsRequest := &BookingDetailsRequest{}

	return bookingDetailsRequest
}

func (m *AgodaClient) GetBookingsDetails(bookingId string) *BookingItem {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	bookingDetailsRequest := m.NewBookingDetailsRequest()

	bookingDetailsRequest.BookingId = bookingId

	serializer := roomresutils.NewSerializer(true)
	httpClient := roomresutils.NewIntegrationHttp(m.BookingDetailsEndpoint, m.CreateHttpHeaders())

	requestData, err := serializer.Serialize(bookingDetailsRequest)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "BookingDetails - serialization", fmt.Sprintf("%v", bookingDetailsRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "BookingDetails - serialization", err.Error())
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "BookingDetails - request data", fmt.Sprintf("%s", requestData))
	}

	responseData, errResponse := httpClient.Send(requestData)

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "BookingDetails - response data", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "BookingDetails - request", fmt.Sprintf("%v", bookingDetailsRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "BookingDetails - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "BookingDetails - request", errResponse.Error())
	}

	var bookingDetailsResponse *BookingDetailsResponse

	errResponse = json.Unmarshal(responseData, &bookingDetailsResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "BookingDetails - deserialization", fmt.Sprintf("%v", bookingDetailsResponse))
		logScope.LogEvent(roomresutils.EventTypeError, "BookingDetails - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "BookingDetails - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(roomresutils.EventTypeError, "BookingDetails - deserialization", errResponse.Error())
	}

	if len(bookingDetailsResponse.BookingItems) > 0 {
		return bookingDetailsResponse.BookingItems[0]
	}

	return nil
}

func (m *AgodaClient) NewBookingRequest() *BookingRequest {

	bookingRequest := &BookingRequest{
		WaitTime:       120,
		PaymentDetails: &PaymentDetails{},
		BookingDetails: &BookingDetails{
			Language:    m.ProfileLanguage,
			UserCountry: m.ProfileUserCountry,
		},
	}

	mapping_hbe_to_creditcardinfo(m.CreditCardInfo, bookingRequest.PaymentDetails)

	return bookingRequest
}

func PreprocessBookingRequest(hbeBookingRequest *models.BookingRequest) *models.BookingRequest {

	if len(hbeBookingRequest.Hotel.Rooms) > 0 {

		mainRoomRecord := hbeBookingRequest.Hotel.Rooms[0]

		for i := 1; i < len(hbeBookingRequest.Hotel.Rooms); i++ {

			room := hbeBookingRequest.Hotel.Rooms[i]

			mainRoomRecord.Adults += room.Adults
			mainRoomRecord.Children += room.Children
			mainRoomRecord.Count++
			mainRoomRecord.Guests = append(mainRoomRecord.Guests, room.Guests...)
		}

		hbeBookingRequest.Hotel.Rooms = []*models.BookingRoom{mainRoomRecord}
	}

	return hbeBookingRequest
}

func (m *AgodaClient) MakeBooking(hbeBookingRequest *models.BookingRequest) *models.BookingResponse {
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	bookingRequest := m.NewBookingRequest()
	bookingErrorRepository := m.RepositoryFactory.CreateBookingErrorRepository()

	PreprocessBookingRequest(hbeBookingRequest)
	mapping_hbe_to_bookingrequest(hbeBookingRequest, bookingRequest)

	requestData, err := json.Marshal(bookingRequest)

	//precheck first
	preCheckResponse := m.PreCheckRequestForBooking(bookingRequest, hbeBookingRequest.InternalRef)
	if preCheckResponse == nil || preCheckResponse.Status != 200 {
		if preCheckResponse != nil {
			bookingErrorRepository.Create(&repository.BookingError{
				BookingId:       roomresutils.ConvertStringToInt(hbeBookingRequest.InternalRef),
				ResponseMessage: MakeBookingErrorMessage("PreCheck Error", preCheckResponse.Message),
				CreatedAt:       time.Now().UTC(),
			})
		}

		//failure in precheck ,   changed to return restart error
		resp := &models.BookingResponse{
			BookingStatus: models.BookingStatusFailedRestartEnum, //models.BookingStatusFailedEnum,
			ErrorMessages: []*models.ErrorMessage{},
		}

		if preCheckResponse != nil && len(preCheckResponse.ErrorMessages) > 0 {
			for _, err := range preCheckResponse.ErrorMessages {
				resp.ErrorMessages = append(resp.ErrorMessages, &models.ErrorMessage{
					Code:    fmt.Sprintf("%d", err.Code),
					Message: err.MessageText,
				})
			}
		}

		return resp
	}

	httpClient := roomresutils.NewIntegrationHttp(m.BookingConfirmationEndPoint, m.CreateHttpHeaders())

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "MakeBooking - serialization", fmt.Sprintf("%v", bookingRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "MakeBooking - serialization", err.Error())
		bookingErrorRepository.Create(&repository.BookingError{
			BookingId:       roomresutils.ConvertStringToInt(hbeBookingRequest.InternalRef),
			ResponseMessage: MakeBookingErrorMessage("SerializationError", err.Error()),
			CreatedAt:       time.Now().UTC(),
		})
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "MakeBooking - request data", fmt.Sprintf("%s", requestData))
	}

	m.ProviderlogRepository.CreateLogRecord(AgodaProviderId, repository.ProviderLogType_BookingMakeRequest, hbeBookingRequest.InternalRef, string(requestData))

	responseData, errResponse := httpClient.Send(requestData)

	m.ProviderlogRepository.CreateLogRecord(AgodaProviderId, repository.ProviderLogType_BookingMakeResponse, hbeBookingRequest.InternalRef, string(responseData))

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "MakeBooking - response data", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "MakeBooking - request", fmt.Sprintf("%v", bookingRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "MakeBooking - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "MakeBooking - request", errResponse.Error())
		bookingErrorRepository.Create(&repository.BookingError{
			BookingId:       roomresutils.ConvertStringToInt(hbeBookingRequest.InternalRef),
			ResponseMessage: MakeBookingErrorMessage("HttpErrorResponse", errResponse.Error()),
			CreatedAt:       time.Now().UTC(),
		})
	}

	var bookingResponse *BookingResponse

	errResponse = json.Unmarshal(responseData, &bookingResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "MakeBooking - deserialization", fmt.Sprintf("%v", bookingRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "MakeBooking - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "MakeBooking - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(roomresutils.EventTypeError, "MakeBooking - deserialization", errResponse.Error())
		bookingErrorRepository.Create(&repository.BookingError{
			BookingId:       roomresutils.ConvertStringToInt(hbeBookingRequest.InternalRef),
			ResponseMessage: MakeBookingErrorMessage("DeserializationError", errResponse.Error()),
			CreatedAt:       time.Now().UTC(),
		})
	}

	if bookingResponse.ErrorMessage != nil {
		bytesMessage, _ := json.Marshal(bookingResponse.ErrorMessage)
		bookingErrorRepository.Create(&repository.BookingError{
			BookingId:       roomresutils.ConvertStringToInt(hbeBookingRequest.InternalRef),
			ResponseMessage: string(bytesMessage),
			CreatedAt:       time.Now().UTC(),
		})
	} else {
		bookingErrorRepository.Create(&repository.BookingError{
			BookingId:       roomresutils.ConvertStringToInt(hbeBookingRequest.InternalRef),
			ResponseMessage: string(responseData),
			CreatedAt:       time.Now().UTC(),
		})
	}

	hbeBookingResponse := &models.BookingResponse{}

	bookingResponse.RequestString = fmt.Sprintf("%s", requestData)
	bookingResponse.ResponseString = fmt.Sprintf("%s", responseData)

	mapping_bookingresponse_to_hbe(bookingResponse, hbeBookingResponse)
	hbeBookingResponse.ProviderBooking = roomresutils.GenerateProviderBookingGenericJson(fmt.Sprintf("%s", responseData))
	hbeBookingResponse.BookingLog = roomresutils.GenerateProviderBookingGenericJsonFromObject(bookingResponse)

	return hbeBookingResponse
}

func (m *AgodaClient) NewAvailabilityRequest() *AvailabilityRequest {

	availabilityRequest := &AvailabilityRequest{
		WaitTime: 60,
		Criteria: &Criteria{
			Language:    "en-us",
			Currency:    m.ProfileCurrency,
			UserCountry: m.ProfileUserCountry,
		},
		Features: &Features{
			RatesPerProperty: 25,
			Extra:            []string{"content", "surchargeDetail", "CancellationDetail", "BenefitDetail", "dailyRate", "taxDetail", "rateDetail", "promotionDetail"},
		},
	}

	return availabilityRequest
}

func (m *AgodaClient) GetRoomCxl(roomCxlRequest *models.RoomCxlRequest) *models.RoomCxlResponse {
	return nil
}

func (m *AgodaClient) GetBookingInfo(request *models.BookingInfoRequest) *models.BookingInfoResponse {

	bookingDetailsRequest := m.NewBookingDetailsRequestMulti()

	bookingId, _ := strconv.Atoi(request.BookingId)
	bookingDetailsRequest.BookingIds = append(bookingDetailsRequest.BookingIds, bookingId)

	bookingDetailsResponse := m.ListBookingsDetailsMulti(bookingDetailsRequest)

	if len(bookingDetailsResponse.Bookings) > 0 {

		booking := bookingDetailsResponse.Bookings[0]
		detail, _ := json.Marshal(booking)
		paidCurrency := ""
		paidAmount := float32(0)
		if len(booking.TotalRates) > 0 {
			paidCurrency = booking.TotalRates[0].Currency
			paidAmount = booking.TotalRates[0].Inclusive
		}
		guests := []*models.Guest{}

		if booking.GuestDetails != nil && len(booking.GuestDetails) > 0 {
			for _, guest := range booking.GuestDetails {
				guests = append(guests, &models.Guest{
					Primary:           guest.Primary,
					Title:             guest.Title,
					FirstName:         guest.FirstName,
					LastName:          guest.LastName,
					CountryOfPassport: guest.CountryOfPassport,
				})
			}
		}

		return &models.BookingInfoResponse{
			BookingUrl:   booking.SelfServiceUrl,
			BookingId:    strconv.Itoa(booking.BookingId),
			Status:       booking.Status,
			Country:      booking.Property.Country,
			City:         booking.Property.City,
			Hotel:        booking.Property.PropertyName,
			CheckIn:      booking.CheckInDate,
			CheckOut:     booking.CheckOutDate,
			RoomType:     booking.Room.RoomType,
			RoomsNo:      booking.Room.RoomsBooked,
			RatePlan:     booking.Room.RatePlan, //.TotalRateUSD.RatePlan,
			Currency:     paidCurrency,          //"USD",
			RateType:     booking.Room.RateType, //.TotalRateUSD.RateType,
			NetAmount:    booking.TotalRates[0].Exclusive,
			Tax:          booking.TotalRates[0].Tax,  // roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Tax),
			Fee:          booking.TotalRates[0].Fees, // roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Fees),
			TotalAmount:  paidAmount,                 //roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Inclusive),
			Detail:       string(detail),
			PaidCurrency: paidCurrency,
			PaidAmount:   paidAmount,
			Guests:       guests,
		}
	} else {
		//fetch from local repository
		/*
			supplierBooking := m.RepositoryFactory.CreateSupplierBookingRepository().GetByReference(6, request.BookingId)
			if supplierBooking != nil {
				bookingDetail := supplierBooking.Detail

				booking := &BookingDetailsItem{}
				err := json.Unmarshal([]byte(bookingDetail), booking)
				if err == nil {
					paidCurrency := ""
					paidAmount := float32(0)
					if booking.PaymentRateInclusive != nil {
						paidCurrency = booking.PaymentRateInclusive.Currency
						paidAmount = booking.PaymentRateInclusive.Amount
					}
					guests := []*models.Guest{}
					if booking.Guests != nil && len(booking.Guests) > 0 {
						for _, guest := range booking.Guests {
							guests = append(guests, &models.Guest{
								Primary:           guest.Primary,
								Title:             guest.Title,
								FirstName:         guest.FirstName,
								LastName:          guest.LastName,
								CountryOfPassport: guest.CountryOfPassport,
							})
						}
					}
					return &models.BookingInfoResponse{
						BookingUrl: booking.SelfServiceURL,
						BookingId:  booking.BookingId,
						Status:     booking.Status,
						Country:    booking.Country,
						City:       booking.City,
						Hotel:      booking.Hotel,
						CheckIn:    booking.CheckInDate,
						CheckOut:   booking.CheckOutDate,
						RoomType:   booking.RoomType,
						RoomsNo:    booking.RoomsBooked,
						RatePlan:   booking.TotalRateUSD.RatePlan,
						Currency:   paidCurrency, "USD",
						RateType:    booking.TotalRateUSD.RateType,
						NetAmount:   roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Exclusive),
						Tax:         roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Tax),
						Fee:         roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Fees),
						TotalAmount: paidAmount, roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Inclusive),
						Detail:       bookingDetail,
						PaidCurrency: paidCurrency,
						PaidAmount:   paidAmount,
						Guests:       guests,
					}
				}
			}

		*/
	}
	//=======

	/*
		bookingDetailsRequest := m.NewBookingDetailsRequestMulti()

		bookingDetailsRequest.BookingIds = append(bookingDetailsRequest.BookingIds, request.BookingId)

		bookingDetailsResponse := m.ListBookingsDetailsMulti(bookingDetailsRequest)

		if len(bookingDetailsResponse.Bookings) > 0 {

			booking := bookingDetailsResponse.Bookings[0]
			detail, _ := json.Marshal(booking)
			paidCurrency := ""
			paidAmount := float32(0)
			if booking.PaymentRateInclusive != nil {
				paidCurrency = booking.PaymentRateInclusive.Currency
				paidAmount = booking.PaymentRateInclusive.Amount
			}
			guests := []*models.Guest{}
			if booking.Guests != nil && len(booking.Guests) > 0 {
				for _, guest := range booking.Guests {
					guests = append(guests, &models.Guest{
						Primary:           guest.Primary,
						Title:             guest.Title,
						FirstName:         guest.FirstName,
						LastName:          guest.LastName,
						CountryOfPassport: guest.CountryOfPassport,
					})
				}
			}
			return &models.BookingInfoResponse{
				BookingUrl:          booking.SelfServiceURL,
				BookingId:           booking.BookingId,
				Status:              booking.Status,
				Country:             booking.Country,
				City:                booking.City,
				Hotel:               booking.Hotel,
				CheckIn:             booking.CheckInDate,
				CheckOut:            booking.CheckOutDate,
				RoomType:            booking.RoomType,
				RoomsNo:             booking.RoomsBooked,
				RatePlan:            booking.TotalRateUSD.RatePlan,
				Currency:            paidCurrency, //"USD",
				RateType:            booking.TotalRateUSD.RateType,
				NetAmount:           roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Exclusive),
				Tax:                 roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Tax),
				Fee:                 roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Fees),
				TotalAmount:         paidAmount, //roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Inclusive),
				Detail:              string(detail),
				PaidCurrency:        paidCurrency,
				PaidAmount:          paidAmount,
				Guests:              guests,
				BookNowPayLaterDate: booking.BookNowPayLaterDate,
			}
		} else {
			//fetch from local repository
			supplierBooking := m.RepositoryFactory.CreateSupplierBookingRepository().GetByReference(6, request.BookingId)
			if supplierBooking != nil {
				bookingDetail := supplierBooking.Detail

				booking := &BookingDetailsItem{}
				err := json.Unmarshal([]byte(bookingDetail), booking)
				if err == nil {
					paidCurrency := ""
					paidAmount := float32(0)
					if booking.PaymentRateInclusive != nil {
						paidCurrency = booking.PaymentRateInclusive.Currency
						paidAmount = booking.PaymentRateInclusive.Amount
					}
					guests := []*models.Guest{}
					if booking.Guests != nil && len(booking.Guests) > 0 {
						for _, guest := range booking.Guests {
							guests = append(guests, &models.Guest{
								Primary:           guest.Primary,
								Title:             guest.Title,
								FirstName:         guest.FirstName,
								LastName:          guest.LastName,
								CountryOfPassport: guest.CountryOfPassport,
							})
						}
					}
					return &models.BookingInfoResponse{
						BookingUrl:   booking.SelfServiceURL,
						BookingId:    booking.BookingId,
						Status:       booking.Status,
						Country:      booking.Country,
						City:         booking.City,
						Hotel:        booking.Hotel,
						CheckIn:      booking.CheckInDate,
						CheckOut:     booking.CheckOutDate,
						RoomType:     booking.RoomType,
						RoomsNo:      booking.RoomsBooked,
						RatePlan:     booking.TotalRateUSD.RatePlan,
						Currency:     paidCurrency, //"USD",
						RateType:     booking.TotalRateUSD.RateType,
						NetAmount:    roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Exclusive),
						Tax:          roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Tax),
						Fee:          roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Fees),
						TotalAmount:  paidAmount, //roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Inclusive),
						Detail:       bookingDetail,
						PaidCurrency: paidCurrency,
						PaidAmount:   paidAmount,
						Guests:       guests,
					}
				}
			}
		}

			>>>>>>> release_20230421

	*/

	return &models.BookingInfoResponse{HotelPhoneNumber: ""}
}

func (m *AgodaClient) NewBookingListRequest() *BookingListRequest {

	bookingListRequest := &BookingListRequest{
		DateRange: &BookingListDateRange{},
	}

	return bookingListRequest
}

func (m *AgodaClient) ListBookingReport(request *models.BookingReportRequest) *models.BookingReportResponse {

	bookingListRequest := m.NewBookingListRequest()

	mapping_hbe_bookinglistrequest(request, bookingListRequest)

	response := m.SendBookingList(bookingListRequest)
	//time.Sleep(time.Second)

	bookingDetailsResponses := []*BookingDetailsResponseMulti{}

	var listBookingsDetailsMultiTry = func(req *BookingDetailsRequestMulti) *BookingDetailsResponseMulti {

		for i := 0; i < 3; i++ {

			var res = m.ListBookingsDetailsMulti(req)

			if res != nil {
				return res
			}

			time.Sleep(time.Millisecond * 500)
		}

		return nil
	}

	bookingDetailsRequest := m.NewBookingDetailsRequestMulti()
	//fmt.Printf("bookings = %d\n", len(response.Bookings))
	idx := 0
	for _, item := range response.Bookings {
		idx++
		bookingDetailsRequest.BookingIds = append(bookingDetailsRequest.BookingIds, item.Id)
		if idx >= 5 {
			idx = 0
			bookingDetailsResponses = append(bookingDetailsResponses, listBookingsDetailsMultiTry(bookingDetailsRequest))
			//time.Sleep(time.Second)
			bookingDetailsRequest = m.NewBookingDetailsRequestMulti()
		}
	}

	if idx > 0 {
		bookingDetailsResponses = append(bookingDetailsResponses, listBookingsDetailsMultiTry(bookingDetailsRequest))
	}

	bookingDetailsResponse := &BookingDetailsResponseMulti{}
	for _, item := range bookingDetailsResponses {
		if item != nil && item.Bookings != nil && len(item.Bookings) > 0 {
			for _, bookingItem := range item.Bookings {
				bookingDetailsResponse.Bookings = append(bookingDetailsResponse.Bookings, bookingItem)
			}
		}
	}

	hbeResponse := &models.BookingReportResponse{}

	mapping_bookinglistresponse_hbe(response, bookingDetailsResponse, hbeResponse)

	return hbeResponse
}

func (m *AgodaClient) SendBookingList(request *BookingListRequest) *BookingListResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	//httpClient := roomresutils.NewIntegrationHttp("https://affiliateapisecure.agoda.com/xmlpartner/xmlbookservice/booklist_v2", m.CreateHttpHeaders())
	httpClient := roomresutils.NewIntegrationHttp(m.BookingReportEndpoint, m.CreateHttpHeaders())

	requestData, err := json.Marshal(request)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "BookingListRequest - serialization", fmt.Sprintf("%v", request))
		logScope.LogEvent(roomresutils.EventTypeError, "BookingListRequest - serialization", err.Error())
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "BookingListRequest - request data", fmt.Sprintf("%s", requestData))
	}

	responseData, errResponse := httpClient.Send(requestData)

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "BookingListRequest - response data", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "BookingListRequest - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "BookingListRequest - response", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(roomresutils.EventTypeError, "BookingListRequest - error", errResponse.Error())
	}

	var bookingListResponse *BookingListResponse

	errResponse = json.Unmarshal(responseData, &bookingListResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "BookingListRequest - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "BookingListRequest - response", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(roomresutils.EventTypeError, "BookingListRequest - unmarshal error", errResponse.Error())
	}

	return bookingListResponse
}

func (m *AgodaClient) NewBookingDetailsRequestMulti() *BookingDetailsRequestMulti {

	bookingDetailsRequest := &BookingDetailsRequestMulti{
		BookingIds: []int{},
	}

	return bookingDetailsRequest
}

func (m *AgodaClient) ListBookingsDetailsMulti(request *BookingDetailsRequestMulti) *BookingDetailsResponseMulti {

	//fmt.Println("ListBookingsDetailsMulti", request)
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.BookingDetailsEndpoint, m.CreateHttpHeaders())

	requestData, err := json.Marshal(request)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "BookingDetailsMulti - serialization", fmt.Sprintf("%v", request))
		logScope.LogEvent(roomresutils.EventTypeError, "BookingDetailsMulti - serialization", err.Error())
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "BookingDetailsMulti - request data", fmt.Sprintf("%s", requestData))
	}

	responseData, errResponse := httpClient.Send(requestData)

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "BookingDetailsMulti - response data", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "BookingDetailsMulti - request", fmt.Sprintf("%v", request))
		logScope.LogEvent(roomresutils.EventTypeError, "BookingDetailsMulti - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "BookingDetailsMulti - request", errResponse.Error())
	}

	var bookingDetailsResponse *BookingDetailsResponseMulti

	errResponse = json.Unmarshal(responseData, &bookingDetailsResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "BookingDetailsMulti - deserialization", fmt.Sprintf("%v", bookingDetailsResponse))
		logScope.LogEvent(roomresutils.EventTypeError, "BookingDetailsMulti - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "BookingDetailsMulti - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(roomresutils.EventTypeError, "BookingDetailsMulti - deserialization", errResponse.Error())

		return nil
	}

	return bookingDetailsResponse
}

func (m *AgodaClient) Init() {

}
