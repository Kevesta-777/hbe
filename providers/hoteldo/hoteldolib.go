package hoteldo

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"roomres/hbemodels/models"
	"roomres/repository"
	roomresutils "roomres/utils"
	"time"
)

type HotelDoClient struct {
	Settings           *HotelDoSettings
	CommissionProvider models.ICommissionProvider
	RepositoryFactory  *repository.RepositoryFactory

	ProviderlogRepository repository.IProviderlogRepository

	Log roomresutils.ILog
}

func NewHotelBookingProvider(hotelProviderSettings *models.HotelProviderSettings, log roomresutils.ILog) *HotelDoClient {

	var hotelDoSettings HotelDoSettings
	err := json.Unmarshal([]byte(hotelProviderSettings.Metadata), &hotelDoSettings)
	if err != nil {
		fmt.Printf("Error : HotelDo settings : >>>%s<<< \n", hotelProviderSettings.Metadata)
	}

	hotelDoClient := &HotelDoClient{
		Settings:           &hotelDoSettings,
		CommissionProvider: hotelProviderSettings.CommissionProvider,
		RepositoryFactory:  hotelProviderSettings.RepositoryFactory,

		ProviderlogRepository: hotelProviderSettings.RepositoryFactory.CreateProviderlogRepository(),

		Log: log,
	}

	return hotelDoClient
}

func (m *HotelDoClient) GetProviderName() string {
	return "HotelDo"
}

func (m *HotelDoClient) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}
}

func (m *HotelDoClient) CreateHttpBookingHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "application/xml",
	}
}

func (m *HotelDoClient) CreateHttpSearchHeaders() map[string]string {
	return map[string]string{
		"Content-Type":    "application/x-www-form-urlencoded",
		"Accept":          "*/*",
		"Accept-Encoding": "gzip, deflate",
	}
}

func (m *HotelDoClient) NewSearchRequest() *SearchRequest {

	searchRequest := &SearchRequest{}
	searchRequest.SearchDetails = &SearchDetails{}
	searchRequest.SearchDetails.AffiliateID = m.Settings.AffiliateID
	searchRequest.SearchDetails.CountryCode = m.Settings.ProfileCountry
	searchRequest.SearchDetails.CurrencyCode = m.Settings.ProfileCurrency

	return searchRequest
}

/*
	Main Entry Point to Search Request
	Parameter - hbecommon.HotelSearchRequest
	Return Value - hbecommon.HotelSearchRequest
*/
func (m *HotelDoClient) SearchRequest(hotelSearchRequest *models.HotelSearchRequest) *models.HotelSearchResponse {

	hotelIdTransformer := NewHotelIdTransformer()

	hotelSearchResponse := &models.HotelSearchResponse{}

	request := m.NewSearchRequest()
	if checkValidation(hotelSearchRequest) == false {
		//return empty result
		return hotelSearchResponse
	}

	mapping_hbe_to_searchrequest(hotelSearchRequest, request, hotelIdTransformer)
	hotelIds := request.SearchDetails.HotelIds

	requests := SplitBatchSearchRequests(request, m.Settings.HotelsPerBatch)
	response := m.SendSearchRequests(requests)

	hotels := []*HotelInformation{}
	if hotelSearchRequest.Details && len(hotelSearchRequest.SpecificRoomRefs) > 0 {
		fmt.Println("call SendHotelInformationRequests")
		hotels = m.SendHotelInformationRequests(hotelIds)

		fmt.Println("hotel information result count", len(hotels))
	}

	mapping_searchresponse_to_hbe(
		m.CommissionProvider,
		m.RepositoryFactory,
		response,
		hotelSearchRequest,
		hotelSearchResponse,
		hotelIdTransformer,
		hotels,
	)

	return hotelSearchResponse
}

func (m *HotelDoClient) MakeBooking(hbeBookingRequest *models.BookingRequest) *models.BookingResponse {
	bookRequest := &BookingRequest{
		Type:        "Reservation",
		Version:     "1.0",
		Affiliateid: m.Settings.AffiliateID,
		Language:    "ing",
		Currency:    m.Settings.ProfileCurrency,
		//Uid:           fmt.Sprintf("%s", uuid.NewV4()), //TODO : how to get this uid?
		ClientCountry:    m.Settings.ProfileCountry,
		BookingReference: hbeBookingRequest.InternalRef,
	}
	makeBookingRequest(hbeBookingRequest, bookRequest)

	bookResponse := m.SendBookRequest(bookRequest)

	hbeBookingResponse := &models.BookingResponse{}

	mapping_bookresponse_to_hbe(m.CommissionProvider, bookResponse, hbeBookingRequest, hbeBookingResponse)
	hbeBookingResponse.BookingLog = roomresutils.GenerateProviderBookingGenericJsonFromObject(bookResponse)
	return hbeBookingResponse
}

func (m *HotelDoClient) SendSearchRequest(searchRequest *SearchRequest) (*SearchResponse, string) {
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.SearchEndPoint, m.CreateHttpHeaders())

	searchRequest.SearchDetails.StartDate = convertTime(searchRequest.SearchDetails.StartDate)
	searchRequest.SearchDetails.EndDate = convertTime(searchRequest.SearchDetails.EndDate)
	var urlParameters string

	urlParameters = fmt.Sprintf("?a=%s&co=%s&c=%s&sd=%s&ed=%s&mp=%s&r=%d&d=%d&l=%s&hash=ha:true",
		searchRequest.SearchDetails.AffiliateID, searchRequest.SearchDetails.CountryCode,
		searchRequest.SearchDetails.CurrencyCode, searchRequest.SearchDetails.StartDate,
		searchRequest.SearchDetails.EndDate, searchRequest.SearchDetails.MealPlan,
		searchRequest.SearchDetails.NumberOfRooms, searchRequest.SearchDetails.DestinationCode,
		searchRequest.SearchDetails.LanguageId)
	if searchRequest.SearchDetails.Order != "" {
		urlParameters += fmt.Sprintf("&order=%s", searchRequest.SearchDetails.Order)
	}

	urlParameters += fmt.Sprintf("&h=")
	for _, hotelId := range searchRequest.SearchDetails.HotelIds {
		urlParameters += fmt.Sprintf("%s,", hotelId)
	}
	if len(searchRequest.SearchDetails.HotelIds) > 0 {
		urlParameters = TrimSuffix(urlParameters, ",")
	}

	var i int = 1
	for _, room := range searchRequest.SearchDetails.RequestedRooms {
		urlParameters += fmt.Sprintf("&r%da=%d&r%dk=%d", i, room.Adults, i, room.Children)

		var j int = 1
		for _, childAge := range room.ChildAges {
			urlParameters += fmt.Sprintf("&r%dk%da=%d", i, j, childAge.Age)
			j++
		}
		i++
	}
	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendSearchRequest - request", fmt.Sprintf("%s %s", m.Settings.SearchEndPoint, urlParameters))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - request", fmt.Sprintf("%s %s", m.Settings.SearchEndPoint, urlParameters))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - error", httpResponse.Err.Error())

		return nil, urlParameters
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendSearchRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
	}

	var searchResponse *SearchResponse
	errResponse := xml.Unmarshal(httpResponse.ResponseBody, &searchResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - request", fmt.Sprintf("%s %s", m.Settings.SearchEndPoint, urlParameters))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - json.Unmarshal", errResponse.Error())

		return nil, urlParameters
	}

	return searchResponse, urlParameters
}

func (m *HotelDoClient) SendBookRequest(bookingRequest *BookingRequest) *BookingResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BookingEndPoint, m.CreateHttpBookingHeaders())

	requestData, _ := xml.Marshal(bookingRequest)

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendBookRequest - request", string(requestData))
	}

	m.ProviderlogRepository.CreateLogRecord(HotelDoProviderId, repository.ProviderLogType_BookingMakeRequest, bookingRequest.BookingReference, string(requestData))

	httpResponse, errResponseA := httpClient.Send(requestData)

	m.ProviderlogRepository.CreateLogRecord(HotelDoProviderId, repository.ProviderLogType_BookingMakeResponse, bookingRequest.BookingReference, string(httpResponse))

	var bookResponse BookingResponse

	if errResponseA != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookRequest - request data", fmt.Sprintf("%s %s", m.Settings.BookingEndPoint, fmt.Sprintf("%s", requestData)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookRequest - request data", fmt.Sprintf("%s %s", m.Settings.BookingEndPoint, fmt.Sprintf("%s", errResponseA.Error())))
		return &bookResponse
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendBookRequest - request data", fmt.Sprintf("%s %s", m.Settings.BookingEndPoint, httpResponse))
	}

	errResponse := xml.Unmarshal(
		httpResponse,
		&bookResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookRequest - request data", fmt.Sprintf("%s %s", m.Settings.BookingEndPoint, fmt.Sprintf("%s", requestData)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookRequest - response data", fmt.Sprintf("%s %s", m.Settings.BookingEndPoint, fmt.Sprintf("%s", httpResponse)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookRequest - response error", fmt.Sprintf("%s %s", m.Settings.BookingEndPoint, fmt.Sprintf("%s", errResponse.Error())))

		return &bookResponse
	}

	bookResponse.RequestString = fmt.Sprintf("%s", requestData)
	bookResponse.ResponseString = fmt.Sprintf("%s", httpResponse)

	return &bookResponse
}

func (m *HotelDoClient) CancelBooking(bookingCancelRequest *models.BookingCancelRequest) *models.BookingCancelResponse {
	bookingRepository := m.RepositoryFactory.CreateBookingRepository()

	booking := bookingRepository.Get(ConvertStringToInt(bookingCancelRequest.InternalRef))
	if booking == nil {
		return &models.BookingCancelResponse{
			Status: "Failed",
		}
	}
	roomCount := len(booking.BookingDetails.Rooms)

	cancelResponses := m.SendCancelRequests(bookingCancelRequest, roomCount)

	hbeCancelResponse := &models.BookingCancelResponse{}

	mapping_cancelresponse_to_hbe(cancelResponses, bookingCancelRequest, hbeCancelResponse)

	return hbeCancelResponse
}

func (m *HotelDoClient) Init() {

}

func (m *HotelDoClient) SendCancelRequest(bookingCancelRequest *models.BookingCancelRequest, idx int) *BookingCancelResponse {
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BookingCancelEndPoint, m.CreateHttpHeaders())
	var urlParameters string
	urlParameters = fmt.Sprintf("?a=%s&l=%s&c=%s&bn=%s&bc=%d",
		m.Settings.AffiliateID, "ING",
		m.Settings.ProfileCountry,
		bookingCancelRequest.Ref,
		idx+1,
	)

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendCancelRequest - request", fmt.Sprintf("%s %s", m.Settings.BookingCancelEndPoint, urlParameters))
	}

	m.ProviderlogRepository.CreateLogRecord(HotelDoProviderId, repository.ProviderLogType_BookingCancelRequest, bookingCancelRequest.InternalRef, urlParameters)

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	m.ProviderlogRepository.CreateLogRecord(HotelDoProviderId, repository.ProviderLogType_BookingCancelResponse, bookingCancelRequest.InternalRef, string(httpResponse.ResponseBody))

	var cancelResponse *BookingCancelResponse

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCancelRequest - request", fmt.Sprintf("%s %s", m.Settings.BookingCancelEndPoint, urlParameters))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCancelRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCancelRequest - error", httpResponse.Err.Error())

		return cancelResponse
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendCancelRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
	}

	errResponse := xml.Unmarshal(httpResponse.ResponseBody, &cancelResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCancelRequest - request", fmt.Sprintf("%s %s", m.Settings.BookingCancelEndPoint, urlParameters))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCancelRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCancelRequest - unmarshal error", errResponse.Error())
	}

	return cancelResponse
}

//local functions
func (m *HotelDoClient) SendSearchRequests(searchRequests []*SearchRequest) *SearchResponse {

	//fmt.Printf("SendSearchRequests - Start %d\n", len(searchRequests))
	//var requestChannel chan *SearchResponse = make(chan *SearchResponse)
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
			responses = append(responses, response.(*SearchResponse))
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

func (m *HotelDoClient) SendSearchRequestChannel(closableChannel *ClosableChannel, searchRequest *SearchRequest) {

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

func (m *HotelDoClient) CancelBookingConfirm(bookingCancelConfirmationRequest *models.BookingCancelConfirmationRequest) *models.BookingCancelConfirmationResponse {
	return nil
}

func (m *HotelDoClient) SendSpecialRequest(specialRequestRequest *models.BookingSpecialRequestRequest) *models.BookingSpecialRequestResponse {
	return nil
}

func (m *HotelDoClient) GetRoomCxl(roomCxlRequest *models.RoomCxlRequest) *models.RoomCxlResponse {
	return nil
}

//local functions
func (m *HotelDoClient) SendCancelRequests(bookingCancelRequest *models.BookingCancelRequest, roomCount int) []*BookingCancelResponse {
	closableChannel := NewClosableChannel()
	var responses []*BookingCancelResponse
	var i int = 0
	var maxBatches int = m.Settings.NumberOfThreads

	if roomCount < maxBatches {
		maxBatches = roomCount
	}

	for i < maxBatches {
		go m.SendCancelRequestChannel(closableChannel, bookingCancelRequest, i)
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = m.Settings.SmartTimeout

	for len(responses) < roomCount {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			responses = append(responses, response.(*BookingCancelResponse))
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

		if i < roomCount {
			go m.SendCancelRequestChannel(closableChannel, bookingCancelRequest, i)
			i++
		}
	}

	return responses
}

func (m *HotelDoClient) SendCancelRequestChannel(closableChannel *ClosableChannel, cancelRequest *models.BookingCancelRequest, idx int) {
	defer func() {
		if err := recover(); err != nil {
			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	cancelResponse := m.SendCancelRequest(cancelRequest, idx)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- cancelResponse
	})
}
