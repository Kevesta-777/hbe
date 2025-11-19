package ta

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"roomres/hbemodels/models"
	"strings"
	"time"

	"roomres/repository"
	roomresutils "roomres/utils"

	"golang.org/x/net/html/charset"
)

type TeamAmericaClient struct {
	Settings *TeamAmericaSettings

	HotelsPerBatch  int
	NumberOfThreads int
	SmartTimeout    int

	ProfileCurrency string //TODO:remove?

	SearchEndPoint                          string
	PreBookEndPoint                         string
	BookEndPoint                            string
	BookingCancellationEndPoint             string
	BookingCancellationConfirmationEndPoint string
	BookingInfoEndpoint                     string

	CommissionProvider models.ICommissionProvider

	RepositoryFactory *repository.RepositoryFactory

	ProviderlogRepository repository.IProviderlogRepository

	Log roomresutils.ILog
}

type TeamAmericaSettings struct {
	BaseEndPoint   string                 `json:"BaseEndPoint"`
	UserName       string                 `json:"UserName"`
	Password       string                 `json:"Password"`
	CreditCardInfo *models.CreditCardInfo `json:"CreditCard"`
}

func NewHotelBookingProvider(hotelProviderSettings *models.HotelProviderSettings, logging roomresutils.ILog) *TeamAmericaClient {

	teamAmericaClient := &TeamAmericaClient{

		Log:                logging,
		HotelsPerBatch:     hotelProviderSettings.HotelsPerBatch,
		NumberOfThreads:    hotelProviderSettings.NumberOfThreads,
		SmartTimeout:       hotelProviderSettings.SmartTimeout,
		CommissionProvider: hotelProviderSettings.CommissionProvider,
		RepositoryFactory:  hotelProviderSettings.RepositoryFactory,

		ProviderlogRepository: hotelProviderSettings.RepositoryFactory.CreateProviderlogRepository(),
	}

	var teamAmericaClientSettings TeamAmericaSettings
	err := json.Unmarshal([]byte(hotelProviderSettings.Metadata), &teamAmericaClientSettings)
	if err != nil {
		fmt.Printf("Error : TeamAmerica settings : %s", hotelProviderSettings.Metadata)
	}
	teamAmericaClient.Settings = &teamAmericaClientSettings
	/*teamAmericaClient.Settings.CreditCardInfo = &hbecommon.CreditCardInfo{
		CardType:   "VISA",
		Number:     "4242424242424242",
		ExpiryDate: "20201020",
		Cvc:        "123",
		HolderName: "LiXing",
	}*/

	return teamAmericaClient
}

func (m *TeamAmericaClient) GetProviderName() string {

	return "TeamAmerica"
}

func (m *TeamAmericaClient) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "text/xml",
	}
}

func (m *TeamAmericaClient) CreateHttpBodyParameters() map[string]string {
	return map[string]string{
		"UserName": m.Settings.UserName,
		"Password": m.Settings.Password,
	}
}

func (m *TeamAmericaClient) CreateHttpSearchHeaders() map[string]string {
	return map[string]string{
		"Content-Type":    "application/x-www-form-urlencoded",
		"Accept":          "*/*",
		"Accept-Encoding": "gzip, deflate",
	}
}

//Plugin APIs
func (m *TeamAmericaClient) SearchRequest(hotelSearchRequest *models.HotelSearchRequest) *models.HotelSearchResponse {
	//fmt.Printf("search request data = %+v\n", hotelSearchRequest)

	hotelSearchResponse := &models.HotelSearchResponse{}

	if CheckMaximumCapacity(hotelSearchRequest) /*CheckMaxNumberOfRooms(hotelSearchRequest) && CheckMaxNumberOfPax(hotelSearchRequest) && hotelSearchRequest.CheckTreshold(12)*/ {

		requests := SplitBatchSearchRequests(GroupSearchRequestsByCity(HbeToTeamAmericaHotelSearchRequests(hotelSearchRequest)))

		response := m.SendSearchRequests(requests)

		roomCxlResponses := []*TeamAmericaCancelPolicyResponse{}

		if hotelSearchRequest.Details && len(hotelSearchRequest.SpecificRoomRefs) > 0 {

			var productCodes []string
			for _, ref := range hotelSearchRequest.SpecificRoomRefs {

				var searchRoomRef SearchRoomRef
				err := json.Unmarshal([]byte(ref), &searchRoomRef)

				if err == nil {
					productCodes = append(productCodes, searchRoomRef.ProductCode)
				}
			}

			roomCxlResponses = m.SendCancelPolicyRequests(productCodes)
		}

		m.mapping_searchresponse_to_hbe(
			response,
			hotelSearchRequest,
			hotelSearchResponse,
			roomCxlResponses,
			//m.Log.StartLogScope(roomresutils.LogScopeRef{}),
		)
	}

	return hotelSearchResponse
}

func (m *TeamAmericaClient) MakeBooking(hbeBookingRequest *models.BookingRequest) *models.BookingResponse {

	bookRequest := &TeamAmericaBookReserveRequest{}
	makeBookingRequest(hbeBookingRequest, bookRequest)

	bookResponse := m.SendBookRequest(bookRequest, hbeBookingRequest)

	hbeBookingResponse := &models.BookingResponse{}

	roomCxlResponses := []*TeamAmericaCancelPolicyResponse{}

	items := bookRequest.Items
	if items != nil && len(items.NewItems) > 0 {
		//call room cxl policy request only when case 3
		var productCodes []string
		for _, item := range items.NewItems {
			productCodes = append(productCodes, item.ProductCode)
		}
		roomCxlResponses = m.SendCancelPolicyRequests(productCodes)
		//fmt.Printf("roomCxlResponses=%+v\n", roomCxlResponses)
	}

	m.mapping_bookresponse_to_hbe(bookResponse, hbeBookingRequest, hbeBookingResponse, roomCxlResponses)
	hbeBookingResponse.BookingLog = roomresutils.GenerateProviderBookingGenericJsonFromObject(bookResponse)

	return hbeBookingResponse
}

func (m *TeamAmericaClient) CancelBooking(hbeBookingCancelRequest *models.BookingCancelRequest) *models.BookingCancelResponse {

	bookCancelRequest := &TeamAmericaCancelReservationRequest{}
	bookCancelRequest.ReservationNumber = hbeBookingCancelRequest.Ref

	bookCancelResponse := m.SendCancelReservationRequest(bookCancelRequest, hbeBookingCancelRequest)

	hbeBookingCancelResponse := &models.BookingCancelResponse{}

	mapping_cancelresponse_to_hbe(bookCancelResponse, hbeBookingCancelResponse)

	return hbeBookingCancelResponse
}

func (m *TeamAmericaClient) GetRoomCxl(roomCxlRequest *models.RoomCxlRequest) *models.RoomCxlResponse {
	roomCancelRequest := &TeamAmericaCancelPolicyRequest{}
	roomRef := &RoomRef{}
	err := json.Unmarshal([]byte(roomCxlRequest.RoomRef), roomRef)
	if err != nil {
		return nil
	}
	roomCancelRequest.ProductCode = roomRef.ProductCode

	roomCancelResponse := m.SendCancelPolicyRequest(roomCancelRequest)

	hbeRoomCancelResponse := &models.RoomCxlResponse{}

	mapping_roomcancelresponse_to_hbe(roomCancelResponse, hbeRoomCancelResponse, roomRef.ProductDate)

	return hbeRoomCancelResponse
}

func (m *TeamAmericaClient) Init() {

}

func (m *TeamAmericaClient) SendSearchRequests(searchRequests []*TeamAmericaHotelSearchRequest) *TeamAmericaHotelSearchResponse {

	//var requestChannel chan *AvailabilityResponse = make(chan *AvailabilityResponse)
	closableChannel := roomresutils.NewClosableChannel()

	var responses []*TeamAmericaHotelSearchResponse

	var i int = 0
	var maxBatches int = m.NumberOfThreads

	if len(searchRequests) < maxBatches {
		maxBatches = len(searchRequests)
	}

	for i < maxBatches {
		go m.SendSearchRequestChannel(closableChannel, searchRequests[i])
		i++
	}

	for len(responses) < len(searchRequests) {

		exit := false

		select {
		case response := <-closableChannel.Channel:

			if response == nil {
				responses = append(responses, nil)
			} else {
				responses = append(responses, response.(*TeamAmericaHotelSearchResponse))
			}

		case <-time.After(time.Second * 20):
			exit = true
			closableChannel.Close()
			break
		}

		if exit {
			break
		}

		if i < len(searchRequests) {
			go m.SendSearchRequestChannel(closableChannel, searchRequests[i])
			i++
		}
	}

	combinedSearchResponse := &TeamAmericaHotelSearchResponse{HotelSearchResponse: &HotelSearchResponse{
		HotelDatas: []*HotelData{},
	}}

	for _, response := range responses {

		if response != nil && response.HotelSearchResponse.HotelDatas != nil {
			combinedSearchResponse.HotelSearchResponse.HotelDatas =
				append(
					combinedSearchResponse.HotelSearchResponse.HotelDatas,
					response.HotelSearchResponse.HotelDatas...,
				)
		}
	}

	return combinedSearchResponse
}

func (m *TeamAmericaClient) SendSearchRequestChannel(closableChannel *roomresutils.ClosableChannel, searchRequest *TeamAmericaHotelSearchRequest) {

	defer func() {
		if err := recover(); err != nil {

			fmt.Printf("SendSearchRequestChannel Error : %+v\n", err)

			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	searchResponse := m.SendSearchRequest(searchRequest)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- searchResponse
	})
}

func (m *TeamAmericaClient) SendSearchRequest(searchRequest *TeamAmericaHotelSearchRequest) *TeamAmericaHotelSearchResponse {
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := NewIntegrationHttp(m.Settings.BaseEndPoint, m.CreateHttpHeaders())

	searchRequest.UserName = m.Settings.UserName
	searchRequest.Password = m.Settings.Password

	fullRequestData := TeamAmericaRequest{
		SoapBody: &SoapBody{
			BodyData: searchRequest,
		},
		SoapEnv:    "http://schemas.xmlsoap.org/soap/envelope/",
		Xsd:        "http://www.wso2.org/php/xsd",
		SoapHeader: &SoapHeader{},
	}

	xmlStr, _ := xml.Marshal(fullRequestData)

	logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendSearchRequest - request data", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, xmlStr))

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          []byte(xmlStr),
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - requested data", fmt.Sprintf("%s", xmlStr))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - response error", httpResponse.Err.Error())

		return nil
	}

	logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendSearchRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))

	var fullResponse *SearchResponse

	decoder := xml.NewDecoder(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&fullResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - deserialization", fmt.Sprintf("%s", xmlStr))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - deserialization", errResponse.Error())
		return nil
	}

	searchResponse := fullResponse.SoapBody

	//setting compound hotelId
	cityCode := searchRequest.CityCode
	productCode := searchRequest.ProductCode

	for _, hotel := range searchResponse.HotelSearchResponse.HotelDatas {
		hotel.CompoundHotelId = fmt.Sprintf("%d|%s|%s", hotel.TeamVendorID, cityCode, productCode)
	}
	return searchResponse
}

func (m *TeamAmericaClient) SendCancelReservationRequest(cancelRequest *TeamAmericaCancelReservationRequest, hbeBookingCancelRequest *models.BookingCancelRequest) *TeamAmericaCancelReservationResponse {
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := NewIntegrationHttp(m.Settings.BaseEndPoint, m.CreateHttpHeaders())

	cancelRequest.UserName = m.Settings.UserName
	cancelRequest.Password = m.Settings.Password

	fullRequestData := TeamAmericaRequest{
		SoapBody: &SoapBody{
			BodyData: cancelRequest,
		},
		SoapEnv:    "http://schemas.xmlsoap.org/soap/envelope/",
		Xsd:        "http://www.wso2.org/php/xsd",
		SoapHeader: &SoapHeader{},
	}

	xmlStr, _ := xml.Marshal(fullRequestData)

	logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendCancelReservationRequest - serialization", string(xmlStr))

	m.ProviderlogRepository.CreateLogRecord(TaProviderId, repository.ProviderLogType_BookingCancelRequest, hbeBookingCancelRequest.InternalRef, string(xmlStr))

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          []byte(xmlStr),
		})

	m.ProviderlogRepository.CreateLogRecord(TaProviderId, repository.ProviderLogType_BookingCancelResponse, hbeBookingCancelRequest.InternalRef, string(httpResponse.ResponseBody))

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCancelReservationRequest - requested data", fmt.Sprintf("%s", xmlStr))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCancelReservationRequest - response error", httpResponse.Err.Error())
		return nil
	}

	logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendCancelReservationRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	var fullResponse *CancelReservationResponse

	decoder := xml.NewDecoder(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&fullResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCancelReservationRequest - deserialization", fmt.Sprintf("%s", xmlStr))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCancelReservationRequest - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCancelReservationRequest - deserialization", errResponse.Error())
		return nil
	}

	responseBody := fullResponse.SoapBody
	return responseBody
}

func (m *TeamAmericaClient) SendBookRequest(bookRequest *TeamAmericaBookReserveRequest, hbeBookingRequest *models.BookingRequest) *TeamAmericaBookReserveResponse {
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := NewIntegrationHttp(m.Settings.BaseEndPoint, m.CreateHttpHeaders())

	bookRequest.UserName = m.Settings.UserName
	bookRequest.Password = m.Settings.Password

	fullRequestData := TeamAmericaRequest{
		SoapBody: &SoapBody{
			BodyData: bookRequest,
		},
		SoapEnv:    "http://schemas.xmlsoap.org/soap/envelope/",
		Xsd:        "http://www.wso2.org/php/xsd",
		SoapHeader: &SoapHeader{},
	}

	xmlStr, _ := xml.Marshal(fullRequestData)

	logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendBookRequest - serialization", string(xmlStr))

	m.ProviderlogRepository.CreateLogRecord(TaProviderId, repository.ProviderLogType_BookingMakeRequest, hbeBookingRequest.InternalRef, string(xmlStr))

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          []byte(xmlStr),
		})

	m.ProviderlogRepository.CreateLogRecord(TaProviderId, repository.ProviderLogType_BookingMakeResponse, hbeBookingRequest.InternalRef, string(httpResponse.ResponseBody))

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookRequest - requested data", fmt.Sprintf("%s", xmlStr))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookRequest - response error", httpResponse.Err.Error())
		return nil
	}
	logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendBookRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))

	var fullResponse *BookReserveResponse

	decoder := xml.NewDecoder(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&fullResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookRequest - deserialization", fmt.Sprintf("%s", xmlStr))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookRequest - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookRequest - deserialization", errResponse.Error())
		return nil
	}

	bookResponse := fullResponse.SoapBody
	bookResponse.RequestString = fmt.Sprintf("%s", xmlStr)
	bookResponse.ResponseString = fmt.Sprintf("%s", httpResponse.ResponseBody)
	return bookResponse
}

func (m *TeamAmericaClient) SendCancelPolicyRequest(cancelPolicyRequest *TeamAmericaCancelPolicyRequest) *TeamAmericaCancelPolicyResponse {
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := NewIntegrationHttp(m.Settings.BaseEndPoint, m.CreateHttpHeaders())

	cancelPolicyRequest.UserName = m.Settings.UserName
	cancelPolicyRequest.Password = m.Settings.Password

	fullRequestData := TeamAmericaRequest{
		SoapBody: &SoapBody{
			BodyData: cancelPolicyRequest,
		},
		SoapEnv:    "http://schemas.xmlsoap.org/soap/envelope/",
		Xsd:        "http://www.wso2.org/php/xsd",
		SoapHeader: &SoapHeader{},
	}

	xmlStr, _ := xml.Marshal(fullRequestData)

	logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendCancelPolicyRequest - serialization", string(xmlStr))

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          []byte(xmlStr),
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCancelPolicyRequest - requested data", fmt.Sprintf("%s", xmlStr))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCancelPolicyRequest - response error", httpResponse.Err.Error())
		return nil
	}
	logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendCancelPolicyRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))

	fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	var fullResponse *CancelPolicyResponse

	decoder := xml.NewDecoder(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&fullResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCancelPolicyRequest - deserialization", fmt.Sprintf("%s", xmlStr))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCancelPolicyRequest - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendCancelPolicyRequest - deserialization", errResponse.Error())
		return nil
	}

	response := fullResponse.SoapBody

	//allocate productCode
	response.CancellationPolicyResponse.ProductCode = cancelPolicyRequest.ProductCode

	return response
}

func (m *TeamAmericaClient) SendCancelPolicyRequests(searchRequests []string) []*TeamAmericaCancelPolicyResponse {

	//var requestChannel chan *AvailabilityResponse = make(chan *AvailabilityResponse)
	closableChannel := roomresutils.NewClosableChannel()

	var responses []*TeamAmericaCancelPolicyResponse

	var i int = 0
	var maxBatches int = m.NumberOfThreads

	if len(searchRequests) < maxBatches {
		maxBatches = len(searchRequests)
	}

	for i < maxBatches {
		go m.SendCancelPolicyRequestChannel(closableChannel, searchRequests[i])
		i++
	}

	for len(responses) < len(searchRequests) {

		exit := false

		select {
		case response := <-closableChannel.Channel:
			responses = append(responses, response.(*TeamAmericaCancelPolicyResponse))
		case <-time.After(time.Second * 20):
			exit = true
			closableChannel.Close()
			break
		}

		if exit {
			break
		}

		if i < len(searchRequests) {
			go m.SendCancelPolicyRequestChannel(closableChannel, searchRequests[i])
			i++
		}
	}

	return responses
}

func (m *TeamAmericaClient) SendCancelPolicyRequestChannel(closableChannel *roomresutils.ClosableChannel, searchRequest string) {

	defer func() {
		if err := recover(); err != nil {

			fmt.Printf("SendSearchRequestChannel Error : %+v\n", err)

			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	searchResponse := m.SendCancelPolicyRequest(&TeamAmericaCancelPolicyRequest{
		ProductCode: searchRequest,
	})

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- searchResponse
	})
}

func (m *TeamAmericaClient) CancelBookingConfirm(bookingCancelConfirmationRequest *models.BookingCancelConfirmationRequest) *models.BookingCancelConfirmationResponse {
	return nil
}

func (m *TeamAmericaClient) GetBookingInfo(request *models.BookingInfoRequest) *models.BookingInfoResponse {

	bookingDetailRequest := &TeamAmericaRetrieveReservationRequest{
		ReservationNumber: request.BookingId,
	}

	bookInfoResponse := m.SendBookingDetailRequest(bookingDetailRequest)

	hbeBookingInfoResponse := &models.BookingInfoResponse{}

	if bookInfoResponse.ReservationInformation != nil {
		booking := bookInfoResponse.ReservationInformation

		detail, _ := json.Marshal(booking)
		checkIn := ConvertToDate2(booking.BookItems[0].ItemDate)
		checkOut := checkIn.AddDate(0, 0, ConvertStringToInt(booking.BookItems[0].NumberOfNights))
		guests := []*models.Guest{}
		if booking.Passengers != nil && len(booking.Passengers) > 0 {
			for _, guest := range booking.Passengers {
				guests = append(guests, &models.Guest{
					FirstName: guest.FirstName,
					LastName:  guest.FamilyName,
					Age:       guest.Age,
				})
			}
		}
		hbeBookingInfoResponse = &models.BookingInfoResponse{
			HotelSupplierId: booking.BookingAgentReferenceNumber,
			BookingId:       booking.ReservationNumber,
			Status:          booking.ReservationStatus,
			CheckIn:         checkIn.Format(IsoLayout),
			CheckOut:        checkOut.Format(IsoLayout),
			TotalAmount:     booking.TotalResNetPrice,
			Guests:          guests,
			Detail:          string(detail),
		}
	}

	return hbeBookingInfoResponse
}

func (m *TeamAmericaClient) ListBookingReport(request *models.BookingReportRequest) *models.BookingReportResponse {

	reportRequest := mapping_hbe_to_bookinglistrequest(request)

	response := m.SendBookingReportRequest(reportRequest)

	bookingDetailRequests := []*TeamAmericaRetrieveReservationRequest{}
	for _, book := range response.BookingReportInfo.Reservations {
		bookingDetailRequest := &TeamAmericaRetrieveReservationRequest{
			ReservationNumber: book.ReservationNumber,
		}
		bookingDetailRequests = append(bookingDetailRequests, bookingDetailRequest)
	}

	bookingDetailResponses := m.SendBookingDetailRequests(bookingDetailRequests)
	bookingReportResponse := &models.BookingReportResponse{}

	mapping_bookingreport_to_hbe(
		bookingDetailResponses,
		request,
		bookingReportResponse,
	)

	return bookingReportResponse
}

func (m *TeamAmericaClient) SendSpecialRequest(bookingSpecialRequestRequest *models.BookingSpecialRequestRequest) *models.BookingSpecialRequestResponse {
	return nil
}
func (m *TeamAmericaClient) FindBookingInfo(request *models.FindBookingInfoRequest) *models.BookingInfoResponse {
	return &models.BookingInfoResponse{HotelPhoneNumber: ""}
}
