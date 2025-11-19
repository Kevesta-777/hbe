package webbed

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/repository"
	"strings"
	"time"

	roomresutils "roomres/utils"
)

type WebBedClient struct {
	Settings *WebBedSettings

	Log roomresutils.ILog

	CommissionProvider models.ICommissionProvider

	HotelProviderSettings *models.HotelProviderSettings

	ProviderlogRepository               repository.IProviderlogRepository
	ProviderActivityLogTaskQueueManager *roomresutils.TaskManager
}

type WebBedSettings struct {
	HotelsPerBatch  int `json:"HotelsPerBatch"`
	NumberOfThreads int `json:"NumberOfThreads"`
	SmartTimeout    int `json:"SmartTimeout"`

	SearchEndPoint             string `json:"SearchEndPoint"`
	NonStaticSearchEndPoint    string `json:"NonStaticSearchEndPoint"`
	PreBookingEndPoint         string `json:"PreBookingEndPoint"`
	BookingEndPoint            string `json:"BookingConfirmationEndPoint"`
	BookingCancelEndPoint      string `json:"BookingCancellationEndPoint"`
	BookingInformationEndPoint string `json:"BookingInformationEndPoint"`

	UserName string `json:"UserName"`
	Password string `json:"SecretKey"`

	ProfileCurrency string                 `json:"ProfileCurrency"`
	ProfileCountry  string                 `json:"ProfileCountry"`
	CreditCardInfo  *models.CreditCardInfo `json:"CreditCard"`
}

func NewHotelBookingProvider(hotelProviderSettings *models.HotelProviderSettings, logging roomresutils.ILog) *WebBedClient {

	/*
		var webbedSettings *WebBedSettings = &WebBedSettings{
			SearchEndPoint:        hotelProviderSettings.SearchEndPoint,
			PreBookingEndPoint:    hotelProviderSettings.PreBookEndPoint,
			BookingEndPoint:       hotelProviderSettings.BookingConfirmationEndPoint,
			BookingCancelEndPoint: hotelProviderSettings.BookingCancellationEndPoint,

			UserName:        hotelProviderSettings.UserName,
			Password:        hotelProviderSettings.SecretKey,
			HotelsPerBatch:  hotelProviderSettings.HotelsPerBatch,
			NumberOfThreads: hotelProviderSettings.NumberOfThreads,
			SmartTimeout:    hotelProviderSettings.SmartTimeout,
			ProfileCurrency: hotelProviderSettings.ProfileCurrency,
			ProfileCountry:  hotelProviderSettings.ProfileCountry,
		}
	*/

	var webbedSettings WebBedSettings
	err := json.Unmarshal([]byte(hotelProviderSettings.Metadata), &webbedSettings)
	if err != nil {
		fmt.Printf("Error : WebBeds settings : %s, %s", hotelProviderSettings.Metadata, err)
	}

	webbedClient := &WebBedClient{
		Log:      logging,
		Settings: &webbedSettings,

		CommissionProvider:    hotelProviderSettings.CommissionProvider,
		HotelProviderSettings: hotelProviderSettings,

		ProviderlogRepository:               hotelProviderSettings.RepositoryFactory.CreateProviderlogRepository(),
		ProviderActivityLogTaskQueueManager: hotelProviderSettings.ProviderActivityLogTaskQueueManager,
	}

	return webbedClient
}

func (m *WebBedClient) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}
}

func (m *WebBedClient) CreateHttpBookingHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "application/xml",
	}
}

func (m *WebBedClient) CreateHttpSearchHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
		//"Accept":          "*/*",
		"Accept-Encoding": "gzip",
	}
}

func (m *WebBedClient) NewSearchRequest() *SearchRequest {

	searchRequest := &SearchRequest{
		UserName:        m.Settings.UserName,
		Password:        m.Settings.Password,
		Currencies:      m.Settings.ProfileCurrency,
		CustomerCountry: m.Settings.ProfileCountry,
		Language:        "en",
	}

	return searchRequest
}

func (m *WebBedClient) GetProviderName() string {

	return "WebBeds"
}

func (m *WebBedClient) SearchRequest(hotelSearchRequest *models.HotelSearchRequest) *models.HotelSearchResponse {

	//logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	hotelSearchResponse := &models.HotelSearchResponse{}

	if len(hotelSearchRequest.RequestedRooms) > 5 {
		return hotelSearchResponse
	}

	request := m.NewSearchRequest()

	mapping_hbe_to_searchrequest(hotelSearchRequest, request)

	requests := SplitBatchSearchRequests(request, m.Settings.HotelsPerBatch)

	/*if len(hotelSearchRequest.HotelIds) > 1000 {
		for _, r := range requests {
			r.DisplayLog = true
		}
	}

	t1 := time.Now()*/

	response := m.SendSearchRequests(requests)

	/*t2 := time.Now()

	if len(hotelSearchRequest.HotelIds) > 1000 {

		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" LargeSearchResponse - response data", fmt.Sprintf("%.5f", t2.Sub(t1).Seconds()))
	}*/

	if hotelSearchRequest.SpecificRoomRefs != nil && len(hotelSearchRequest.SpecificRoomRefs) > 0 {

		preBookRequest := &PreBookingRequest{}
		preBookRequest.UserName = m.Settings.UserName
		preBookRequest.Password = m.Settings.Password
		preBookRequest.Currency = m.Settings.ProfileCurrency
		preBookRequest.CustomerCountry = m.Settings.ProfileCountry
		preBookRequest.Language = "en"
		preBookRequest.HbeSearchRequest = hotelSearchRequest

		makePreBookingRequestBySearchRequest(hotelSearchRequest, preBookRequest)

		roomRef := DecodeRoomRef(hotelSearchRequest.SpecificRoomRefs[0])

		if !hotelSearchRequest.Check && (roomRef.PreBookCode == "" || hotelSearchRequest.ForceRate) {
			preBookResponse := m.SendPreBookRequest(preBookRequest)

			m.mapping_searchresponse_to_hbe(
				response,
				preBookResponse,
				hotelSearchRequest,
				hotelSearchResponse,
				m.Settings.ProfileCurrency,
			)
		} else {

			m.mapping_searchresponse_to_hbe(
				response,
				nil,
				hotelSearchRequest,
				hotelSearchResponse,
				m.Settings.ProfileCurrency,
			)
		}

	} else {

		m.mapping_searchresponse_to_hbe(
			response,
			nil,
			hotelSearchRequest,
			hotelSearchResponse,
			m.Settings.ProfileCurrency,
		)

	}

	return hotelSearchResponse
}

func (m *WebBedClient) MakeBooking(hbeBookingRequest *models.BookingRequest) *models.BookingResponse {
	//fmt.Printf("preBookResponse = %+v\n", preBookResponse)
	bookRequest := makeBookingRequest(hbeBookingRequest)

	if bookRequest == nil {
		return nil
	}

	bookRequest.UserName = m.Settings.UserName
	bookRequest.Password = m.Settings.Password
	bookRequest.Currency = m.Settings.ProfileCurrency
	bookRequest.CustomerCountry = m.Settings.ProfileCountry
	bookRequest.Language = "en"

	bookResponse := m.SendBookRequest(bookRequest)

	hbeBookingResponse := &models.BookingResponse{}

	m.mapping_bookresponse_to_hbe(bookResponse, hbeBookingRequest, hbeBookingResponse, m.Settings.ProfileCurrency)

	return hbeBookingResponse
}

func (m *WebBedClient) SendSearchRequest(searchRequest *SearchRequest) (*SearchResponse, string) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	searchEndPoint := m.Settings.SearchEndPoint

	if len(searchRequest.HotelIDs) > 1 && m.Settings.NonStaticSearchEndPoint != "" {
		searchEndPoint = m.Settings.NonStaticSearchEndPoint
	}

	//NonStaticSearchEndPoint

	httpClient := roomresutils.NewIntegrationHttp(searchEndPoint, m.CreateHttpSearchHeaders())

	var urlParameters string

	urlParameters = fmt.Sprintf("?userName=%s&password=%s&language=%s&currencies=%s&checkInDate=%s&checkOutDate=%s&numberOfRooms=%s&destination=%s&destinationID=%s&hotelIDs=%s&resortIDs=%s&accommodationTypes=%s&numberOfAdults=%s&numberOfChildren=%s&childrenAges=%s&infant=%s&sortBy=%s&sortOrder=%s&exactDestinationMatch=%s&blockSuperdeal=%s&showTransfer=%s&mealIds=%s&showCoordinates=%s&showReviews=%s&referencePointLatitude=%s&referencePointLongitude=%s&maxDistanceFromReferencePoint=%s&minStarRating=%s&maxStarRating=%s&featureIds=%s&minPrice=%s&maxPrice=%s&themeIds=%s&excludeSharedRooms=%s&excludeSharedFacilities=%s&prioritizedHotelIds=%s&totalRoomsInBatch=%s&paymentMethodId=%s&CustomerCountry=%s&b2c=%s",
		searchRequest.UserName,
		searchRequest.Password,
		searchRequest.Language,
		searchRequest.Currencies,
		searchRequest.CheckInDate,
		searchRequest.CheckOutDate,
		searchRequest.NumberOfRooms,
		searchRequest.Destination,
		searchRequest.DestinationID,
		strings.Join(searchRequest.HotelIDs, ","),
		searchRequest.ResortIDs,
		searchRequest.AccommodationTypes,
		searchRequest.NumberOfAdults,
		searchRequest.NumberOfChildren,
		searchRequest.ChildrenAges,
		searchRequest.Infant,
		searchRequest.SortBy,
		searchRequest.SortOrder,
		searchRequest.ExactDestinationMatch,
		searchRequest.BlockSuperdeal,
		searchRequest.ShowTransfer,
		searchRequest.MealIds,
		searchRequest.ShowCoordinates,
		searchRequest.ShowReviews,
		searchRequest.ReferencePointLatitude,
		searchRequest.ReferencePointLongitude,
		searchRequest.MaxDistanceFromReferencePoint,
		searchRequest.MinStarRating,
		searchRequest.MaxStarRating,
		searchRequest.FeatureIds,
		searchRequest.MinPrice,
		searchRequest.MaxPrice,
		searchRequest.ThemeIds,
		searchRequest.ExcludeSharedRooms,
		searchRequest.ExcludeSharedFacilities,
		searchRequest.PrioritizedHotelIds,
		searchRequest.TotalRoomsInBatch,
		searchRequest.PaymentMethodId,
		searchRequest.CustomerCountry,
		searchRequest.B2c,
	)

	//fmt.Printf("SendSearchRequest - %s\n", urlParameters)

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) || searchRequest.DisplayLog {

		if searchRequest.DisplayLog {
			logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendSearchRequest - request data", fmt.Sprintf("%s %s", searchEndPoint, urlParameters))
		} else {
			logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendSearchRequest - request data", fmt.Sprintf("%s %s", searchEndPoint, urlParameters))
		}

	}

	if searchRequest.HotelPageRequest && searchRequest.HbeSearchRequest != nil {
		m.ProviderActivityLogTaskQueueManager.AddTaskItem(&roomresutils.TaskItem{
			Payload: &model.ProviderActivityLogPayload{
				ActionTypeId: model.ProviderActivityType_HotelDetailsRequest,
				ActionId:     searchRequest.HbeSearchRequest.ActionId,
				UserId:       searchRequest.HbeSearchRequest.UserId,
				AgencyId:     searchRequest.HbeSearchRequest.AgencyId,
				ProviderId:   searchRequest.HbeSearchRequest.ProviderId,
				ProfileId:    repository.ProfileIdAuEnum,
				AcquiredAt:   time.Now().UTC(),
				LogData:      urlParameters,
			},
		})
	}

	if searchRequest.BookingPageRequest && searchRequest.HbeSearchRequest != nil {
		m.ProviderActivityLogTaskQueueManager.AddTaskItem(&roomresutils.TaskItem{
			Payload: &model.ProviderActivityLogPayload{
				ActionTypeId: model.ProviderActivityType_BookingDetailsRequest,
				ActionId:     searchRequest.HbeSearchRequest.ActionId,
				UserId:       searchRequest.HbeSearchRequest.UserId,
				AgencyId:     searchRequest.HbeSearchRequest.AgencyId,
				ProviderId:   searchRequest.HbeSearchRequest.ProviderId,
				ProfileId:    repository.ProfileIdAuEnum,
				AcquiredAt:   time.Now().UTC(),
				LogData:      urlParameters,
			},
		})
	}

	httpResponse := httpClient.SendRequestWithCompression(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	//fmt.Printf(">>>>>>%s<<<<<<\n", httpResponse.Response.Header.Get("Content-Encoding"))

	if searchRequest.HotelPageRequest && searchRequest.HbeSearchRequest != nil {
		m.ProviderActivityLogTaskQueueManager.AddTaskItem(&roomresutils.TaskItem{
			Payload: &model.ProviderActivityLogPayload{
				ActionTypeId: model.ProviderActivityType_HotelDetailsResponse,
				ActionId:     searchRequest.HbeSearchRequest.ActionId,
				UserId:       searchRequest.HbeSearchRequest.UserId,
				AgencyId:     searchRequest.HbeSearchRequest.AgencyId,
				ProviderId:   searchRequest.HbeSearchRequest.ProviderId,
				ProfileId:    repository.ProfileIdAuEnum,
				AcquiredAt:   time.Now().UTC(),
				LogData:      fmt.Sprintf("%s", httpResponse.ResponseBody),
			},
		})
	}

	if searchRequest.BookingPageRequest && searchRequest.HbeSearchRequest != nil {
		m.ProviderActivityLogTaskQueueManager.AddTaskItem(&roomresutils.TaskItem{
			Payload: &model.ProviderActivityLogPayload{
				ActionTypeId: model.ProviderActivityType_BookingDetailsResponse,
				ActionId:     searchRequest.HbeSearchRequest.ActionId,
				UserId:       searchRequest.HbeSearchRequest.UserId,
				AgencyId:     searchRequest.HbeSearchRequest.AgencyId,
				ProviderId:   searchRequest.HbeSearchRequest.ProviderId,
				ProfileId:    repository.ProfileIdAuEnum,
				AcquiredAt:   time.Now().UTC(),
				LogData:      fmt.Sprintf("%s", httpResponse.ResponseBody),
			},
		})
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) || searchRequest.DisplayLog {

		if searchRequest.DisplayLog {
			logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendSearchRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
		} else {
			logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendSearchRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
		}
	}

	var searchResponse *SearchResponse

	//fmt.Printf("httpResponse.ResponseBody = %s\n", httpResponse.ResponseBody)
	errResponse := xml.Unmarshal(httpResponse.ResponseBody, &searchResponse)

	if errResponse != nil {

		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - request", fmt.Sprintf("%s %s", searchEndPoint, urlParameters))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - request", errResponse.Error())
	}

	return searchResponse, urlParameters
}

func (m *WebBedClient) SendPreBookRequest(preBookingRequest *PreBookingRequest) *PreBookResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.PreBookingEndPoint, m.CreateHttpHeaders())

	var urlParameters string

	urlParameters = fmt.Sprintf("?userName=%s&password=%s&currency=%s&language=%s&checkInDate=%s&checkOutDate=%s&roomId=%s&rooms=%d&adults=%d&children=%d&childrenAges=%s&infant=%d&mealId=%s&CustomerCountry=%s&b2c=%d&searchPrice=%s",
		preBookingRequest.UserName,
		preBookingRequest.Password,
		preBookingRequest.Currency,
		preBookingRequest.Language,
		preBookingRequest.CheckInDate,
		preBookingRequest.CheckOutDate,
		preBookingRequest.RoomId,
		preBookingRequest.Rooms,
		preBookingRequest.Adults,
		preBookingRequest.Children,
		preBookingRequest.ChildrenAges,
		preBookingRequest.Infant,
		preBookingRequest.MealId,
		preBookingRequest.CustomerCountry,
		preBookingRequest.B2c,
		preBookingRequest.SearchPrice,
	)

	//fmt.Printf("SendPreBookingRequest - %s\n", urlParameters)

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendPreBookingRequest - request data", fmt.Sprintf("%s %s", m.Settings.PreBookingEndPoint, urlParameters))
	}

	if preBookingRequest.HbeSearchRequest != nil {
		m.ProviderActivityLogTaskQueueManager.AddTaskItem(&roomresutils.TaskItem{
			Payload: &model.ProviderActivityLogPayload{
				ActionTypeId: model.ProviderActivityType_BookingDetailsRequest,
				ActionId:     preBookingRequest.HbeSearchRequest.ActionId,
				UserId:       preBookingRequest.HbeSearchRequest.UserId,
				AgencyId:     preBookingRequest.HbeSearchRequest.AgencyId,
				ProviderId:   preBookingRequest.HbeSearchRequest.ProviderId,
				ProfileId:    repository.ProfileIdAuEnum,
				AcquiredAt:   time.Now().UTC(),
				LogData:      urlParameters,
			},
		})
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	if preBookingRequest.HbeSearchRequest != nil {
		m.ProviderActivityLogTaskQueueManager.AddTaskItem(&roomresutils.TaskItem{
			Payload: &model.ProviderActivityLogPayload{
				ActionTypeId: model.ProviderActivityType_BookingDetailsResponse,
				ActionId:     preBookingRequest.HbeSearchRequest.ActionId,
				UserId:       preBookingRequest.HbeSearchRequest.UserId,
				AgencyId:     preBookingRequest.HbeSearchRequest.AgencyId,
				ProviderId:   preBookingRequest.HbeSearchRequest.ProviderId,
				ProfileId:    repository.ProfileIdAuEnum,
				AcquiredAt:   time.Now().UTC(),
				LogData:      fmt.Sprintf("%s", httpResponse.ResponseBody),
			},
		})
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendPreBookingRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	var bookResponse PreBookResponse

	//fmt.Printf("httpResponse = %s\n", httpResponse)

	errResponse := xml.Unmarshal(
		httpResponse.ResponseBody,
		&bookResponse)

	if errResponse != nil {

		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendPreBookingRequest - request", fmt.Sprintf("%s %s", m.Settings.PreBookingEndPoint, urlParameters))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendPreBookingRequest - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendPreBookingRequest - request", errResponse.Error())

		//fmt.Printf(" SendPreBookRequest - deserialization : %s\n", fmt.Sprintf("%v", preBookingRequest))
		//fmt.Printf(" SendPreBookRequest - deserialization : %s\n", fmt.Sprintf("%s", httpResponse))
		//fmt.Printf(" SendPreBookRequest - deserialization : %s\n", errResponse.Error())
	}

	bookResponse.RoomId = preBookingRequest.RoomId
	bookResponse.Rooms = preBookingRequest.Rooms
	bookResponse.Adults = preBookingRequest.Adults
	bookResponse.Children = preBookingRequest.Children
	bookResponse.ChildrenAges = preBookingRequest.ChildrenAges
	bookResponse.Infant = preBookingRequest.Infant
	bookResponse.MealId = preBookingRequest.MealId
	bookResponse.Guests = preBookingRequest.Guests

	return &bookResponse
}

func (m *WebBedClient) SendBookRequest(bookingRequest *BookingRequest) *BookResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BookingEndPoint, m.CreateHttpHeaders())

	var urlParameters string

	urlParameters = fmt.Sprintf("?userName=%s&password=%s&currency=%s&language=%s&email=%s&checkInDate=%s&checkOutDate=%s&roomId=%s&rooms=%d&adults=%d&children=%d&infant=%d&yourRef=%s&specialrequest=%s&mealId=%s&adultGuest1FirstName=%s&adultGuest1LastName=%s&adultGuest2FirstName=%s&adultGuest2LastName=%s&adultGuest3FirstName=%s&adultGuest3LastName=%s&adultGuest4FirstName=%s&adultGuest4LastName=%s&adultGuest5FirstName=%s&adultGuest5LastName=%s&adultGuest6FirstName=%s&adultGuest6LastName=%s&adultGuest7FirstName=%s&adultGuest7LastName=%s&adultGuest8FirstName=%s&adultGuest8LastName=%s&adultGuest9FirstName=%s&adultGuest9LastName=%s&childrenGuest1FirstName=%s&childrenGuest1LastName=%s&childrenGuestAge1=%s&childrenGuest2FirstName=%s&childrenGuest2LastName=%s&childrenGuestAge2=%s&childrenGuest3FirstName=%s&childrenGuest3LastName=%s&childrenGuestAge3=%s&childrenGuest4FirstName=%s&childrenGuest4LastName=%s&childrenGuestAge4=%s&childrenGuest5FirstName=%s&childrenGuest5LastName=%s&childrenGuestAge5=%s&childrenGuest6FirstName=%s&childrenGuest6LastName=%s&childrenGuestAge6=%s&childrenGuest7FirstName=%s&childrenGuest7LastName=%s&childrenGuestAge7=%s&childrenGuest8FirstName=%s&childrenGuest8LastName=%s&childrenGuestAge8=%s&childrenGuest9FirstName=%s&childrenGuest9LastName=%s&childrenGuestAge9=%s&paymentMethodId=%s&creditCardType=%s&creditCardNumber=%s&creditCardHolder=%s&creditCardCVV2=%s&creditCardExpYear=%s&creditCardExpMonth=%s&customerEmail=%s&invoiceRef=%s&commissionAmountInHotelCurrency=%s&CustomerCountry=%s&b2c=%d&preBookCode=%s",
		bookingRequest.UserName,
		bookingRequest.Password,
		bookingRequest.Currency,
		bookingRequest.Language,
		bookingRequest.Email,
		bookingRequest.CheckInDate,
		bookingRequest.CheckOutDate,
		bookingRequest.RoomId,
		bookingRequest.Rooms,
		bookingRequest.Adults,
		bookingRequest.Children,
		bookingRequest.Infant,
		bookingRequest.YourRef,
		bookingRequest.Specialrequest,
		bookingRequest.MealId,
		bookingRequest.AdultGuest1FirstName,
		bookingRequest.AdultGuest1LastName,
		bookingRequest.AdultGuest2FirstName,
		bookingRequest.AdultGuest2LastName,
		bookingRequest.AdultGuest3FirstName,
		bookingRequest.AdultGuest3LastName,
		bookingRequest.AdultGuest4FirstName,
		bookingRequest.AdultGuest4LastName,
		bookingRequest.AdultGuest5FirstName,
		bookingRequest.AdultGuest5LastName,
		bookingRequest.AdultGuest6FirstName,
		bookingRequest.AdultGuest6LastName,
		bookingRequest.AdultGuest7FirstName,
		bookingRequest.AdultGuest7LastName,
		bookingRequest.AdultGuest8FirstName,
		bookingRequest.AdultGuest8LastName,
		bookingRequest.AdultGuest9FirstName,
		bookingRequest.AdultGuest9LastName,
		bookingRequest.ChildrenGuest1FirstName,
		bookingRequest.ChildrenGuest1LastName,
		bookingRequest.ChildrenGuestAge1,
		bookingRequest.ChildrenGuest2FirstName,
		bookingRequest.ChildrenGuest2LastName,
		bookingRequest.ChildrenGuestAge2,
		bookingRequest.ChildrenGuest3FirstName,
		bookingRequest.ChildrenGuest3LastName,
		bookingRequest.ChildrenGuestAge3,
		bookingRequest.ChildrenGuest4FirstName,
		bookingRequest.ChildrenGuest4LastName,
		bookingRequest.ChildrenGuestAge4,
		bookingRequest.ChildrenGuest5FirstName,
		bookingRequest.ChildrenGuest5LastName,
		bookingRequest.ChildrenGuestAge5,
		bookingRequest.ChildrenGuest6FirstName,
		bookingRequest.ChildrenGuest6LastName,
		bookingRequest.ChildrenGuestAge6,
		bookingRequest.ChildrenGuest7FirstName,
		bookingRequest.ChildrenGuest7LastName,
		bookingRequest.ChildrenGuestAge7,
		bookingRequest.ChildrenGuest8FirstName,
		bookingRequest.ChildrenGuest8LastName,
		bookingRequest.ChildrenGuestAge8,
		bookingRequest.ChildrenGuest9FirstName,
		bookingRequest.ChildrenGuest9LastName,
		bookingRequest.ChildrenGuestAge9,
		bookingRequest.PaymentMethodId,
		bookingRequest.CreditCardType,
		bookingRequest.CreditCardNumber,
		bookingRequest.CreditCardHolder,
		bookingRequest.CreditCardCVV2,
		bookingRequest.CreditCardExpYear,
		bookingRequest.CreditCardExpMonth,
		bookingRequest.CustomerEmail,
		bookingRequest.InvoiceRef,
		bookingRequest.CommissionAmountInHotelCurrency,
		bookingRequest.CustomerCountry,
		bookingRequest.B2c,
		bookingRequest.PreBookCode,
	)

	//fmt.Printf("SendBookingRequest - %s\n", urlParameters)

	logScope.LogEvent(roomresutils.EventTypeInfo1, "Webbeds - SendBookingConfirmRequest - request", fmt.Sprintf("%s", urlParameters))

	m.ProviderlogRepository.CreateLogRecord(WebbedProviderId, repository.ProviderLogType_BookingMakeRequest, bookingRequest.YourRef, urlParameters)

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	m.ProviderlogRepository.CreateLogRecord(WebbedProviderId, repository.ProviderLogType_BookingMakeResponse, bookingRequest.YourRef, string(httpResponse.ResponseBody))

	var bookResponse BookResponse

	//fmt.Printf("httpResponse = %s\n", httpResponse)

	logScope.LogEvent(roomresutils.EventTypeInfo1, "Webbeds - SendBookingConfirmRequest - request", fmt.Sprintf("%s", httpResponse.ResponseBody))

	errResponse := xml.Unmarshal(
		httpResponse.ResponseBody,
		&bookResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "Webbeds - SendBookingConfirmRequest - request", fmt.Sprintf("%v", bookingRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "Webbeds - SendBookingConfirmRequest - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, "Webbeds - SendBookingConfirmRequest - error", fmt.Sprintf("%s", errResponse.Error()))
	}

	bookResponse.RequestString = fmt.Sprintf("%s%s", m.Settings.BookingEndPoint, urlParameters)
	bookResponse.ResponseString = string(httpResponse.ResponseBody)

	return &bookResponse
}

func (m *WebBedClient) CancelBooking(bookingCancelRequest *models.BookingCancelRequest) *models.BookingCancelResponse {
	// Hu B code here
	cancelResponse := m.SendCancelRequest(bookingCancelRequest)

	hbeCancelResponse := &models.BookingCancelResponse{}

	mapping_cancelresponse_to_hbe(cancelResponse, bookingCancelRequest, hbeCancelResponse)

	return hbeCancelResponse
}

func (m *WebBedClient) Init() {

}

func (m *WebBedClient) SendCancelRequest(bookingCancelRequest *models.BookingCancelRequest) *BookingCancelResponse {

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BookingCancelEndPoint, m.CreateHttpHeaders())

	var urlParameters string

	urlParameters = fmt.Sprintf("?userName=%s&password=%s&bookingID=%s&language=%s",
		m.Settings.UserName,
		m.Settings.Password,
		bookingCancelRequest.Ref,
		"en",
	)

	fmt.Printf("Request URL = %s\n", urlParameters)

	m.ProviderlogRepository.CreateLogRecord(WebbedProviderId, repository.ProviderLogType_BookingCancelRequest, bookingCancelRequest.InternalRef, urlParameters)

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	fmt.Printf("response = %s\n", httpResponse.ResponseBody)

	m.ProviderlogRepository.CreateLogRecord(WebbedProviderId, repository.ProviderLogType_BookingCancelResponse, bookingCancelRequest.InternalRef, string(httpResponse.ResponseBody))

	var cancelResponse *BookingCancelResponse

	errResponse := xml.Unmarshal(httpResponse.ResponseBody, &cancelResponse)

	if errResponse != nil {
		fmt.Println(fmt.Sprintf("%v", cancelResponse))
		fmt.Println(errResponse.Error())
	}

	return cancelResponse
}

// local functions
func (m *WebBedClient) SendSearchRequests(searchRequests []*SearchRequest) *SearchResponse {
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

	//fmt.Printf("RESTEL SendSearchRequest %d - %d\n", len(searchRequests), len(responses))

	combinedSearchResponse := &SearchResponse{
		Hotels: []*Hotel{},
	}

	for _, response := range responses {

		if response != nil && response.Hotels != nil {
			combinedSearchResponse.Hotels =
				append(
					combinedSearchResponse.Hotels,
					response.Hotels...,
				)
		}
	}

	return combinedSearchResponse
}

func (m *WebBedClient) SendSearchRequestChannel(closableChannel *ClosableChannel, searchRequest *SearchRequest) {

	//("SendSearchRequestChannel : %+v, %+v\n", closableChannel, searchRequest)

	defer func() {
		if err := recover(); err != nil {

			// m.Log.LogEvent(roomresutils.EventTypeError,
			// 	"RESTEL SendSearchRequest ",
			// 	fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			// )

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

func (m *WebBedClient) SendPreBookRequests(preBookingRequests []*PreBookingRequest) []*PreBookResponse {
	closableChannel := NewClosableChannel()

	var responses []*PreBookResponse

	var i int = 0
	var maxBatches int = m.Settings.NumberOfThreads

	if len(preBookingRequests) < maxBatches {
		maxBatches = len(preBookingRequests)
	}

	for i < maxBatches {
		go m.SendPreBookingRequestChannel(closableChannel, preBookingRequests[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = m.Settings.SmartTimeout

	for len(responses) < len(preBookingRequests) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			responses = append(responses, response.(*PreBookResponse))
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

		if i < len(preBookingRequests) {
			go m.SendPreBookingRequestChannel(closableChannel, preBookingRequests[i])
			i++
		}
	}

	return responses
}

func (m *WebBedClient) SendPreBookingRequestChannel(closableChannel *ClosableChannel, preBookingRequest *PreBookingRequest) {
	defer func() {
		if err := recover(); err != nil {
			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	response := m.SendPreBookRequest(preBookingRequest)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- response
	})
}

func (m *WebBedClient) SendBookRequests(bookingRequests []*BookingRequest) []*BookResponse {

	closableChannel := NewClosableChannel()

	var responses []*BookResponse

	var i int = 0
	var maxBatches int = m.Settings.NumberOfThreads

	if len(bookingRequests) < maxBatches {
		maxBatches = len(bookingRequests)
	}

	for i < maxBatches {
		go m.SendBookingRequestChannel(closableChannel, bookingRequests[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = m.Settings.SmartTimeout

	for len(responses) < len(bookingRequests) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			responses = append(responses, response.(*BookResponse))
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

		if i < len(bookingRequests) {
			go m.SendBookingRequestChannel(closableChannel, bookingRequests[i])
			i++
		}
	}

	return responses
}

func (m *WebBedClient) SendBookingRequestChannel(closableChannel *ClosableChannel, bookingRequest *BookingRequest) {

	//("SendSearchRequestChannel : %+v, %+v\n", closableChannel, searchRequest)

	defer func() {
		if err := recover(); err != nil {

			// m.Log.LogEvent(roomresutils.EventTypeError,
			// 	"RESTEL SendSearchRequest ",
			// 	fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			// )

			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	response := m.SendBookRequest(bookingRequest)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- response
	})
}

func (m *WebBedClient) CancelBookingConfirm(bookingCancelConfirmationRequest *models.BookingCancelConfirmationRequest) *models.BookingCancelConfirmationResponse {
	return nil
}

func (m *WebBedClient) GetBookingInfo(request *models.BookingInfoRequest) *models.BookingInfoResponse {
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BookingInformationEndPoint, m.CreateHttpHeaders())

	var urlParameters string

	urlParameters = fmt.Sprintf("?userName=%s&password=%s&language=%s&arrivalDateFrom=&arrivalDateTo=&bookingID=%s&reference=&createdDateFrom=&createdDateTo=",
		m.Settings.UserName,
		m.Settings.Password,
		"en",
		request.BookingId,
	)

	//fmt.Printf("SendPreBookingRequest - %s\n", urlParameters)

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" GetBookingInfo - request data", fmt.Sprintf("%s %s", m.Settings.BookingInformationEndPoint, urlParameters))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" GetBookingInfo - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	var bookResponse BookingInformationResponse

	errResponse := xml.Unmarshal(
		httpResponse.ResponseBody,
		&bookResponse)

	if errResponse != nil {

		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingInfo - request", fmt.Sprintf("%s %s", m.Settings.BookingInformationEndPoint, urlParameters))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingInfo - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingInfo - request", errResponse.Error())

		return nil
	}

	return mapping_bookinginfo_hbe(&bookResponse)
}

func (m *WebBedClient) FindBookingInfo(request *models.FindBookingInfoRequest) *models.BookingInfoResponse {
	return &models.BookingInfoResponse{HotelPhoneNumber: ""}
}

func (m *WebBedClient) ListBookingReport(request *models.BookingReportRequest) *models.BookingReportResponse {
	responses, err := m.SendBookingReportRequest(&BookingInformationRequest{
		UserName:        m.Settings.UserName,
		Password:        m.Settings.Password,
		Language:        "en",
		CreatedDateFrom: request.BookingDateFrom.Format("2006-01-02"),
		CreatedDateTo:   request.BookingDateTo.Format("2006-01-02"),
	})

	if err != nil {
		return nil
	}

	bookingReportResponse := &models.BookingReportResponse{}

	mapping_bookingreport_to_hbe(
		responses,
		request,
		bookingReportResponse,
	)

	return bookingReportResponse
}

func (m *WebBedClient) SendBookingReportRequest(bookingReportRequest *BookingInformationRequest) (*BookingInformationResponse, error) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BookingInformationEndPoint, m.CreateHttpHeaders())

	var urlParameters string

	urlParameters = fmt.Sprintf("?userName=%s&password=%s&language=%s&arrivalDateFrom=&arrivalDateTo=&bookingID=&reference=&createdDateFrom=%s&createdDateTo=%s",
		bookingReportRequest.UserName,
		bookingReportRequest.Password,
		bookingReportRequest.Language,
		bookingReportRequest.CreatedDateFrom,
		bookingReportRequest.CreatedDateTo,
	)

	//fmt.Printf("SendPreBookingRequest - %s\n", urlParameters)

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendBookingReportRequest - request data", fmt.Sprintf("%s %s", m.Settings.BookingInformationEndPoint, urlParameters))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendBookingReportRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	var bookResponse BookingInformationResponse

	//fmt.Printf("httpResponse = %s\n", httpResponse)

	errResponse := xml.Unmarshal(
		httpResponse.ResponseBody,
		&bookResponse)

	if errResponse != nil {

		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingReportRequest - request", fmt.Sprintf("%s %s", m.Settings.BookingInformationEndPoint, urlParameters))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingReportRequest - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingReportRequest - request", errResponse.Error())

		return nil, errResponse
	}

	return &bookResponse, nil
}

func (m *WebBedClient) SendSpecialRequest(bookingSpecialRequestRequest *models.BookingSpecialRequestRequest) *models.BookingSpecialRequestResponse {
	return nil
}

func (m *WebBedClient) GetRoomCxl(roomCxlRequest *models.RoomCxlRequest) *models.RoomCxlResponse {
	return nil
}
