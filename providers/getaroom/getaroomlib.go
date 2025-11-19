package getaroom

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"roomres/hbemodels/models"
	"roomres/repository"
	"roomres/utils"
	roomresutils "roomres/utils"
	"time"
)

type GetaroomSettings struct {
	SecretKey      string `json:"SecretKey"`
	ApiKey         string `json:"ApiKey"`
	AffiliateToken string `json:"AffiliateToken"`
	IgnoreSSL      bool   `json:"IgnoreSSL"`
	Currency       string `json:"Currency"`

	HotelsPerBatch  int `json:"HotelsPerBatch"`
	NumberOfThreads int `json:"NumberOfThreads"`
	SmartTimeout    int `json:"SmartTimeout"`

	AffiliateSessionCode        string   `json:"affiliate_session_code"`
	AffiliateCustomerCode       string   `json:"affiliate_customer_code"`
	AffiliateAgentCode          string   `json:"affiliate_agent_code"`
	PointOfSale                 string   `json:"point_of_sale"`
	CustomerIpAddress           string   `json:"customer_ip_address"`
	CustomerUserAgent           string   `json:"customer_user_agent"`
	CustomerAcceptLanguage      string   `json:"customer_accept_language"`
	CustomerDeviceFingerprint   string   `json:"customer_device_fingerprint"`
	CustomerTimezoneOffset      string   `json:"customer_timezone_offset"`
	SearchEndPoint              string   `json:"SearchEndPoint"`
	PropertyEndPoint            string   `json:"PropertyEndPoint"`
	SetupEndPoint               string   `json:"SetupEndPoint"`
	BookingConfirmationEndPoint string   `json:"BookingConfirmationEndPoint"`
	SearchMultipleEndPoint      string   `json:"SearchMultipleEndPoint"`
	PreBookingEndPoint          string   `json:"PreBookEndPoint"`
	BookingCancellationEndPoint string   `json:"BookingCancellationEndPoint"`
	BookingReportEndPoint       string   `json:"BookingReportEndPoint"`
	Payment                     *Payment `json:"payment"`
}

type GetaroomClient struct {
	Settings              *GetaroomSettings
	CommissionProvider    models.ICommissionProvider
	RepositoryFactory     *repository.RepositoryFactory
	ProviderlogRepository repository.IProviderlogRepository
	Log                   roomresutils.ILog
}

func (m *GetaroomClient) GetProviderName() string {
	return "GetaRoom"
}

func (m *GetaroomClient) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Bearer " + m.Settings.SecretKey,
	}
}

func (m *GetaroomClient) Init() {
	m.Log = utils.CreateRootLogScope()

}

func NewHotelBookingProvider(hotelProviderSettings *models.HotelProviderSettings, log roomresutils.ILog) *GetaroomClient {

	var t_getaroomSettings GetaroomSettings
	err := json.Unmarshal([]byte(hotelProviderSettings.Metadata), &t_getaroomSettings)
	if err != nil {
		fmt.Printf("Error : getaroom settings : %s, %s", hotelProviderSettings.Metadata, err.Error())
	}

	getaroomClient := &GetaroomClient{
		Settings:              &t_getaroomSettings,
		Log:                   log,
		CommissionProvider:    hotelProviderSettings.CommissionProvider,
		ProviderlogRepository: hotelProviderSettings.RepositoryFactory.CreateProviderlogRepository(),
	}
	return getaroomClient

}

func (m *GetaroomClient) CreateHttpBookingHeaders() map[string]string {

	return map[string]string{
		"Content-Type":    "application/json",
		"Accept":          "*/*",
		"Accept-Encoding": "gzip",
	}

}

func (m *GetaroomClient) CancelBooking(bookingCancelRequest *models.BookingCancelRequest) *models.BookingCancelResponse {

	client := &http.Client{}
	path := m.Settings.BookingCancellationEndPoint + "/" + bookingCancelRequest.Ref + ".json?api_key=" + m.Settings.ApiKey + "&auth_token=" + m.Settings.SecretKey
	cancelRequest := map[string]interface{}{
		"itinerary": map[string]interface{}{
			"state": "cancelled",
		},
	}
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})
	cancelRequestBytes, _ := json.Marshal(cancelRequest)

	m.ProviderlogRepository.CreateLogRecord(GetARoomProviderId, repository.ProviderLogType_BookingCancelRequest, bookingCancelRequest.InternalRef, fmt.Sprintf("url: %s body: %s", path, string(cancelRequestBytes)))

	req, _ := http.NewRequest("PUT", path, bytes.NewBuffer(cancelRequestBytes)) // URL-encoded payload
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	resp, err := client.Do(req)
	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" CancelBookingRequest - request", fmt.Sprintf("%s", string(cancelRequestBytes)))
		// slogScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" CancelBookingRequest - response", fmt.Sprintf("%s", string(resp)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" CancelBooking - error -", err.Error())
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		// log.Fatal(err)
	}

	m.ProviderlogRepository.CreateLogRecord(GetARoomProviderId, repository.ProviderLogType_BookingCancelResponse, bookingCancelRequest.InternalRef, string(body))

	logScope.LogEvent(roomresutils.EventTypeInfo3, "CancelBooking - response", string(body))
	var bookingCancelResponse *BookingCancelResponse
	conv_error := json.Unmarshal(body, &bookingCancelResponse)
	if conv_error != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "CancelBooking - error", conv_error.Error())

	}
	var hbeBookingResponse *models.BookingCancelResponse
	hbeBookingResponse = new(models.BookingCancelResponse)
	hbeBookingResponse.InternalRef = bookingCancelRequest.Ref
	hbeBookingResponse.Ref = bookingCancelRequest.Ref
	if bookingCancelResponse.BookingCancelled == true {
		hbeBookingResponse.Status = "200"
	} else {
		hbeBookingResponse.Status = ""
	}
	return hbeBookingResponse

}

func (m *GetaroomClient) SendBookingRequest(hbeBookingRequest *models.BookingRequest, bookingUrl string) *BookingResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BookingConfirmationEndPoint, m.CreateHttpBookingHeaders())
	requestUrl := "?api_key=" + m.Settings.ApiKey + "&auth_token=" + m.Settings.SecretKey + "&booking_currency=" + m.Settings.Currency
	requestData := []byte(m.GenerateBookingRequestString(hbeBookingRequest, m.Settings))

	m.ProviderlogRepository.CreateLogRecord(GetARoomProviderId, repository.ProviderLogType_BookingMakeRequest, hbeBookingRequest.InternalRef, string(requestData))

	//bookingResult, err := httpClient.Send(requestData)

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        requestUrl,
			RequestBodySpecified: true,
			RequestBody:          requestData,
			Timeout:              120 * time.Second,
		})

	bookingResult, err := httpResponse.ResponseBody, httpResponse.Err

	m.ProviderlogRepository.CreateLogRecord(GetARoomProviderId, repository.ProviderLogType_BookingMakeResponse, hbeBookingRequest.InternalRef, string(bookingResult))

	logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendBookingRequest - request", fmt.Sprintf("%s", string(requestData)))
	logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendBookingRequest - response", fmt.Sprintf("%s", string(bookingResult)))

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingRequest - error", err.Error())
	}

	var bookingResponse BookingResponse
	err = json.Unmarshal(bookingResult, &bookingResponse)
	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" BookingResult Parse- error", err.Error())
	}

	return &bookingResponse
}

func (m *GetaroomClient) MakeBooking(hbeBookingRequest *models.BookingRequest) *models.BookingResponse {

	hbeBookingResponse := &models.BookingResponse{}
	bookResponse := m.SendBookingRequest(hbeBookingRequest, hbeBookingRequest.InternalRef)
	mapping_bookresponse_to_hbe(bookResponse, hbeBookingRequest, hbeBookingResponse)
	return hbeBookingResponse
}

func mapping_bookresponse_to_hbe(
	bookingResponse *BookingResponse,
	hbeBookingRequest *models.BookingRequest,
	hbebookingResponse *models.BookingResponse) {

	if len(bookingResponse.BookingReservations) > 0 {

		hbebookingResponse.BookingStatus = models.BookingStatusConfirmedEnum
		hbebookingResponse.Booking = &models.Booking{
			Ref:               bookingResponse.BookingReservations[0].ReservationToken,
			ItineraryId:       bookingResponse.BookingReservations[0].ReservationToken,
			SupplierReference: bookingResponse.BookingReservations[0].ConfirmationCode,
		}

		hbebookingResponse.Booking.Notes = append(hbebookingResponse.Booking.Notes, bookingResponse.BookingReservations[0].CheckInInstructions)

	}

}

func (m *GetaroomClient) SendSpecialRequest(bookingSpecialRequestRequest *models.BookingSpecialRequestRequest) *models.BookingSpecialRequestResponse {
	return nil
}

func (m *GetaroomClient) GetRoomCxl(roomCxlRequest *models.RoomCxlRequest) *models.RoomCxlResponse {
	return nil
}

func (m *GetaroomClient) CancelBookingConfirm(bookingCancelConfirmationRequest *models.BookingCancelConfirmationRequest) *models.BookingCancelConfirmationResponse {
	return nil
}

func contains(s []string, str string) bool {
	for _, v := range s {
		if v == str {
			return true
		}
	}

	return false
}
