package booking

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"strings"

	"roomres/repository"

	roomresutils "roomres/utils"
)

type BookingClient struct {
	Settings           *BookingSettings
	CommissionProvider models.ICommissionProvider
	RepositoryFactory  *repository.RepositoryFactory
	Log                roomresutils.ILog
}

type BookingSettings struct {
	Username string `json:"Username"`
	Password string `json:"Password"`
	Token    string `json:"Token"`

	BookingUsername string `json:"BookingUsername"`
	BookingPassword string `json:"BookingPassword"`
	BookingToken    string `json:"BookingToken"`

	HotelsPerBatch  int `json:"HotelsPerBatch"`
	NumberOfThreads int `json:"NumberOfThreads"`
	SmartTimeout    int `json:"SmartTimeout"`

	BlockAvailabilityEndPoint string `json:"BlockAvailabilityEndPoint"`
	HotelAvailabilityEndPoint string `json:"HotelAvailabilityEndPoint"`
	BookingDetailEndPoint     string `json:"BookingDetailEndPoint"`

	CreditCardInfo *models.CreditCardInfo `json:"CreditCard"`
}

func NewHotelBookingProvider(hotelProviderSettings *models.HotelProviderSettings, log roomresutils.ILog) *BookingClient {

	bookingSettings := &BookingSettings{}

	err := json.Unmarshal([]byte(hotelProviderSettings.Metadata), &bookingSettings)
	if err != nil {
		fmt.Printf("Error : bookingSettings : %s, %s", err, hotelProviderSettings.Metadata)
	}

	//fmt.Printf("%s \n  %v \n", hotelProviderSettings.Metadata, bookingSettings)

	bookingClient := &BookingClient{
		Settings:           bookingSettings,
		CommissionProvider: hotelProviderSettings.CommissionProvider,
		RepositoryFactory:  hotelProviderSettings.RepositoryFactory,

		Log: log,
	}

	return bookingClient
}

func NewHotelBookingProviderByDbProfile(settingStr string, log roomresutils.ILog) *BookingClient {
	bookingSettings := &BookingSettings{}
	json.Unmarshal([]byte(settingStr), &bookingSettings)

	bookingClient := &BookingClient{
		Settings: bookingSettings,

		Log: log,
	}

	return bookingClient
}

func (m *BookingClient) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Basic " + m.Settings.Token,
	}
}

func (m *BookingClient) CreateBookingHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Basic " + m.Settings.BookingToken,
	}
}

func (m *BookingClient) GetProviderName() string {
	return "Bookings"
}

func (m *BookingClient) SearchRequest(hotelSearchRequest *models.HotelSearchRequest) *models.HotelSearchResponse {
	if !hotelSearchRequest.Details {
		return m.SearchHotelRequest(hotelSearchRequest)
	}

	hotelSearchResponse := &models.HotelSearchResponse{}

	request := mapping_hbe_to_searchblockrequest(hotelSearchRequest)

	response, err := m.SendSearchBlockRequest(request)
	if err != nil {
		fmt.Printf("error = %v\n", err)
		return nil
	}

	mapping_searchblockresponse_to_hbe(
		m.CommissionProvider,
		m.RepositoryFactory,
		response,
		hotelSearchRequest,
		hotelSearchResponse,
		m.Settings,
	)
	bytes, _ := json.Marshal(hotelSearchResponse)
	fmt.Println("bookings hotel response", string(bytes))

	return hotelSearchResponse
}

func (m *BookingClient) SearchHotelRequest(hotelSearchRequest *models.HotelSearchRequest) *models.HotelSearchResponse {
	hotelSearchResponse := &models.HotelSearchResponse{}

	request := mapping_hbe_to_searchhotelrequest(hotelSearchRequest)
	response, err := m.SendSearchHotelRequest(request)
	if err != nil {
		fmt.Printf("error = %v\n", err)
		return nil
	}
	mapping_searchhotelresponse_to_hbe(
		m.CommissionProvider,
		m.RepositoryFactory,
		response,
		hotelSearchRequest,
		hotelSearchResponse,
		m.Settings,
	)

	return hotelSearchResponse
}

func (m *BookingClient) SendSearchBlockRequest(searchRequest *SearchBlockRequest) (*SearchBlockResponse, error) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	fmt.Printf("Called SendSearchRequest = %+v\n", searchRequest)

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BlockAvailabilityEndPoint, m.CreateHttpHeaders())

	urlParam := fmt.Sprintf("?checkin=%s&checkout=%s&extras=cancellation_info,extra_beds,extra_charges,important_information,mealplans,all_prices,net_price,additional_room_info,number_of_rooms_left", searchRequest.CheckIn, searchRequest.CheckOut)
	if len(searchRequest.HotelIds) > 0 {
		urlParam += "&hotel_ids=" + strings.Join(searchRequest.HotelIds, ",")
	}
	if len(searchRequest.BlockIds) > 0 {
		urlParam += "&block_ids=" + strings.Join(searchRequest.BlockIds, ",")
	}

	//rooms
	for idx, room := range searchRequest.Rooms {
		params := []string{}
		for i := 0; i < room.Adults; i++ {
			params = append(params, "A")
		}
		for _, childAge := range room.Ages {
			params = append(params, ConvertIntToString(childAge))
		}
		urlParam += fmt.Sprintf("&room%d=%s", idx+1, strings.Join(params, ","))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParam,
		})

	if httpResponse.Err != nil {
		//fmt.Printf("Error:%+v\n", httpResponse.Err)

		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - request", fmt.Sprintf("%s", urlParam))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - request", httpResponse.Err.Error())

		return nil, httpResponse.Err
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendSearchRequest - response data", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
	}

	//fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	searchResponse := &SearchBlockResponse{}

	errResponse := json.Unmarshal(httpResponse.ResponseBody, searchResponse)

	if errResponse != nil {
		//fmt.Printf("error = %+v\n", errResponse)

		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchHotelRequest - request", fmt.Sprintf("%s", urlParam))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchHotelRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchHotelRequest - request", errResponse.Error())

		return nil, errResponse
	}

	return searchResponse, nil
}

func (m *BookingClient) SendSearchHotelRequest(searchRequest *SearchHotelRequest) (*SearchHotelResponse, error) {
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	//fmt.Printf("Called SendSearchRequest = %+v\n", searchRequest)

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.HotelAvailabilityEndPoint, m.CreateHttpHeaders())

	urlParam := fmt.Sprintf("?checkin=%s&checkout=%s&extras=room_details,hotel_details", searchRequest.CheckIn, searchRequest.CheckOut)
	if len(searchRequest.HotelIds) > 0 {
		urlParam += "&hotel_ids=" + strings.Join(searchRequest.HotelIds, ",")
	}
	if len(searchRequest.CityIds) > 0 {
		urlParam += "&city_ids=" + strings.Join(searchRequest.CityIds, ",")
	}
	if len(searchRequest.RegionIds) > 0 {
		urlParam += "&region_ids=" + strings.Join(searchRequest.RegionIds, ",")
	}
	if len(searchRequest.Countries) > 0 {
		urlParam += "&countries=" + strings.Join(searchRequest.Countries, ",")
	}

	//rooms
	for idx, room := range searchRequest.Rooms {
		params := []string{}
		for i := 0; i < room.Adults; i++ {
			params = append(params, "A")
		}
		for _, childAge := range room.Ages {
			params = append(params, ConvertIntToString(childAge))
		}
		urlParam += fmt.Sprintf("&room%d=%s", idx+1, strings.Join(params, ","))
	}
	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendSearchRequest - request", urlParam)
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParam,
		})

	if httpResponse.Err != nil {
		//fmt.Printf("Error:%+v\n", httpResponse.Err)

		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - request", fmt.Sprintf("%s", urlParam))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - request", httpResponse.Err.Error())

		return nil, httpResponse.Err
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendSearchRequest - response data", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
	}

	//fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	searchResponse := &SearchHotelResponse{}

	errResponse := json.Unmarshal(httpResponse.ResponseBody, searchResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchHotelRequest - request", fmt.Sprintf("%s", urlParam))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchHotelRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchHotelRequest - request", errResponse.Error())

		return nil, errResponse
	}

	return searchResponse, nil
}
func (m *BookingClient) Init() {

}
func (m *BookingClient) MakeBooking(bookingRequest *models.BookingRequest) *models.BookingResponse {
	return nil
}
func (m *BookingClient) CancelBooking(bookingCancelRequest *models.BookingCancelRequest) *models.BookingCancelResponse {
	return nil
}
func (m *BookingClient) CancelBookingConfirm(bookingCancelConfirmationRequest *models.BookingCancelConfirmationRequest) *models.BookingCancelConfirmationResponse {
	return nil
}
func (m *BookingClient) SendSpecialRequest(specialRequestRequest *models.BookingSpecialRequestRequest) *models.BookingSpecialRequestResponse {
	return nil
}
func (m *BookingClient) GetRoomCxl(roomCxlRequest *models.RoomCxlRequest) *models.RoomCxlResponse {
	return nil
}
func (m *BookingClient) GetBookingInfo(request *models.BookingInfoRequest) *models.BookingInfoResponse {
	return nil
}
func (m *BookingClient) ListBookingReport(request *models.BookingReportRequest) *models.BookingReportResponse {
	return nil
}
func (m *BookingClient) FindBookingInfo(request *models.FindBookingInfoRequest) *models.BookingInfoResponse {
	return &models.BookingInfoResponse{HotelPhoneNumber: ""}
}
