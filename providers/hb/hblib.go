package hb

import (
	//repository "../roomres/repository"

	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"

	"roomres/repository"
	roomresutils "roomres/utils"
	//. "github.com/ahmetb/go-linq"
)

type HBClient struct {
	ProviderId      int
	HotelsPerBatch  int
	NumberOfThreads int

	ApiKey    string
	SecretKey string

	SearchEndPoint        string
	BookingEndPoint       string
	BookingDetailEndPoint string
	ContentEndPoint       string
	CheckRatesEndPoint    string

	CommissionProvider models.ICommissionProvider
	RepositoryFactory  *repository.RepositoryFactory

	ProviderlogRepository repository.IProviderlogRepository

	Log roomresutils.ILog

	Destinations map[string]*Destination
}

func NewHotelBookingProvider(hotelProviderSettings *models.HotelProviderSettings, logging roomresutils.ILog) *HBClient {

	hbClient := &HBClient{

		Log: logging,

		SearchEndPoint:        hotelProviderSettings.SearchEndPoint,
		BookingEndPoint:       hotelProviderSettings.BookingConfirmationEndPoint,
		ContentEndPoint:       hotelProviderSettings.PropertyDetailsEndpoint,
		BookingDetailEndPoint: hotelProviderSettings.BookingDetailsEndpoint,
		CheckRatesEndPoint:    hotelProviderSettings.CheckRatesEndPoint,

		ProviderId:         hotelProviderSettings.ProviderId,
		ApiKey:             hotelProviderSettings.ApiKey,
		SecretKey:          hotelProviderSettings.SecretKey,
		HotelsPerBatch:     hotelProviderSettings.HotelsPerBatch,
		NumberOfThreads:    hotelProviderSettings.NumberOfThreads,
		CommissionProvider: hotelProviderSettings.CommissionProvider,
		RepositoryFactory:  hotelProviderSettings.RepositoryFactory,

		ProviderlogRepository: hotelProviderSettings.RepositoryFactory.CreateProviderlogRepository(),
	}

	return hbClient
}

func (m *HBClient) GetProviderName() string {

	return "HotelBeds"
}

func (m *HBClient) CreateHttpHeaders() map[string]string {
	signature := GenerateSignature(m.ApiKey, m.SecretKey)
	return map[string]string{
		"Content-Type": "application/json",
		"Accept":       "application/json",
		"Api-Key":      m.ApiKey,
		"X-Signature":  signature,
	}
}

func (m *HBClient) NewSearchRequest(hotelSearchRequest *models.HotelSearchRequest) *AvailabilityRequest {

	return &AvailabilityRequest{}
}

func CheckSearchRequest(hotelSearchRequest *models.HotelSearchRequest) bool {

	return hotelSearchRequest.GetLos() == 1
}

func (m *HBClient) SearchRequest(hotelSearchRequest *models.HotelSearchRequest) *models.HotelSearchResponse {

	if hotelSearchRequest.Details {

		// HU B code here
		//check hotel counts
		if len(hotelSearchRequest.HotelIds) > 1 {
			return nil
		}

		if hotelSearchRequest.SpecificRoomRefs != nil {
			checkRatesRequest := &CheckRateRequest{}
			mapping_hbe_search_checkratesrequest(hotelSearchRequest, checkRatesRequest)

			checkRatesResponse := m.SendCheckRateRequest(checkRatesRequest, "")

			hotelSearchResponse := &models.HotelSearchResponse{}
			m.mapping_searchresponsedetail_to_hbe(m.Log, checkRatesResponse, hotelSearchRequest, hotelSearchResponse)

			return hotelSearchResponse
		} else {
			request := m.NewSearchRequest(hotelSearchRequest)
			mapping_hbe_to_searchrequest(hotelSearchRequest, request)
			requests := m.SplitSearchRequests(request)
			response := m.SendSearchRequests(requests)

			if hotelSearchRequest.UserId == 503 || hotelSearchRequest.UserId == 107 {

				requestData, _ := json.Marshal(request)
				m.Log.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendSearchRequest Dmitry - request data", fmt.Sprintf("%s", string(requestData)))

				responseData, _ := json.Marshal(response)
				m.Log.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendSearchRequest Dmitry - response data", fmt.Sprintf("%s", string(responseData)))
			}

			hotelSearchResponse := &models.HotelSearchResponse{}
			m.mapping_searchresponsedetail_to_hbe(m.Log, response, hotelSearchRequest, hotelSearchResponse)

			return hotelSearchResponse
		}
	} else {
		//if CheckSearchRequest(hotelSearchRequest) {

		request := m.NewSearchRequest(hotelSearchRequest)
		mapping_hbe_to_searchrequest(hotelSearchRequest, request)

		requests := m.SplitSearchRequests(request)
		response := m.SendSearchRequests(requests)

		hotelSearchResponse := &models.HotelSearchResponse{}
		mapping_searchresponse_to_hbe(response, hotelSearchRequest, hotelSearchResponse)

		return hotelSearchResponse

		//} else {
		//	return &hbecommon.HotelSearchResponse{}
		//}
	}
}

func (m *HBClient) CancelBooking(bookingCancelRequest *models.BookingCancelRequest) *models.BookingCancelResponse {
	// Hu B code here
	cancelResponse := m.SendCancelRequest(bookingCancelRequest.Ref)

	hbeCancelResponse := &models.BookingCancelResponse{}

	fmt.Printf("cancelResponse = %+v\n", cancelResponse)
	mapping_cancelresponse_to_hbe(cancelResponse, bookingCancelRequest, hbeCancelResponse)

	return hbeCancelResponse
}

func (m *HBClient) CancelBookingConfirm(bookingCancelConfirmationRequest *models.BookingCancelConfirmationRequest) *models.BookingCancelConfirmationResponse {
	return nil
}

func (m *HBClient) SendSpecialRequest(bookingSpecialRequestRequest *models.BookingSpecialRequestRequest) *models.BookingSpecialRequestResponse {
	return nil
}

func (m *HBClient) MakeBooking(hbeBookingRequest *models.BookingRequest) *models.BookingResponse {

	checkRatesRequest := &CheckRateRequest{}

	mapping_hbe_to_checkraterequest(hbeBookingRequest, checkRatesRequest)

	checkRatesResponse := m.SendCheckRateRequest(checkRatesRequest, hbeBookingRequest.InternalRef)

	if len(checkRatesResponse.Hotels.Hotels) > 0 &&
		len(checkRatesResponse.Hotels.Hotels[0].Rooms) > 0 &&
		len(checkRatesResponse.Hotels.Hotels[0].Rooms[0].Rates) > 0 {

		rateKey := checkRatesResponse.Hotels.Hotels[0].Rooms[0].Rates[0].RateKey

		for _, room := range hbeBookingRequest.Hotel.Rooms {
			room.Ref = rateKey
			//rateKey = rateKey
		}

		bookRequest := &BookingRequest{}
		makeBookingRequest(hbeBookingRequest, bookRequest)

		bookResponse := m.SendBookRequest(bookRequest)

		hbeBookingResponse := &models.BookingResponse{}

		m.mapping_bookresponse_to_hbe(bookResponse, hbeBookingRequest, hbeBookingResponse)
		hbeBookingResponse.BookingLog = roomresutils.GenerateProviderBookingGenericJsonFromObject(bookResponse)

		return hbeBookingResponse

	} else {

		bookingResponse := &models.BookingResponse{}

		bookingResponse.BookingStatus = models.BookingStatusFailedRestartEnum
		bookingResponse.ErrorMessages = []*models.ErrorMessage{
			&models.ErrorMessage{Message: "Check Rates is not available"}}

		return bookingResponse
	}

}

func (m *HBClient) GetRoomCxl(roomCxlRequest *models.RoomCxlRequest) *models.RoomCxlResponse {
	return nil
}
func (m *HBClient) FindBookingInfo(request *models.FindBookingInfoRequest) *models.BookingInfoResponse {
	return &models.BookingInfoResponse{HotelPhoneNumber: ""}
}
