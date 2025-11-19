package dida

import (
	"encoding/json"
	"fmt"
	"roomres/action/hotelprovidercontent"
	"roomres/hbemodels/models"
	repository "roomres/repository"
	roomresutils "roomres/utils"

	. "github.com/ahmetb/go-linq"
)

type DidaSettings struct {
	HotelsPerBatch  int `json:"HotelsPerBatch"`
	NumberOfThreads int `json:"NumberOfThreads"`
	SmartTimeout    int `json:"SmartTimeout"`

	ClientID                     string `json:"ClientID"`
	LicenseKey                   string `json:"LicenseKey"`
	SearchBookingEndPoint        string `json:"SearchBookingEndPoint"`
	CreateBookingEndPoint        string `json:"CreateBookingEndPoint"`
	CancelBookingEndpoint        string `json:"CancelBookingEndpoint"`
	CancelBookingConfirmEndpoint string `json:"CancelBookingConfirmEndpoint"`
	PriceSearchEndPoint          string `json:"PriceSearchEndPoint"`
	PriceConfirmEndPoint         string `json:"PriceConfirmEndPoint"`

	UserName string `json:"UserName"`
	Password string `json:"SecretKey"`

	CountryCode string `json:"CountryCode"`
	Currency    string `json:"Currency"`
	Language    string `json:"Language"`

	CreditCardInfo *models.CreditCardInfo `json:"CreditCard"`
}

type DidaClient struct {
	HotelsPerBatch  int
	NumberOfThreads int
	SmartTimeout    int

	ClientID   string
	LicenseKey string

	SearchBookingEndPoint        string
	CreateBookingEndPoint        string
	CancelBookingEndpoint        string
	CancelBookingConfirmEndpoint string
	PriceSearchEndPoint          string
	PriceConfirmEndPoint         string

	ProfileCurrency    string
	ProfileUserCountry string
	ProfileLanguage    string

	CreditCardInfo *models.CreditCardInfo

	CommissionProvider models.ICommissionProvider
	RepositoryFactory  *repository.RepositoryFactory

	ProviderlogRepository repository.IProviderlogRepository

	Log roomresutils.ILog

	HotelProviderContentAction *hotelprovidercontent.HotelProviderContentAction
}

func NewHotelBookingProvider(hotelProviderSettings *models.HotelProviderSettings, logging roomresutils.ILog, hotelProviderContentAction *hotelprovidercontent.HotelProviderContentAction) *DidaClient {
	var didaSettings DidaSettings
	err := json.Unmarshal([]byte(hotelProviderSettings.Metadata), &didaSettings)
	if err != nil {
		fmt.Printf("Error : Agoda settings : %s, %s", hotelProviderSettings.Metadata, err)
	}

	didaClient := &DidaClient{

		Log: logging,

		SearchBookingEndPoint:        didaSettings.SearchBookingEndPoint,
		CreateBookingEndPoint:        didaSettings.CreateBookingEndPoint,
		CancelBookingEndpoint:        didaSettings.CancelBookingEndpoint,
		CancelBookingConfirmEndpoint: didaSettings.CancelBookingConfirmEndpoint,
		PriceSearchEndPoint:          didaSettings.PriceSearchEndPoint,
		PriceConfirmEndPoint:         didaSettings.PriceConfirmEndPoint,

		ProfileCurrency:    didaSettings.Currency,
		ProfileUserCountry: didaSettings.CountryCode,
		ProfileLanguage:    didaSettings.Language,
		CreditCardInfo:     didaSettings.CreditCardInfo,

		ClientID:           didaSettings.ClientID,
		LicenseKey:         didaSettings.LicenseKey,
		HotelsPerBatch:     didaSettings.HotelsPerBatch,
		NumberOfThreads:    didaSettings.NumberOfThreads,
		SmartTimeout:       didaSettings.SmartTimeout,
		CommissionProvider: hotelProviderSettings.CommissionProvider,
		RepositoryFactory:  hotelProviderSettings.RepositoryFactory,

		ProviderlogRepository: hotelProviderSettings.RepositoryFactory.CreateProviderlogRepository(),

		HotelProviderContentAction: hotelProviderContentAction,
	}

	return didaClient
}

func (m *DidaClient) GetProviderName() string {

	return "Dida"
}

func (m *DidaClient) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "application/json",
	}
}

func (m *DidaClient) NewSearchRequest(hotelSearchRequest *models.HotelSearchRequest) *PriceSearchRequest {

	searchRequest := &PriceSearchRequest{}
	searchRequest.Nationality = m.ProfileUserCountry
	searchRequest.Currency = m.ProfileCurrency

	return searchRequest
}

func (m *DidaClient) NewSearchBookingRequest() *SearchBookingRequest {

	searchBookingRequest := &SearchBookingRequest{
		SearchBy: &SearchBy{},
	}

	return searchBookingRequest
}

func (m *DidaClient) Init() {

}

func (m *DidaClient) SearchRequest(hotelSearchRequest *models.HotelSearchRequest) *models.HotelSearchResponse {

	if hotelSearchRequest.Details {
		if len(hotelSearchRequest.HotelIds) > 1 {
			return nil
		}

		hotelSearchResponse := &models.HotelSearchResponse{}

		// hotelIds := getHotelIds(hotelSearchRequest)

		if hotelSearchRequest.SpecificRoomRefs != nil {

			priceConfirmRequest := &PriceConfirmRequest{}
			m.mapping_hbe_search_checkratesrequest(hotelSearchRequest, priceConfirmRequest)

			priceSearchResponse := m.SendCheckRateRequest(priceConfirmRequest, "")

			hotelSearchResponse := &models.HotelSearchResponse{}
			m.mapping_searchresponsedetail_to_hbe(m.Log, priceSearchResponse, hotelSearchRequest, hotelSearchResponse)

			return hotelSearchResponse
		} else {

			request := m.NewSearchRequest(hotelSearchRequest)

			request.CommonHeader.Header = &Header{
				ClientID:   m.ClientID,
				LicenseKey: m.LicenseKey,
			}

			mapping_hbe_to_searchrequest(hotelSearchRequest, request)
			requests := m.SplitSearchRequests(request)
			response := m.SendSearchRequests(requests)

			if hotelSearchRequest.UserId == 503 || hotelSearchRequest.UserId == 107 {

				requestData, _ := json.Marshal(request)
				m.Log.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendSearchRequest Dmitry - request data", fmt.Sprintf("%s", string(requestData)))

				responseData, _ := json.Marshal(response)
				m.Log.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendSearchRequest Dmitry - response data", fmt.Sprintf("%s", string(responseData)))
			}

			m.mapping_searchresponsedetail_to_hbe(m.Log, response, hotelSearchRequest, hotelSearchResponse)

			return hotelSearchResponse
		}
	} else {

		request := m.NewSearchRequest(hotelSearchRequest)
		request.CommonHeader.Header = &Header{
			ClientID:   m.ClientID,
			LicenseKey: m.LicenseKey,
		}

		mapping_hbe_to_searchrequest(hotelSearchRequest, request)

		//data, _ := json.Marshal(request)
		//fmt.Println("hotelSearch request:", string(data))

		requests := m.SplitSearchRequests(request)
		response := m.SendSearchRequests(requests)

		hotelSearchResponse := &models.HotelSearchResponse{}
		mapping_searchresponse_to_hbe(response, hotelSearchRequest, hotelSearchResponse)
		//fmt.Println("hotelSearchResponse:", hotelSearchResponse)
		return hotelSearchResponse
	}
}

func (m *DidaClient) MakeBooking(hotelBookingRequest *models.BookingRequest) *models.BookingResponse {

	data, _ := json.Marshal(hotelBookingRequest)
	fmt.Println("booking request data", string(data))

	priceConfirmRequest := &PriceConfirmRequest{}

	m.mapping_hbe_to_checkraterequest(hotelBookingRequest, priceConfirmRequest)

	priceSearchResponse := m.SendCheckRateRequest(priceConfirmRequest, hotelBookingRequest.InternalRef)

	if priceSearchResponse != nil && priceSearchResponse.PriceSearchResponseSuccess != nil && priceSearchResponse.PriceSearchResponseSuccess.PriceDetails != nil &&
		len(priceSearchResponse.PriceSearchResponseSuccess.PriceDetails.HotelList) > 0 &&
		len(priceSearchResponse.PriceSearchResponseSuccess.PriceDetails.HotelList[0].RatePlanList) > 0 &&
		len(priceSearchResponse.PriceSearchResponseSuccess.PriceDetails.HotelList[0].RatePlanList[0].RatePlanID) > 0 {

		rateKey := priceSearchResponse.PriceSearchResponseSuccess.PriceDetails.HotelList[0].RatePlanList[0].RatePlanID
		clientReference := priceSearchResponse.PriceSearchResponseSuccess.PriceDetails.ReferenceNo
		for _, room := range hotelBookingRequest.Hotel.Rooms {
			room.Ref = rateKey
			//rateKey = rateKey
		}

		bookRequest := &CreateBookingRequest{}
		m.makeBookingRequest(hotelBookingRequest, bookRequest, clientReference)

		bookResponse := m.SendBookRequest(bookRequest)

		didaBookingResponse := &models.BookingResponse{}

		m.mapping_bookresponse_to_hbe(bookResponse, hotelBookingRequest, didaBookingResponse)
		didaBookingResponse.BookingLog = roomresutils.GenerateProviderBookingGenericJsonFromObject(bookResponse)

		return didaBookingResponse

	} else {

		bookingResponse := &models.BookingResponse{}

		bookingResponse.BookingStatus = models.BookingStatusFailedRestartEnum
		bookingResponse.ErrorMessages = []*models.ErrorMessage{
			&models.ErrorMessage{Message: "Check Rates is not available"}}

		return bookingResponse
	}
}

func (m *DidaClient) NewCancelRequest() *CancelBookingRequest {
	cancelRequest := &CancelBookingRequest{}
	return cancelRequest
}

func (m *DidaClient) CancelBooking(bookingCancelRequest *models.BookingCancelRequest) *models.BookingCancelResponse {

	cancelResponse := m.SendCancelRequest(bookingCancelRequest)

	hbeCancelResponse := &models.BookingCancelResponse{}

	fmt.Printf("cancelResponse = %+v\n", cancelResponse)
	mapping_cancelresponse_to_hbe(cancelResponse, bookingCancelRequest, hbeCancelResponse)

	bookingCancelConfirmationRequest := &models.BookingCancelConfirmationRequest{
		Ref:       hbeCancelResponse.Ref,
		CancelRef: hbeCancelResponse.CancelRef,
	}

	bookingCancelConfirmationResponse := m.CancelBookingConfirm(bookingCancelConfirmationRequest)

	if bookingCancelConfirmationResponse.Status == "200" {
		return hbeCancelResponse
	} else {
		return &models.BookingCancelResponse{
			Status:        bookingCancelConfirmationResponse.Status,
			ErrorMessages: bookingCancelConfirmationResponse.ErrorMessages,
		}
	}
}

func (m *DidaClient) CancelBookingConfirm(bookingCancelConfirmationRequest *models.BookingCancelConfirmationRequest) *models.BookingCancelConfirmationResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	cancelConfirmationRequest := &CancelBookingConfirmRequest{}

	cancelConfirmationRequest.CommonHeader.Header = &Header{
		ClientID:   m.ClientID,
		LicenseKey: m.LicenseKey,
	}

	mapping_hbe_to_cancelconfirmationrequest(bookingCancelConfirmationRequest, cancelConfirmationRequest)

	httpClient := roomresutils.NewIntegrationHttp(m.CancelBookingConfirmEndpoint, m.CreateHttpHeaders())

	requestData, err := json.Marshal(cancelConfirmationRequest)

	if err != nil {

		logScope.LogEvent(roomresutils.EventTypeError, "CancelBookingConfirm - serialization", fmt.Sprintf("%v", cancelConfirmationRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "CancelBookingConfirm - serialization", err.Error())
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "CancelBookingConfirm - request data", fmt.Sprintf("%s", requestData))
	}

	m.ProviderlogRepository.CreateLogRecord(DidaProviderId, repository.ProviderLogType_BookingCancelConfirmationRequest, bookingCancelConfirmationRequest.InternalRef, string(requestData))

	responseData, errResponse := httpClient.Send(requestData)

	m.ProviderlogRepository.CreateLogRecord(DidaProviderId, repository.ProviderLogType_BookingCancelConfirmationResponse, bookingCancelConfirmationRequest.InternalRef, string(responseData))

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "CancelBookingConfirm - response data", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {

		logScope.LogEvent(roomresutils.EventTypeError, "CancelBooking - request", fmt.Sprintf("%v", cancelConfirmationRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "CancelBooking - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "CancelBooking - request", errResponse.Error())
	}

	var cancelConfirmationResponse *CancelBookingConfirmResponse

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

func (m *DidaClient) SendSpecialRequest(specialRequestRequest *models.BookingSpecialRequestRequest) *models.BookingSpecialRequestResponse {

	return nil
}

func (m *DidaClient) GetRoomCxl(roomCxlRequest *models.RoomCxlRequest) *models.RoomCxlResponse {

	return nil
}

func (m *DidaClient) GetBookingInfo(request *models.BookingInfoRequest) *models.BookingInfoResponse {

	searchBookingRequest := m.NewSearchBookingRequest()

	searchBookingRequest.CommonHeader.Header = &Header{
		ClientID:   m.ClientID,
		LicenseKey: m.LicenseKey,
	}

	searchBookingRequest.SearchBy = &SearchBy{
		BookingID: request.BookingId,
	}

	response := m.SendSearchBooking(searchBookingRequest)
	fmt.Printf("bookings = %d\n", len(response.SearchBookingResponseSuccess.BookingDetailsList))

	var bookings []*BookingDetail
	//find a booking by tag
	From(response.SearchBookingResponseSuccess.BookingDetailsList).WhereT(func(booking *BookingDetail) bool {
		return booking.BookingID == request.BookingId
	}).ToSlice(&bookings)

	bookingInfoResponse := &models.BookingInfoResponse{}

	if len(bookings) == 0 {
		return nil
	}

	booking := bookings[0]

	if len(bookings) > 0 {

		bookingInfoResponse.BookingId = booking.BookingID
		bookingInfoResponse.TotalAmount = booking.TotalPrice
		bookingInfoResponse.Status = GetDidaStatus(booking.Status)
		bookingInfoResponse.CheckIn = booking.CheckInDate
		bookingInfoResponse.CheckOut = booking.CheckOutDate
		bookingInfoResponse.RoomsNo = booking.NumOfRooms
		bookingInfoResponse.Hotel = booking.Hotel.HotelName
		bookingInfoResponse.HotelId = ConvertIntToString(booking.Hotel.HotelID)
		bookingInfoResponse.BookNowPayLaterDate = booking.OrderDate
		bookingInfoResponse.Country = m.ProfileUserCountry
		bookingInfoResponse.Currency = m.ProfileCurrency

		if booking.Hotel != nil {
			detail, _ := json.Marshal(booking)
			bookingInfoResponse.Detail = string(detail)
		}
		for _, guest := range booking.GuestList {

			if len(guest.GuestInfos) > 0 {
				for _, guestInfo := range guest.GuestInfos {
					bookingInfoResponse.Guests = append(bookingInfoResponse.Guests, &models.Guest{
						IsAdult:   guestInfo.IsAdult,
						FirstName: guestInfo.Name.First,
						LastName:  guestInfo.Name.Last,
					})
				}
			}
		}

		bookingInfoResponse.Contact = &models.Guest{
			FirstName: booking.Contact.Name.First,
			LastName:  booking.Contact.Name.Last,
			Email:     booking.Contact.Email,
			Phone:     booking.Contact.Phone,
		}

		return bookingInfoResponse
	} else {
		return nil
	}
}

func (m *DidaClient) FindBookingInfo(request *models.FindBookingInfoRequest) *models.BookingInfoResponse {

	searchBookingRequest := m.NewSearchBookingRequest()

	searchBookingRequest.CommonHeader.Header = &Header{
		ClientID:   m.ClientID,
		LicenseKey: m.LicenseKey,
	}

	searchBookingRequest.SearchBy = &SearchBy{
		BookingID: request.RoomResBookingId,
	}

	response := m.SendSearchBooking(searchBookingRequest)
	fmt.Printf("bookings = %d\n", len(response.SearchBookingResponseSuccess.BookingDetailsList))

	var bookings []*BookingDetail
	//find a booking by tag
	From(response.SearchBookingResponseSuccess.BookingDetailsList).WhereT(func(booking *BookingDetail) bool {
		return booking.BookingID == request.RoomResBookingId
	}).ToSlice(&bookings)

	return &models.BookingInfoResponse{HotelPhoneNumber: ""}
}

func (m *DidaClient) NewBookingListRequest() *BookingListRequest {

	bookingListRequest := &BookingListRequest{
		DateRange: &BookingListDateRange{},
	}

	return bookingListRequest
}

func (m *DidaClient) ListBookingReport(request *models.BookingReportRequest) *models.BookingReportResponse {

	searchBookingRequest := m.NewSearchBookingRequest()

	searchBookingRequest.CommonHeader.Header = &Header{
		ClientID:   m.ClientID,
		LicenseKey: m.LicenseKey,
	}

	mapping_hbe_bookinglistrequest(request, searchBookingRequest)

	response := m.SendSearchBooking(searchBookingRequest)
	fmt.Printf("bookings = %d\n", len(response.SearchBookingResponseSuccess.BookingDetailsList))
	//time.Sleep(time.Second)

	bookingDetailsResponses := []*BookingDetail{}

	for _, item := range response.SearchBookingResponseSuccess.BookingDetailsList {
		bookingDetailsResponses = append(bookingDetailsResponses, item)
	}

	hbeResponse := &models.BookingReportResponse{}

	m.mapping_bookinglistresponse_hbe(bookingDetailsResponses, hbeResponse)

	return hbeResponse
}
