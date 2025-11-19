package ean

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	repository "roomres/repository"
	roomresutils "roomres/utils"
	"strconv"

	//"strconv"

	//. "github.com/ahmetb/go-linq"

	uuid "github.com/satori/go.uuid"
)

type EanClientSettings struct {
	CreditCardType            string
	CreditCardNumber          string
	CreditCardIdentifier      string
	CreditCardExpirationMonth string
	CreditCardExpirationYear  string
	Address1                  string
	City                      string
	StateProvinceCode         string
	CountryCode               string
	PostalCode                string

	BookingEndPoint string `json:"BOOKING_ENDPOINT"`
}

type EanClient struct {
	ProviderId      int
	HotelsPerBatch  int
	NumberOfThreads int

	UserName        string
	SiteId          string
	ApiKey          string
	SecretKey       string
	ProfileCurrency string

	SearchEndPoint string

	Settings *EanClientSettings

	CommissionProvider models.ICommissionProvider
	RepositoryFactory  *repository.RepositoryFactory

	Log roomresutils.ILog
}

func (m *EanClient) GetProviderName() string {
	if m.ProviderId == EanProviderId {
		return "EAN"
	} else if m.ProviderId == EanPackageProviderId {
		return "EAN PKG"
	}

	return fmt.Sprintf("UNDEFINED %d", m.ProviderId)
}

func (m *EanClient) NewHotelListByGeoCodesRequest() *HotelListByGeoCodesRequest {

	hotelListByGeoCodesRequest := &HotelListByGeoCodesRequest{}

	hotelListByGeoCodesRequest.SiteId = m.SiteId
	hotelListByGeoCodesRequest.ApiKey = m.ApiKey
	hotelListByGeoCodesRequest.SecretKey = m.SecretKey
	hotelListByGeoCodesRequest.CustomerSessionId = fmt.Sprintf("%s", uuid.Must(uuid.NewV4()))
	hotelListByGeoCodesRequest.CustomerIpAddress = ""
	hotelListByGeoCodesRequest.CustomerUserAgent = ""
	hotelListByGeoCodesRequest.CurrencyCode = m.ProfileCurrency

	return hotelListByGeoCodesRequest
}

func (m *EanClient) NewSearchRequest(hotelSearchRequest *models.HotelSearchRequest) *SearchRequest {

	searchRequest := &SearchRequest{}

	searchRequest.SiteId = m.SiteId
	searchRequest.ApiKey = m.ApiKey
	searchRequest.SecretKey = m.SecretKey
	searchRequest.CustomerSessionId = hotelSearchRequest.SessionId
	searchRequest.CustomerIpAddress = hotelSearchRequest.IpAddress
	searchRequest.CustomerUserAgent = hotelSearchRequest.UserAgent
	searchRequest.CurrencyCode = m.ProfileCurrency //hotelSearchRequest.CurrencyCode

	return searchRequest
}

func (m *EanClient) NewHotelRoomAvailabilityRequestBasic() *HotelRoomAvailabilityRequest {

	searchRequest := &HotelRoomAvailabilityRequest{}

	searchRequest.SiteId = m.SiteId
	searchRequest.ApiKey = m.ApiKey
	searchRequest.SecretKey = m.SecretKey
	searchRequest.CurrencyCode = m.ProfileCurrency //hotelSearchRequest.CurrencyCode

	return searchRequest
}

func (m *EanClient) NewHotelRoomAvailabilityRequest(hotelSearchRequest *models.HotelSearchRequest) *HotelRoomAvailabilityRequest {

	searchRequest := m.NewHotelRoomAvailabilityRequestBasic()

	searchRequest.CustomerSessionId = hotelSearchRequest.SessionId
	searchRequest.CustomerIpAddress = hotelSearchRequest.IpAddress
	searchRequest.CustomerUserAgent = hotelSearchRequest.UserAgent

	return searchRequest
}

func (m *EanClient) NewHotelRoomAvailabilityRequestByBookingRequest(bookingRequest *models.BookingRequest) *HotelRoomAvailabilityRequest {

	searchRequest := m.NewHotelRoomAvailabilityRequestBasic()

	searchRequest.CustomerSessionId = bookingRequest.SessionId
	searchRequest.CustomerIpAddress = bookingRequest.IpAddress
	searchRequest.CustomerUserAgent = bookingRequest.UserAgent

	return searchRequest
}

func (m *EanClient) NewItineraryInfoRequest(request *models.BookingInfoRequest) *ItineraryInfoRequest {

	itineraryInfoRequest := &ItineraryInfoRequest{}

	itineraryInfoRequest.SiteId = m.SiteId
	itineraryInfoRequest.ApiKey = m.ApiKey
	itineraryInfoRequest.SecretKey = m.SecretKey
	itineraryInfoRequest.CustomerSessionId = request.SessionId
	itineraryInfoRequest.CustomerIpAddress = request.IpAddress
	itineraryInfoRequest.CustomerUserAgent = request.UserAgent
	itineraryInfoRequest.CurrencyCode = m.ProfileCurrency

	return itineraryInfoRequest
}

func (m *EanClient) NewItineraryListRequest(request *models.BookingReportRequest) *ItineraryListRequest {

	itineraryRequest := &ItineraryListRequest{}

	itineraryRequest.SiteId = m.SiteId
	itineraryRequest.ApiKey = m.ApiKey
	itineraryRequest.SecretKey = m.SecretKey
	itineraryRequest.CustomerSessionId = request.SessionId
	itineraryRequest.CustomerIpAddress = request.IpAddress
	itineraryRequest.CustomerUserAgent = request.UserAgent
	itineraryRequest.CurrencyCode = m.ProfileCurrency
	itineraryRequest.CreationDateStart = request.BookingDateFrom.Format("01/02/2006")
	itineraryRequest.CreationDateEnd = request.BookingDateTo.Format("01/02/2006")
	itineraryRequest.MinorRev = "30"

	return itineraryRequest
}

func (m *EanClient) NewBookingRequest(request *models.BookingRequest) *BookingRequest {

	bookingRequest := &BookingRequest{}

	bookingRequest.SiteId = m.SiteId
	bookingRequest.ApiKey = m.ApiKey
	bookingRequest.SecretKey = m.SecretKey
	bookingRequest.CustomerSessionId = request.SessionId
	bookingRequest.CustomerIpAddress = request.IpAddress
	bookingRequest.CustomerUserAgent = request.UserAgent
	bookingRequest.CurrencyCode = m.ProfileCurrency //hotelSearchRequest.CurrencyCode

	return bookingRequest
}

func (m *EanClient) NewCancellationRequest(request *models.BookingCancelRequest) *CancellationRequest {

	cancellationRequest := &CancellationRequest{}

	cancellationRequest.SiteId = m.SiteId
	cancellationRequest.ApiKey = m.ApiKey
	cancellationRequest.SecretKey = m.SecretKey
	cancellationRequest.CustomerSessionId = request.SessionId
	cancellationRequest.CustomerIpAddress = request.IpAddress
	cancellationRequest.CustomerUserAgent = request.UserAgent
	cancellationRequest.CurrencyCode = m.ProfileCurrency

	return cancellationRequest
}

func (m *EanClient) SearchRequest(hotelSearchRequest *models.HotelSearchRequest) *models.HotelSearchResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	hotelSearchResponse := &models.HotelSearchResponse{}

	if hotelSearchRequest.Details {

		request := m.NewHotelRoomAvailabilityRequest(hotelSearchRequest)
		mapping_hbe_to_hotelavailabilityrequest(hotelSearchRequest, request)

		response := m.SendHotelRoomAvailabilityRequest(request)

		mapping_hotelavailabilityresponse_to_hbe(request, response, hotelSearchResponse)

	} else {

		request := m.NewSearchRequest(hotelSearchRequest)
		mapping_hbe_to_searchrequest(hotelSearchRequest, request)

		requests := m.SplitSearchRequests(request)
		response := m.SendSearchRequests(requests)

		mapping_searchresponse_to_hbe(response, hotelSearchRequest, hotelSearchResponse)
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" Hotels Requested/Returned:", fmt.Sprintf("%d - %d", len(hotelSearchRequest.HotelIds), len(hotelSearchResponse.Hotels)))
	}

	return hotelSearchResponse
}

func (m *EanClient) GetBookingInfo(request *models.BookingInfoRequest) *models.BookingInfoResponse {

	itineraryInfoRequest := m.NewItineraryInfoRequest(request)

	mapping_hbe_to_itineraryinforequest(request, itineraryInfoRequest)

	itineraryInfoResponse := m.GetItineraryInfo(itineraryInfoRequest)

	response := &models.BookingInfoResponse{}

	mapping_itineraryinfo_to_hbe(itineraryInfoResponse, response)

	return response
}

func (m *EanClient) GetItineraryInfo(request *ItineraryInfoRequest) *ItineraryInfoResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.SearchEndPoint, nil)

	requestedUrlParams := request.GenerateRequestedUrl()

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" Itinerary Info - request data", fmt.Sprintf("%s", requestedUrlParams))
	}

	httpResponse := httpClient.SendRequest(&roomresutils.IntegrationHttpRequest{Method: "GET", UrlParameters: requestedUrlParams, RequestBodySpecified: false})

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" Itinerary Info - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Itinerary Info - request", fmt.Sprintf("%s", requestedUrlParams))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Itinerary Info - request", httpResponse.Err.Error())
	}

	var response ItinerarInfoServiceResponse

	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&response)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Itinerary Info - deserialization", fmt.Sprintf("%v", request))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Itinerary Info - deserialization", fmt.Sprintf("%s", requestedUrlParams))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Itinerary Info - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Itinerary Info - deserialization", errResponse.Error())
	}

	return response.ItineraryInfoResponse
}

func (m *EanClient) GetItineraryList(request *ItineraryListRequest) *ItineraryListResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.SearchEndPoint, nil)

	requestedUrlParams := request.GenerateRequestedUrl()

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" Itinerary List - request data", fmt.Sprintf("%s", requestedUrlParams))
	}

	httpResponse := httpClient.SendRequest(&roomresutils.IntegrationHttpRequest{Method: "GET", UrlParameters: requestedUrlParams, RequestBodySpecified: false})

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" Itinerary List - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Itinerary List - request", fmt.Sprintf("%s", requestedUrlParams))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Itinerary List - request", httpResponse.Err.Error())
	}

	var response ItinerarListServiceResponse

	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&response)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Itinerary List - deserialization", fmt.Sprintf("%v", request))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Itinerary List - deserialization", fmt.Sprintf("%s", requestedUrlParams))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Itinerary List - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Itinerary List - deserialization", errResponse.Error())
	}

	return response.ItineraryListResponse
}

func (m *EanClient) CancelBooking(bookingCancelRequest *models.BookingCancelRequest) *models.BookingCancelResponse {

	hbeResponse := &models.BookingCancelResponse{}

	cancellationRequest := m.NewCancellationRequest(bookingCancelRequest)

	roomConfirmRefs := bookingCancelRequest.RoomConfirmationRefs

	for _, roomConfirmRef := range roomConfirmRefs {

		bookingCancelRequest.RoomConfirmationRefs = []string{roomConfirmRef}

		mapping_hbe_to_cancellationrequest(bookingCancelRequest, cancellationRequest)

		response := m.SendCancelBooking(cancellationRequest)

		if response == nil || response.HotelRoomCancellationResponse == nil || response.HotelRoomCancellationResponse.CancellationNumber == "" {

			hbeResponse.Status = "Failed"

			return hbeResponse
		}

		hbeResponse.RoomCancelRefs = append(hbeResponse.RoomCancelRefs, response.HotelRoomCancellationResponse.CancellationNumber)
	}

	hbeResponse.Status = "200"

	return hbeResponse
}

func (m *EanClient) SendCancelBooking(cancellationRequest *CancellationRequest) *CancellationResponse {
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.SearchEndPoint, nil)

	requestedUrlParams := cancellationRequest.GenerateRequestedUrl()

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" Cancellation Request - request data", fmt.Sprintf("%s", requestedUrlParams))
	}

	httpResponse := httpClient.SendRequest(&roomresutils.IntegrationHttpRequest{Method: "GET", UrlParameters: requestedUrlParams, RequestBodySpecified: false})

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" Cancellation Request - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Cancellation Request - request", fmt.Sprintf("%s", requestedUrlParams))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Cancellation Request - request", httpResponse.Err.Error())
	}

	var response CancellationResponse

	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&response)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Itinerary Info - deserialization", fmt.Sprintf("%v", cancellationRequest))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Itinerary Info - deserialization", fmt.Sprintf("%s", requestedUrlParams))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Itinerary Info - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Itinerary Info - deserialization", errResponse.Error())
	}

	return &response
}

func (m *EanClient) CancelBookingConfirm(bookingCancelConfirmationRequest *models.BookingCancelConfirmationRequest) *models.BookingCancelConfirmationResponse {
	return nil
}

func (m *EanClient) SendSpecialRequest(bookingSpecialRequestRequest *models.BookingSpecialRequestRequest) *models.BookingSpecialRequestResponse {
	return nil
}

func FindBedType(bedTypeId string, roomAvalabilityResponse *HotelRoomAvailabilityResponse) string {

	if len(roomAvalabilityResponse.HotelRoomResponse) > 0 && roomAvalabilityResponse.HotelRoomResponse[0].BedTypes != nil {

		for _, bedType := range roomAvalabilityResponse.HotelRoomResponse[0].BedTypes.BedType {
			if bedType.Id == bedTypeId {
				return bedType.Description
			}
		}
	}

	return ""
}

func (m *EanClient) MakeBooking(hbeBookingRequest *models.BookingRequest) *models.BookingResponse {

	availabilityRequest := m.NewHotelRoomAvailabilityRequestByBookingRequest(hbeBookingRequest)

	mapping_hbe_bookingrequest_to_hotelavailabilityrequest(hbeBookingRequest, availabilityRequest)

	response := m.SendHotelRoomAvailabilityRequest(availabilityRequest)

	bedType := FindBedType(hbeBookingRequest.Hotel.Rooms[0].BedTypeId, response)

	if response.EanWsError != nil {

		if response.EanWsError.Category == "SOLD_OUT" || response.EanWsError.Category == "PRICE_MISMATCH" {

			bookingResponse := &models.BookingResponse{Category: response.EanWsError.Category}

			bookingResponse.BookingStatus = models.BookingStatusFailedRestartEnum
			bookingResponse.ErrorMessages = []*models.ErrorMessage{
				&models.ErrorMessage{Message: response.EanWsError.PresentationMessage}}
			bookingResponse.BookingLog = roomresutils.GenerateProviderBookingGenericJsonFromObject(response)
			return bookingResponse
		} else {

			bookingResponse := &models.BookingResponse{}

			bookingResponse.BookingStatus = models.BookingStatusFailedEnum
			bookingResponse.ErrorMessages = []*models.ErrorMessage{
				&models.ErrorMessage{Message: response.EanWsError.PresentationMessage}}
			bookingResponse.BookingLog = roomresutils.GenerateProviderBookingGenericJsonFromObject(response)

			return bookingResponse
		}

	} else {

		if len(response.HotelRoomResponse) > 0 &&
			len(response.HotelRoomResponse[0].RateInfos.RateInfo) > 0 &&
			len(response.HotelRoomResponse[0].RateInfos.RateInfo[0].RoomGroup.Room) > 0 {

			// get bed types to save  response.HotelRoomResponse[0].BedTypes
			//response.HotelRoomResponse[0].RateInfos.RateInfo[0].

			rateKeys := GetRateKeys(hbeBookingRequest, response)

			fmt.Printf("\n  found key  %v  \n", rateKeys)

			bookingRequest := m.NewBookingRequest(hbeBookingRequest)

			mapping_hbe_bookingrequest(m.Settings, hbeBookingRequest, bookingRequest)

			bookingRequest.RateKey = rateKeys[0]

			bookingResponse, providerBooking := m.SendBookingRequest(bookingRequest)

			if bookingResponse.HotelRoomReservationResponse.EanWsError != nil {

				if bookingResponse.HotelRoomReservationResponse.EanWsError.Category == "SOLD_OUT" ||
					bookingResponse.HotelRoomReservationResponse.EanWsError.Category == "PRICE_MISMATCH" {

					bookingResponseErr := &models.BookingResponse{Category: bookingResponse.HotelRoomReservationResponse.EanWsError.Category}

					bookingResponseErr.BookingStatus = models.BookingStatusFailedRestartEnum
					bookingResponseErr.ErrorMessages = []*models.ErrorMessage{
						&models.ErrorMessage{Message: bookingResponse.HotelRoomReservationResponse.EanWsError.PresentationMessage}}
					bookingResponseErr.BookingLog = roomresutils.GenerateProviderBookingGenericJsonFromObject(bookingResponse)

					return bookingResponseErr
				} else {

					bookingResponseErr := &models.BookingResponse{}

					bookingResponseErr.BookingStatus = models.BookingStatusFailedEnum
					bookingResponseErr.ErrorMessages = []*models.ErrorMessage{
						&models.ErrorMessage{Message: bookingResponse.HotelRoomReservationResponse.EanWsError.PresentationMessage}}
					bookingResponseErr.BookingLog = roomresutils.GenerateProviderBookingGenericJsonFromObject(bookingResponse)

					return bookingResponseErr
				}
			} else {

				booking := &models.BookingResponse{}
				booking.BookingStatus = int(models.BookingStatusConfirmedEnum)
				booking.ProviderBooking = roomresutils.GenerateProviderBookingGenericJson(providerBooking)

				total, _ := strconv.ParseFloat(bookingResponse.HotelRoomReservationResponse.RateInfos.RateInfo[0].ChargeableRateInfo.Total, 32)

				booking.Booking = &models.Booking{
					Ref:                strconv.FormatInt(bookingResponse.HotelRoomReservationResponse.ItineraryId, 10),
					ItineraryId:        "",
					SupplierReference:  "",
					SupplierName:       "",
					Total:              float32(total),
					CancellationPolicy: bookingResponse.HotelRoomReservationResponse.RateInfos.RateInfo[0].CancellationPolicy,

					Rooms: func() []*models.BookingResponseRoom {

						rooms := []*models.BookingResponseRoom{}

						for i, roomGroupItem := range bookingResponse.HotelRoomReservationResponse.RateInfos.RateInfo[0].RoomGroup.Room {

							confirmationNumber := ""

							if len(bookingResponse.HotelRoomReservationResponse.ConfirmationNumbers) > i {
								confirmationNumber = strconv.FormatInt(bookingResponse.HotelRoomReservationResponse.ConfirmationNumbers[i], 10)
							}

							room := &models.BookingResponseRoom{RateCode: roomGroupItem.RateKey, BedType: bedType, ConfirmationNumber: confirmationNumber}

							rooms = append(rooms, room)
						}

						return rooms
					}(),
				}
				booking.BookingLog = roomresutils.GenerateProviderBookingGenericJsonFromObject(bookingResponse)

				return booking
			}
		}

	}

	return nil
}

func GetRateKeys(hbeBookingRequest *models.BookingRequest, response *HotelRoomAvailabilityResponse) []string {

	keys := []string{}

	for _, hbeRoom := range hbeBookingRequest.Hotel.Rooms {

		for _, room := range response.HotelRoomResponse[0].RateInfos.RateInfo[0].RoomGroup.Room {

			if hbeRoom.Adults == room.NumberOfAdults && hbeRoom.Children == room.NumberOfChildren /* check childrn ages */ {

				keys = append(keys, room.RateKey)

				break
			}
		}
	}

	return keys
}

func (m *EanClient) GetRoomCxl(roomCxlRequest *models.RoomCxlRequest) *models.RoomCxlResponse {
	return nil
}

func (m *EanClient) ListBookingReport(request *models.BookingReportRequest) *models.BookingReportResponse {
	itineraryRequest := m.NewItineraryListRequest(request)

	itineraryListResponse := m.GetItineraryList(itineraryRequest)

	response := &models.BookingReportResponse{}

	mapping_itinerarylist_to_hbe(itineraryListResponse, response)

	return response
}

func (m *EanClient) FindBookingInfo(request *models.FindBookingInfoRequest) *models.BookingInfoResponse {
	return &models.BookingInfoResponse{HotelPhoneNumber: ""}
}

func (m *EanClient) Init() {

}
