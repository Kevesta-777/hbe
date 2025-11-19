package derby

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"time"

	"roomres/repository"

	roomresutils "roomres/utils"

	"github.com/go-errors/errors"
)

type DerbyClient struct {
	Settings              *DerbySettings
	CommissionProvider    models.ICommissionProvider
	RepositoryFactory     *repository.RepositoryFactory
	ProviderlogRepository repository.IProviderlogRepository
	Log                   roomresutils.ILog
}

type DerbySettings struct {
	DistributorId string `json:"DistributorId"`
	SupplierId    string `json:"SupplierId"`
	Version       string `json:"Version"`
	Token         string `json:"Token"`

	HotelsPerBatch  int `json:"HotelsPerBatch"`
	NumberOfThreads int `json:"NumberOfThreads"`
	SmartTimeout    int `json:"SmartTimeout"`

	SearchEndPoint         string `json:"SearchEndPoint"`
	SetupEndPoint          string `json:"SetupEndPoint"`
	SearchMultipleEndPoint string `json:"SearchMultipleEndPoint"`
	PreBookingEndPoint     string `json:"PreBookEndPoint"`
	BookingEndPoint        string `json:"BookingConfirmationEndPoint"`
	BookingCancelEndPoint  string `json:"BookingCancellationEndPoint"`
	BookingDetailsEndPoint string `json:"BookingDetailsEndPoint"`
	HotelDetailEndPoint    string `json:"HotelDetailEndPoint"`
	BookingReportEndPoint  string `json:"BookingReportEndPoint"`

	CreditCardInfo *models.CreditCardInfo `json:"CreditCard"`
}

func NewHotelBookingProvider(hotelProviderSettings *models.HotelProviderSettings, log roomresutils.ILog) *DerbyClient {

	derbySettings := &DerbySettings{}

	err := json.Unmarshal([]byte(hotelProviderSettings.Metadata), &derbySettings)
	if err != nil {
		fmt.Printf("Error : derbySettings : %s, %s", err, hotelProviderSettings.Metadata)
	}

	//fmt.Printf("%s \n  %v \n", hotelProviderSettings.Metadata, derbySettings)

	derbyClient := &DerbyClient{
		Settings:              derbySettings,
		CommissionProvider:    hotelProviderSettings.CommissionProvider,
		RepositoryFactory:     hotelProviderSettings.RepositoryFactory,
		ProviderlogRepository: hotelProviderSettings.RepositoryFactory.CreateProviderlogRepository(),

		Log: log,
	}

	return derbyClient
}

func NewHotelBookingProviderByDbProfile(settingStr string, log roomresutils.ILog) *DerbyClient {
	derbySettings := &DerbySettings{}
	json.Unmarshal([]byte(settingStr), &derbySettings)

	derbyClient := &DerbyClient{
		Settings: derbySettings,

		Log: log,
	}

	return derbyClient
}

func (m *DerbyClient) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Bearer " + m.Settings.Token,
	}
}

func (m *DerbyClient) GetProviderName() string {
	return "Derby"
}

func (m *DerbyClient) SearchRequest(hotelSearchRequest *models.HotelSearchRequest) *models.HotelSearchResponse {
	//check if this request can be executed by multiple api(derby shopping api)
	// conditions
	// 1. checkin/checkout within 90days in future
	// 2. stay days within 10 days
	// 3. adultCount <= 2
	if !hotelSearchRequest.Details {
		checkIn, _ := time.Parse("2006-01-02", hotelSearchRequest.CheckIn)
		checkOut, _ := time.Parse("2006-01-02", hotelSearchRequest.CheckOut)
		afterNightyDay := time.Now().Add(time.Hour * 24 * time.Duration(90))
		stay, _ := roomresutils.CalculateLos(hotelSearchRequest.CheckIn, hotelSearchRequest.CheckOut)
		if stay <= 10 && checkIn.Before(afterNightyDay) && checkOut.Before(afterNightyDay) {
			adultsIsAvail := true

			for _, roomRequest := range hotelSearchRequest.RequestedRooms {
				if roomRequest.Adults > 2 {
					adultsIsAvail = false
					break
				}
			}

			if adultsIsAvail {
				return m.SearchMultipleRequest(hotelSearchRequest)
			}
		}
	}

	hotelSearchResponse := &models.HotelSearchResponse{}

	requests := mapping_hbe_to_searchrequest(hotelSearchRequest)
	hotelIds := getHotelIds(hotelSearchRequest)
	for _, request := range requests {
		request.Header = &Header{
			DistributorId: m.Settings.DistributorId,
			SupplierId:    m.Settings.SupplierId,
			Version:       m.Settings.Version,
			Token:         m.Settings.Token,
		}

		//fmt.Printf("request = %+v\n", request)
	}

	responses := m.SendSearchRequests(requests)

	var hotelInfos []*HotelDetailResponse

	if hotelSearchRequest.Details || len(hotelSearchRequest.SpecificRoomRefs) > 0 {

		hotelInfos = m.SendHotelDetailRequests(hotelIds)
	}

	mapping_searchresponse_to_hbe(
		m.CommissionProvider,
		m.RepositoryFactory,
		responses,
		hotelSearchRequest,
		hotelSearchResponse,
		hotelInfos,
		m.Settings,
	)

	return hotelSearchResponse
}

func (m *DerbyClient) SearchMultipleRequest(hotelSearchRequest *models.HotelSearchRequest) *models.HotelSearchResponse {
	fmt.Printf("[DERBY] ********** Called SearchMultipleRequest ***********\n")
	hotelSearchResponse := &models.HotelSearchResponse{}
	requests := mapping_hbe_to_searchmultirequest(hotelSearchRequest, m.Settings.SupplierId)
	//hotelIds := getHotelIds(hotelSearchRequest)
	for _, request := range requests {
		request.Header = &Header{
			DistributorId: m.Settings.DistributorId,
			Version:       m.Settings.Version,
			Token:         m.Settings.Token,
		}
	}

	responses := m.SendSearchMultipleRequests(requests)
	//hotelInfos := m.SendHotelDetailRequests(hotelIds)
	var hotelInfos []*HotelDetailResponse

	mapping_searchmultipleresponse_to_hbe(
		m.CommissionProvider,
		m.RepositoryFactory,
		responses,
		hotelSearchRequest,
		hotelSearchResponse,
		hotelInfos,
		m.Settings,
	)

	return hotelSearchResponse
}

func (m *DerbyClient) MakeBooking(hbeBookingRequest *models.BookingRequest) *models.BookingResponse {
	//prebooking first
	preBookRequest := &PreBookingRequest{}
	bookingErrorRepository := m.RepositoryFactory.CreateBookingErrorRepository()

	preBookRequest.Header = &Header{
		DistributorId: m.Settings.DistributorId,
		SupplierId:    m.Settings.SupplierId,
		Version:       m.Settings.Version,
		Token:         m.Settings.Token,
	}

	makePreBookingRequest(hbeBookingRequest, preBookRequest)

	preBookResponse := m.SendPreBookRequest(preBookRequest, hbeBookingRequest.InternalRef)
	hbeBookingResponse := &models.BookingResponse{}

	if preBookResponse.Error != nil {
		errorBytes, _ := json.Marshal(preBookResponse.Error)
		bookingErrorRepository.Create(&repository.BookingError{
			BookingId:       roomresutils.ConvertStringToInt(hbeBookingRequest.InternalRef),
			ResponseMessage: string(errorBytes),
			CreatedAt:       time.Now().UTC(),
		})

		mapping_bookingerror_to_hbe(preBookResponse.Error, hbeBookingResponse)
		hbeBookingResponse.BookingLog = roomresutils.GenerateProviderBookingGenericJsonFromObject(preBookResponse)
		return hbeBookingResponse
	}

	bookRequest := makeBookingRequest(preBookRequest, preBookResponse)

	bookResponse := m.SendBookRequest(bookRequest, hbeBookingRequest.InternalRef)

	if bookResponse.Error != nil {
		errorBytes, _ := json.Marshal(bookResponse.Error)
		bookingErrorRepository.Create(&repository.BookingError{
			BookingId:       roomresutils.ConvertStringToInt(hbeBookingRequest.InternalRef),
			ResponseMessage: string(errorBytes),
			CreatedAt:       time.Now().UTC(),
		})
	} else {
		bookingErrorRepository.Create(&repository.BookingError{
			BookingId:       roomresutils.ConvertStringToInt(hbeBookingRequest.InternalRef),
			ResponseMessage: string(bookResponse.ResponseString),
			CreatedAt:       time.Now().UTC(),
		})
	}

	mapping_bookresponse_to_hbe(bookResponse, hbeBookingRequest, hbeBookingResponse)
	hbeBookingResponse.BookingLog = roomresutils.GenerateProviderBookingGenericJsonFromObject(bookResponse)

	return hbeBookingResponse
}

func (m *DerbyClient) SendSearchRequest(searchRequest *SearchRequest) (*SearchResponse, error) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	//fmt.Printf("Called SendSearchRequest = %+v\n", searchRequest)

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.SearchEndPoint, m.CreateHttpHeaders())

	requestData, _ := json.Marshal(searchRequest)
	//fmt.Printf("requestData = %s\n", requestData)

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendSearchRequest - request data", fmt.Sprintf("%s", string(requestData)))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          requestData,
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - request", fmt.Sprintf("%s", string(requestData)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - error", httpResponse.Err.Error())

		return nil, httpResponse.Err
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendSearchRequest - response data", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
	}

	//fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	searchResponse := &SearchResponse{}

	errResponse := json.Unmarshal(httpResponse.ResponseBody, searchResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - request", fmt.Sprintf("%s", string(requestData)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - json.Unmarshal", errResponse.Error())

		return nil, errResponse
	}

	return searchResponse, nil
}

func (m *DerbyClient) SendSearchMultipleRequest(searchRequest *SearchMultipleRequest) (*SearchMultipleResponse, error) {
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.SearchMultipleEndPoint, m.CreateHttpHeaders())

	requestData, _ := json.Marshal(searchRequest)
	logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendSearchMultipleRequest - request data", fmt.Sprintf("%s", string(requestData)))

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          requestData,
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchMultipleRequest - request", fmt.Sprintf("%s", string(requestData)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchMultipleRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchMultipleRequest - error", httpResponse.Err.Error())
		return nil, httpResponse.Err
	}
	logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendSearchMultipleRequest - response data", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))

	searchResponse := &SearchMultipleResponse{}

	errResponse := json.Unmarshal(httpResponse.ResponseBody, searchResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchMultipleRequest - request", fmt.Sprintf("%s", string(requestData)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchMultipleRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchMultipleRequest - json.Unmarshal", errResponse.Error())
		return nil, errResponse
	}

	return searchResponse, nil
}

func (m *DerbyClient) SendPreBookRequest(preBookingRequest *PreBookingRequest, internalRef string) *PreBookResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})
	bookingErrorRepository := m.RepositoryFactory.CreateBookingErrorRepository()

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.PreBookingEndPoint, m.CreateHttpHeaders())

	requestData, _ := json.Marshal(preBookingRequest)

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendPreBookingRequest - request data", fmt.Sprintf("%s", string(requestData)))
	}

	m.ProviderlogRepository.CreateLogRecord(DerbyProviderId, repository.ProviderLogType_PriceCheckRequest, internalRef, string(requestData))

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          requestData,
		})

	m.ProviderlogRepository.CreateLogRecord(DerbyProviderId, repository.ProviderLogType_PriceCheckResponse, internalRef, string(httpResponse.ResponseBody))

	if httpResponse.Err != nil {
		//fmt.Printf("Error:%+v\n", httpResponse.Err)

		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendPreBookingRequest - request", fmt.Sprintf("%s", string(requestData)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendPreBookingRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendPreBookingRequest - error", httpResponse.Err.Error())
		bookingErrorRepository.Create(&repository.BookingError{
			BookingId:       roomresutils.ConvertStringToInt(internalRef),
			ResponseMessage: MakeBookingErrorMessage("HttpErrorResponse[SendPreBookingRequest]", httpResponse.Err.Error()),
			CreatedAt:       time.Now().UTC(),
		})
		return nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendPreBookingRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	//fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	response := &PreBookResponse{}

	errResponse := json.Unmarshal(httpResponse.ResponseBody, response)
	response.RequestString = fmt.Sprintf("%s", requestData)
	response.ResponseString = fmt.Sprintf("%s", httpResponse.ResponseBody)

	if errResponse != nil {
		//fmt.Printf("error = %+v\n", errResponse)

		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendPreBookingRequest - request", fmt.Sprintf("%s", string(requestData)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendPreBookingRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendPreBookingRequest - json.Unmarshal", errResponse.Error())
		bookingErrorRepository.Create(&repository.BookingError{
			BookingId:       roomresutils.ConvertStringToInt(internalRef),
			ResponseMessage: MakeBookingErrorMessage("DeserializationError[SendPreBookingRequest]", errResponse.Error()),
			CreatedAt:       time.Now().UTC(),
		})

		return nil
	}

	if response.BookingToken == "" {
		errResult := &ErrorResponse{}
		json.Unmarshal(httpResponse.ResponseBody, errResult)
		if errResponse != nil {
			//fmt.Printf("error = %+v\n", errResponse)

			logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendPreBookingRequest - request", fmt.Sprintf("%s", string(requestData)))
			logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendPreBookingRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
			logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendPreBookingRequest - response.BookingToken", errResponse.Error())
			bookingErrorRepository.Create(&repository.BookingError{
				BookingId:       roomresutils.ConvertStringToInt(internalRef),
				ResponseMessage: MakeBookingErrorMessage("DeserializationError[SendPreBookingRequest - BookingToken]", errResponse.Error()),
				CreatedAt:       time.Now().UTC(),
			})

			return nil
		} else {
			response.Error = errResult
		}
	}

	return response
}

func (m *DerbyClient) SendBookRequest(bookingRequest *BookingRequest, internalRef string) *BookResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})
	bookingErrorRepository := m.RepositoryFactory.CreateBookingErrorRepository()

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BookingEndPoint, m.CreateHttpHeaders())

	requestData, _ := json.Marshal(bookingRequest)

	logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendBookingConfirmRequest - request", string(requestData))

	m.ProviderlogRepository.CreateLogRecord(DerbyProviderId, repository.ProviderLogType_BookingMakeRequest, internalRef, string(requestData))

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          requestData,
		})

	m.ProviderlogRepository.CreateLogRecord(DerbyProviderId, repository.ProviderLogType_BookingMakeResponse, internalRef, string(httpResponse.ResponseBody))

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingConfirmRequest - request", fmt.Sprintf("%s", string(requestData)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingConfirmRequest - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingConfirmRequest - error", fmt.Sprintf("%s", httpResponse.Err.Error()))
		bookingErrorRepository.Create(&repository.BookingError{
			BookingId:       roomresutils.ConvertStringToInt(internalRef),
			ResponseMessage: MakeBookingErrorMessage("HttpErrorResponse[SendBookingConfirmRequest]", httpResponse.Err.Error()),
			CreatedAt:       time.Now().UTC(),
		})

		return nil
	}

	logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendBookingConfirmRequest - response", string(httpResponse.ResponseBody))

	response := &BookResponse{}

	errResponse := json.Unmarshal(httpResponse.ResponseBody, response)
	response.RequestString = fmt.Sprintf("%s", string(requestData))
	response.ResponseString = fmt.Sprintf("%s", httpResponse.ResponseBody)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingConfirmRequest - request", fmt.Sprintf("%s", string(requestData)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingConfirmRequest - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingConfirmRequest - json.Unmarshal", fmt.Sprintf("%s", errResponse.Error()))
		bookingErrorRepository.Create(&repository.BookingError{
			BookingId:       roomresutils.ConvertStringToInt(internalRef),
			ResponseMessage: MakeBookingErrorMessage("DeserializationError[SendBookingConfirmRequest]", errResponse.Error()),
			CreatedAt:       time.Now().UTC(),
		})

		return nil
	}

	return response
}

func (m *DerbyClient) CancelBooking(bookingCancelRequest *models.BookingCancelRequest) *models.BookingCancelResponse {

	cancelRequest := &CancelBookRequest{}
	cancelRequest.Header = &Header{
		DistributorId: m.Settings.DistributorId,
		SupplierId:    m.Settings.SupplierId,
		Version:       m.Settings.Version,
		Token:         m.Settings.Token,
	}

	fmt.Printf("Derby CancelBooking %s %s\n", bookingCancelRequest.Ref, bookingCancelRequest.InternalRef)
	bookingRepository := m.RepositoryFactory.CreateBookingRepository()
	booking := bookingRepository.Get(ConvertStringToInt(bookingCancelRequest.InternalRef))
	if booking == nil {
		return &models.BookingCancelResponse{
			Status: "Failed",
		}
	}
	fmt.Printf("Derby CancelBooking Request %s \n", booking.SupplierRef)

	/*providerBookingRef := ""

	if strings.Index(booking.ProviderBookingRef, "SE") == 0 {

		providerBookingRef = booking.ProviderBookingRef[2:]
	}*/

	cancelRequest.ReservationIds = &ReservationIds{
		DistributorResId: booking.SupplierRef,
		//SupplierResId:    providerBookingRef,
		//DerbyResId: "GJ7020505JOMFM",
		// DerbyResId:       booking.InternalRef,
	}

	cancelResponse := m.SendCancelRequest(cancelRequest, bookingCancelRequest.InternalRef)

	hbeCancelResponse := &models.BookingCancelResponse{}

	mapping_cancelresponse_to_hbe(cancelResponse, bookingCancelRequest, hbeCancelResponse)

	return hbeCancelResponse
}

func (m *DerbyClient) GetHotelInformation(hotelId string) (*HotelDetailResponse, error) {
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	url := m.Settings.HotelDetailEndPoint + "/" + m.Settings.SupplierId + "/" + hotelId
	httpClient := roomresutils.NewIntegrationHttp(url, m.CreateHttpHeaders())

	var urlParameters string

	urlParameters = fmt.Sprintf("?distributorId=%s", m.Settings.DistributorId)
	logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetHotelInformation - request", urlParameters)

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetHotelInformation - request", urlParameters)
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetHotelInformation - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetHotelInformation - error", fmt.Sprintf("%s", httpResponse.Err.Error()))
		return nil, httpResponse.Err
	}
	logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetHotelInformation - response", fmt.Sprintf("%s", httpResponse.ResponseBody))

	//fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	response := &HotelDetailResponse{}

	errResponse := json.Unmarshal(httpResponse.ResponseBody, response)

	//fmt.Printf("Derby HOtelDetails Response = %s\n", string(httpResponse.ResponseBody))

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetHotelInformation - request", urlParameters)
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetHotelInformation - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetHotelInformation - unmarshal", fmt.Sprintf("%s", errResponse.Error()))
		return nil, errResponse
	}

	return response, nil
}

func (m *DerbyClient) Init() {

}

func (m *DerbyClient) SendCancelRequest(bookingCancelRequest *CancelBookRequest, internalRef string) *BookingCancelResponse {
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BookingCancelEndPoint, m.CreateHttpHeaders())

	requestData, _ := json.Marshal(bookingCancelRequest)
	logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendCancelRequest - request", fmt.Sprintf("%s", string(requestData)))
	//fmt.Printf("requestData = %s\n", requestData)

	m.ProviderlogRepository.CreateLogRecord(DerbyProviderId, repository.ProviderLogType_BookingCancelRequest, internalRef, string(requestData))

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          requestData,
		})

	m.ProviderlogRepository.CreateLogRecord(DerbyProviderId, repository.ProviderLogType_BookingCancelResponse, internalRef, string(httpResponse.ResponseBody))

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCancelRequest - request", fmt.Sprintf("%s", string(requestData)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCancelRequest - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCancelRequest - error", fmt.Sprintf("%s", httpResponse.Err.Error()))

		return nil
	}

	logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendCancelRequest - response", string(httpResponse.ResponseBody))

	response := &BookingCancelResponse{}

	errResponse := json.Unmarshal(httpResponse.ResponseBody, response)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCancelRequest - request", fmt.Sprintf("%s", string(requestData)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCancelRequest - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCancelRequest - unmarshal", fmt.Sprintf("%s", errResponse.Error()))

		return nil
	}

	return response
}

//local functions
func (m *DerbyClient) SendSearchRequests(searchRequests []*SearchRequest) []*SearchResponse {

	closableChannel := NewClosableChannel()

	var responses []*SearchResponse

	var i int = 0
	var maxBatches int = m.Settings.NumberOfThreads

	if len(searchRequests) < maxBatches {
		maxBatches = len(searchRequests)
	}
	for i < maxBatches {
		go m.SendSearchRequestChannel(closableChannel, searchRequests[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = m.Settings.SmartTimeout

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
			go m.SendSearchRequestChannel(closableChannel, searchRequests[i])
			i++
		}
	}

	return responses
}

//local functions
func (m *DerbyClient) SendSearchMultipleRequests(searchRequests []*SearchMultipleRequest) []*SearchMultipleResponse {
	//fmt.Printf("SendSearchRequests = %d\n", len(searchRequests))
	closableChannel := NewClosableChannel()

	var responses []*SearchMultipleResponse

	var i int = 0
	var maxBatches int = m.Settings.NumberOfThreads

	if len(searchRequests) < maxBatches {
		maxBatches = len(searchRequests)
	}
	for i < maxBatches {
		go m.SendSearchMultipleRequestChannel(closableChannel, searchRequests[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = m.Settings.SmartTimeout

	for len(responses) < len(searchRequests) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			responses = append(responses, response.(*SearchMultipleResponse))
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
			go m.SendSearchMultipleRequestChannel(closableChannel, searchRequests[i])
			i++
		}
	}

	return responses
}

func (m *DerbyClient) SendHotelDetailRequests(hotelIds []string) []*HotelDetailResponse {
	closableChannel := NewClosableChannel()

	var responses []*HotelDetailResponse

	var i int = 0
	var maxBatches int = m.Settings.NumberOfThreads

	if len(hotelIds) < maxBatches {
		maxBatches = len(hotelIds)
	}
	for i < maxBatches {
		go m.SendHotelDetailRequestChannel(closableChannel, hotelIds[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = m.Settings.SmartTimeout

	for len(responses) < len(hotelIds) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			responses = append(responses, response.(*HotelDetailResponse))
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

		if i < len(hotelIds) {
			go m.SendHotelDetailRequestChannel(closableChannel, hotelIds[i])
			i++
		}
	}

	return responses
}

func (m *DerbyClient) SendSearchRequestChannel(closableChannel *ClosableChannel, searchRequest *SearchRequest) {

	defer func() {
		if err := recover(); err != nil {
			m.Log.LogEvent(roomresutils.EventTypeError,
				m.GetProviderName()+" SendSearchRequestChannel ",
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	searchResponse, _ := m.SendSearchRequest(searchRequest)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- searchResponse
	})
}

func (m *DerbyClient) SendSearchMultipleRequestChannel(closableChannel *ClosableChannel, searchRequest *SearchMultipleRequest) {

	defer func() {
		if err := recover(); err != nil {
			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	searchResponse, _ := m.SendSearchMultipleRequest(searchRequest)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- searchResponse
	})
}

func (m *DerbyClient) SendHotelDetailRequestChannel(closableChannel *ClosableChannel, hotelId string) {

	defer func() {
		if err := recover(); err != nil {
			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	response, _ := m.GetHotelInformation(hotelId)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- response
	})
}

// func (m *DerbyClient) SendBookRequests(bookingRequests []*BookingRequest) []*BookResponse {

// 	closableChannel := NewClosableChannel()

// 	var responses []*BookResponse

// 	var i int = 0
// 	var maxBatches int = m.Settings.NumberOfThreads

// 	if len(bookingRequests) < maxBatches {
// 		maxBatches = len(bookingRequests)
// 	}

// 	for i < maxBatches {
// 		go m.SendBookingRequestChannel(closableChannel, bookingRequests[i])
// 		i++
// 	}

// 	var totalTime time.Duration

// 	var smartTimeout int = m.Settings.SmartTimeout

// 	for len(responses) < len(bookingRequests) {

// 		remaining := float64(smartTimeout) - totalTime.Seconds()
// 		time1 := time.Now()

// 		select {
// 		case response := <-closableChannel.Channel:
// 			responses = append(responses, response.(*BookResponse))
// 		case <-time.After(time.Duration(float64(time.Second) * remaining)):
// 			break
// 		}

// 		time2 := time.Now()
// 		duration := time2.Sub(time1)

// 		totalTime = time.Duration(float64(time.Second) * (totalTime.Seconds() + duration.Seconds()))

// 		if totalTime.Seconds() >= float64(smartTimeout) {
// 			closableChannel.Close()
// 			break
// 		}

// 		if i < len(bookingRequests) {
// 			go m.SendBookingRequestChannel(closableChannel, bookingRequests[i])
// 			i++
// 		}
// 	}

// 	return responses
// }

// func (m *DerbyClient) SendBookingRequestChannel(closableChannel *ClosableChannel, bookingRequest *BookingRequest) {

// 	//("SendSearchRequestChannel : %+v, %+v\n", closableChannel, searchRequest)

// 	defer func() {
// 		if err := recover(); err != nil {

// 			// m.Log.LogEvent(roomresutils.EventTypeError,
// 			// 	"RESTEL SendSearchRequest ",
// 			// 	fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
// 			// )

// 			closableChannel.Execute(func(channel chan interface{}) {
// 				channel <- nil
// 			})
// 		}
// 	}()

// 	response := m.SendBookRequest(bookingRequest)

// 	closableChannel.Execute(func(channel chan interface{}) {
// 		channel <- response
// 	})
// }

func (m *DerbyClient) SetupHotel(hotelIds []string) error {
	fmt.Printf("hotelIds = %s\n", hotelIds)
	fmt.Printf("url = %s\n", m.Settings.SetupEndPoint)
	fmt.Printf("headers = %v\n", m.CreateHttpHeaders())
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.SetupEndPoint, m.CreateHttpHeaders())

	hotels := []*HotelSetup{}
	for _, hotelId := range hotelIds {
		hotels = append(hotels, &HotelSetup{
			SupplierId: m.Settings.SupplierId,
			HotelId:    hotelId,
			Status:     "Actived",
		})
	}
	requestData, _ := json.Marshal(&SetupRequest{
		Header: &Header{
			DistributorId: m.Settings.DistributorId,
			Version:       m.Settings.Version,
			Token:         m.Settings.Token,
		},
		Hotels: hotels,
	})

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          requestData,
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return nil
	}

	fmt.Printf("Setup request = %s\n", string(requestData))

	fmt.Printf("Setup response = %s\n", string(httpResponse.ResponseBody))

	return nil
}

func (m *DerbyClient) ListBookingReport(request *models.BookingReportRequest) *models.BookingReportResponse {
	requests := mapping_hbe_to_bookingreportrequest(request)
	for _, request := range requests {
		request.Header = &Header{
			DistributorId: m.Settings.DistributorId,
			SupplierId:    m.Settings.SupplierId,
			Version:       m.Settings.Version,
			Token:         m.Settings.Token,
		}
	}

	responses := m.SendBookingReportRequests(requests)

	bookingReportResponse := &models.BookingReportResponse{}

	mapping_bookingreport_to_hbe(
		responses,
		request,
		bookingReportResponse,
	)

	return bookingReportResponse
}

//local functions
func (m *DerbyClient) SendBookingReportRequests(requests []*BookingReportRequest) []*BookingReportResponse {

	closableChannel := NewClosableChannel()

	var responses []*BookingReportResponse

	var i int = 0
	var maxBatches int = m.Settings.NumberOfThreads

	if len(requests) < maxBatches {
		maxBatches = len(requests)
	}
	for i < maxBatches {
		go m.SendBookingReportRequestChannel(closableChannel, requests[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = m.Settings.SmartTimeout

	for len(responses) < len(requests) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			if response == nil {
				responses = append(responses, nil)
			} else {
				responses = append(responses, response.(*BookingReportResponse))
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
			go m.SendBookingReportRequestChannel(closableChannel, requests[i])
			i++
		}
	}

	return responses
}

func (m *DerbyClient) SendBookingReportRequestChannel(closableChannel *ClosableChannel, bookingReportRequest *BookingReportRequest) {

	defer func() {
		if err := recover(); err != nil {
			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	bookingReportResponse, _ := m.SendBookingReportRequest(bookingReportRequest)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- bookingReportResponse
	})
}

func (m *DerbyClient) SendBookingReportRequest(bookingReportRequest *BookingReportRequest) (*BookingReportResponse, error) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	fmt.Printf("Called SendBookingReportRequest = %+v\n", bookingReportRequest)

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BookingReportEndPoint, m.CreateHttpHeaders())

	requestData, _ := json.Marshal(bookingReportRequest)
	fmt.Printf("requestData = %s\n", requestData)

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendBookingReportRequest - request data", fmt.Sprintf("%s", string(requestData)))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          requestData,
		})

	if httpResponse.Err != nil {
		//fmt.Printf("Error:%+v\n", httpResponse.Err)

		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingReportRequest - request", fmt.Sprintf("%s", string(requestData)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingReportRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingReportRequest - error", httpResponse.Err.Error())

		return nil, httpResponse.Err
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendBookingReportRequest - response data", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
	}

	bookingReportResponse := &BookingReportResponse{}

	errResponse := json.Unmarshal(httpResponse.ResponseBody, bookingReportResponse)

	if errResponse != nil {
		//fmt.Printf("error = %+v\n", errResponse)

		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingReportRequest - request", fmt.Sprintf("%s", string(requestData)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingReportRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingReportRequest - json.Unmarshal", errResponse.Error())

		return nil, errResponse
	}

	return bookingReportResponse, nil
}

func (m *DerbyClient) GetBookingInfo(request *models.BookingInfoRequest) *models.BookingInfoResponse {

	bookingDetailRequest := mapping_hbe_to_bookingdetailrequest(request)
	bookingDetailRequest.Header = &Header{
		DistributorId: m.Settings.DistributorId,
		SupplierId:    m.Settings.SupplierId,
		Version:       m.Settings.Version,
		Token:         m.Settings.Token,
	}

	bookingInfoResponse := &models.BookingInfoResponse{}
	response, err := m.SendBookingDetailRequest(bookingDetailRequest)
	if err != nil {
		fmt.Printf("Error = %s", err.Error())
		return bookingInfoResponse
	}

	mapping_bookingdetail_to_hbe(
		response,
		request,
		bookingInfoResponse,
	)

	return bookingInfoResponse
}

func (m *DerbyClient) SendBookingDetailRequest(bookingDetailRequest *BookingDetailRequest) (*BookingReportResponse, error) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	fmt.Printf("Called SendBookingDetailRequest = %+v\n", bookingDetailRequest)

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BookingDetailsEndPoint, m.CreateHttpHeaders())

	requestData, _ := json.Marshal(bookingDetailRequest)
	fmt.Printf("requestData = %s\n", requestData)

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendBookingDetailRequest - request data", fmt.Sprintf("%s", string(requestData)))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          requestData,
		})

	if httpResponse.Err != nil {
		//fmt.Printf("Error:%+v\n", httpResponse.Err)

		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingDetailRequest - request", fmt.Sprintf("%s", string(requestData)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingDetailRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingDetailRequest - error", httpResponse.Err.Error())

		return nil, httpResponse.Err
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendBookingDetailRequest - response data", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
	}

	bookingReportResponse := &BookingReportResponse{}

	errResponse := json.Unmarshal(httpResponse.ResponseBody, bookingReportResponse)

	if errResponse != nil {
		//fmt.Printf("error = %+v\n", errResponse)

		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingDetailRequest - request", fmt.Sprintf("%s", string(requestData)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingDetailRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingDetailRequest - json.Unmarshal", errResponse.Error())

		return nil, errResponse
	}

	return bookingReportResponse, nil
}
