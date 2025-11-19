package rapid

import (
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"roomres/action/crypt"
	"roomres/action/hotelprovidercontent"
	"roomres/hbemodels/models"
	rapidmodels "roomres/hbemodels/providers/rapid"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	roomresutils "roomres/utils"
	"strconv"
	"strings"
	"time"
)

var jsonBookRequestBody = `{
	"affiliate_reference_id": "65955",
	"hold": true,
	"rooms": [
	  {
		"title": "Mr",
		"given_name": "John",
		"family_name": "Smith",
		"email": "john@example.com",
		"phone": {
		  "country_code": "1",
		  "area_code": "487",
		  "number": "5550077"
		},
		"smoking": false,
		"special_request": "Top floor or away from street please"
	  }
	],
	"payments": [
	  {
		"type": "customer_card",
		"card_type": "VI",
		"number": "4111111111111111",
		"security_code": "123",
		"expiration_month": "08",
		"expiration_year": "2025",
		"billing_contact": {
		  "given_name": "John",
		  "family_name": "Smith",
		  "email": "smith@example.com",
		  "phone": {
			"country_code": "1",
			"area_code": "487",
			"number": "5550077"
		  },
		  "address": {
			"line_1": "555 1st St",
			"line_2": "10th Floor",
			"line_3": "Unit 12",
			"city": "Seattle",
			"state_province_code": "WA",
			"postal_code": "98121",
			"country_code": "US"
		  }
		}
	  }
	],
	"affiliate_metadata": "data_point_1:123|data_point2:This is data.",
	"tax_registration_number": "12345678910",
	"traveler_handling_instructions": "Please use the card provided for payment. Avoid cancelation as this is for a corporate traveler. Contact traveler if any issues."
}`

// RapidClient represnet rapid client
type RapidClient struct {
	Settings *rapidmodels.RapidSettings

	Log roomresutils.ILog

	CommissionProvider models.ICommissionProvider

	HotelProviderSettings *models.HotelProviderSettings
	RepositoryFactory     *repository.RepositoryFactory

	ProviderLogRepository repository.IProviderlogRepository

	CryptAction                         *crypt.CryptAction
	HotelProviderContentAction          *hotelprovidercontent.HotelProviderContentAction
	ProviderActivityLogTaskQueueManager *roomresutils.TaskManager

	TargetExchangeRate float32
	TargetCurrencyCode string
}

type RapidSettings struct {
	ProviderId int `json:"ProviderId"`
	//BaseEndPoint               string                    `json:"BaseEndPoint"`
	HotelsPerBatch             int                    `json:"HotelsPerBatch"`
	NumberOfThreads            int                    `json:"NumberOfThreads"`
	SmartTimeout               int                    `json:"SmartTimeout"`
	SearchEndPoint             string                 `json:"SearchEndPoint"`
	NonStaticSearchEndPoint    string                 `json:"NonStaticSearchEndPoint"`
	PreBookingEndPoint         string                 `json:"PreBookEndPoint"`
	BookingEndPoint            string                 `json:"BookingConfirmationEndPoint"`
	BookingCancelEndPoint      string                 `json:"BookingCancellationEndPoint"`
	BookingInformationEndPoint string                 `json:"BookingInformationEndPoint"`
	PropertyEndPoint           string                 `json:"PropertyEndPoint"`
	ApiKey                     string                 `json:"ApiKey"`
	SharedSecret               string                 `json:"SharedSecret"`
	ProfileCurrency            string                 `json:"ProfileCurrency"`
	ProfileCountry             string                 `json:"ProfileCountry"`
	BaseEndPoint               string                 `json:"BaseEndPoint"`
	CreditCardInfo             *models.CreditCardInfo `json:"CreditCard"`
	ContentDownLoadURL         string                 `json:"ContentDownLoadURL"`
	PartnerPointOfSale         string                 `json:"PartnerPointOfSale"`
	BillingTerms               string                 `json:"BillingTerms"`
	PaymentTerms               string                 `json:"PaymentTerms"`
	Payments                   []*Payment             `json:"payments"`
	CountryCode                string                 `json:"CountryCode"`
	Currency                   string                 `json:"Currency"`
	ItineraryEndPoint          string                 `json:"ItineraryEndPoint"`
	PriceCheckTestHeader       string                 `json:"PriceCheckTestHeader"`
	BookingTestHeader          string                 `json:"BookingTestHeader"`
}
type Payment struct {
	Type            string          `json:"type"`
	CardType        string          `json:"card_type"`
	PaymentNumber   string          `json:"number"`
	SecurityCode    string          `json:"security_code"`
	ExpirationMonth string          `json:"expiration_month"`
	ExpirationYear  string          `json:"expiration_year"`
	BillingContact  *BillingContact `json:"billing_contact"`
}
type BillingContact struct {
	GivenName  string   `json:"given_name"`
	FamilyName string   `json:"family_name"`
	Email      string   `json:"email"`
	Phone      *Phone   `json:"phone"`
	Address    *Address `json:"address"`
}
type Phone struct {
	CountryCode string `json:"country_code"`
	AreaCode    string `json:"area_code"`
	PhoneNumber string `json:"number"`
}
type Address struct {
	Line1             string `json:"line_1"`
	Line2             string `json:"line_2"`
	Line3             string `json:"line_3"`
	City              string `json:"city"`
	StateProvinceCode string `json:"state_province_code"`
	PostalCode        string `json:"postal_code "`
	CountryCode       string `json:"country_code"`
}

// NewHotelBookingProvider represnet rapid client
func NewHotelBookingProvider(hotelProviderSettings *models.HotelProviderSettings, logging roomresutils.ILog, cryptAction *crypt.CryptAction, hotelProviderContentAction *hotelprovidercontent.HotelProviderContentAction) *RapidClient {

	var rapidSettings rapidmodels.RapidSettings
	err := json.Unmarshal([]byte(hotelProviderSettings.Metadata), &rapidSettings)
	if err != nil {
		fmt.Printf("Error : rapid settings : %s, %s", hotelProviderSettings.Metadata, err.Error())
	}

	rapidSettings.ProviderId = hotelProviderSettings.ProviderId

	var targetExchangeRate float32 = 1.0
	targetCurrencyCode := ""

	if hotelProviderSettings.ProviderId == RapidOtaProviderId && rapidSettings.CountryCode == "IN" {
		targetCurrencyCode = "INR"

		exchangeRateRepository := hotelProviderSettings.RepositoryFactory.CreateExchangeRateRepository()

		var exchangeRate = exchangeRateRepository.GetRate("USD", targetCurrencyCode)

		if exchangeRate != nil {
			targetExchangeRate = exchangeRate.ExchangeRate
		}
	}

	rapidClient := &RapidClient{
		Settings:              &rapidSettings,
		HotelProviderSettings: &models.HotelProviderSettings{},
		RepositoryFactory:     hotelProviderSettings.RepositoryFactory,

		ProviderLogRepository: hotelProviderSettings.RepositoryFactory.CreateProviderlogRepository(),

		CommissionProvider: hotelProviderSettings.CommissionProvider,

		CryptAction:                cryptAction,
		HotelProviderContentAction: hotelProviderContentAction,

		ProviderActivityLogTaskQueueManager: hotelProviderSettings.ProviderActivityLogTaskQueueManager,

		TargetCurrencyCode: targetCurrencyCode,
		TargetExchangeRate: targetExchangeRate,
	}

	return rapidClient
}

func NewHotelBookingProviderByDbProfile(settingStr string, logging roomresutils.ILog) *RapidClient {

	var rapidSettings rapidmodels.RapidSettings
	err := json.Unmarshal([]byte(settingStr), &rapidSettings)
	if err != nil {
		fmt.Printf("Error : rapid settings : %s, %s", settingStr, err.Error())
	}

	rapidSettings.ProviderId = 23

	rapidClient := &RapidClient{
		Settings:              &rapidSettings,
		HotelProviderSettings: &models.HotelProviderSettings{},
	}

	return rapidClient
}

func (m *RapidClient) GetExchangeRateTo() float32 {
	return m.TargetExchangeRate
}

func (m *RapidClient) GetExchangeRateFrom() float32 {

	//precision issue
	if m.TargetExchangeRate == 1.0 {
		return 1.0
	}

	return 1.0 / m.TargetExchangeRate
}

func (m *RapidClient) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type":        "application/x-www-form-urlencoded",
		"Accept":              "application/json",
		"Accept-Encoding":     "gzip",
		"Authorization":       "calculated token",
		"Customer-Ip":         "1.1.1.1",
		"Customer-Session-Id": "test",
		"User-Agent":          "test user agent",
	}
}

func (m *RapidClient) CreateHttpBookingHeaders() map[string]string {
	Api_Key := m.Settings.ApiKey
	Shared_Secret := m.Settings.SharedSecret
	timestamp := time.Now().Unix()
	hash := sha512.New()
	io.WriteString(hash, Api_Key+Shared_Secret+strconv.FormatInt(timestamp, 10))
	authHeaderValue := "EAN APIKey=" + Api_Key + ",Signature=" + hex.EncodeToString(hash.Sum(nil)) + ",timestamp=" + strconv.FormatInt(timestamp, 10)

	if m.Settings.BookingTestHeader != "" {
		return map[string]string{
			"Content-Type": "application/json",
			"Accept":       "application/json",
			// "Accept-Encoding":     "gzip",
			"Authorization":       authHeaderValue,
			"Customer-Ip":         "1.1.1.1",
			"Customer-Session-Id": "test",
			"User-Agent":          "test user agent",
			"Test":                m.Settings.BookingTestHeader,
		}
	} else {
		return map[string]string{
			"Content-Type": "application/json",
			"Accept":       "application/json",
			// "Accept-Encoding":     "gzip",
			"Authorization":       authHeaderValue,
			"Customer-Ip":         "1.1.1.1",
			"Customer-Session-Id": "test",
			"User-Agent":          "test user agent",
		}
	}
}

func (m *RapidClient) CreateHttpSearchHeaders() map[string]string {

	Api_Key := m.Settings.ApiKey
	Shared_Secret := m.Settings.SharedSecret
	timestamp := time.Now().Unix()
	hash := sha512.New()
	io.WriteString(hash, Api_Key+Shared_Secret+strconv.FormatInt(timestamp, 10))
	authHeaderValue := "EAN APIKey=" + Api_Key + ",Signature=" + hex.EncodeToString(hash.Sum(nil)) + ",timestamp=" + strconv.FormatInt(timestamp, 10)

	return map[string]string{
		"Content-Type": "application/json",
		"Accept":       "application/json",
		// "Accept-Encoding":     "gzip",
		"Authorization":       authHeaderValue,
		"Customer-Ip":         "1.1.1.1",
		"Customer-Session-Id": "test",
		"User-Agent":          "test user agent",
	}
}

func (m *RapidClient) CreateHttpPriceCheckHeaders() map[string]string {

	Api_Key := m.Settings.ApiKey
	Shared_Secret := m.Settings.SharedSecret
	timestamp := time.Now().Unix()
	hash := sha512.New()
	io.WriteString(hash, Api_Key+Shared_Secret+strconv.FormatInt(timestamp, 10))
	authHeaderValue := "EAN APIKey=" + Api_Key + ",Signature=" + hex.EncodeToString(hash.Sum(nil)) + ",timestamp=" + strconv.FormatInt(timestamp, 10)

	if m.Settings.PriceCheckTestHeader != "" {
		return map[string]string{
			"Content-Type":        "application/json",
			"Accept":              "application/json",
			"Authorization":       authHeaderValue,
			"Customer-Ip":         "1.1.1.1",
			"Customer-Session-Id": "test",
			"User-Agent":          "test user agent",
			"Test":                m.Settings.PriceCheckTestHeader,
		}
	} else {
		return map[string]string{
			"Content-Type":        "application/json",
			"Accept":              "application/json",
			"Authorization":       authHeaderValue,
			"Customer-Ip":         "1.1.1.1",
			"Customer-Session-Id": "test",
			"User-Agent":          "test user agent",
		}
	}
}
func (m *RapidClient) NewSearchRequest() *SearchRequest {

	searchRequest := &SearchRequest{
		Language:         "en-US",
		CountryCode:      "US",
		SalesChannel:     "website",
		SalesEnvironment: "hotel_only",
		SortType:         "preferred",
		RatePlanCount:    1,
	}
	return searchRequest
}
func (m *RapidClient) NewPriceCheckRequest() *PriceCheckRequest {

	priceCheckRequest := &PriceCheckRequest{
		Token:      "",
		PropertyId: "",
		RoomId:     "",
		RateId:     "",
	}
	return priceCheckRequest
}

func (m *RapidClient) GetProviderName() string {
	return "Rapid"
}

func (m *RapidClient) MakeBooking(hbeBookingRequest *models.BookingRequest) *models.BookingResponse {

	m.Init()
	if m.Log == nil {
		m.Log = utils.CreateRootLogScope()
	}

	priceCheckResponse := m.SendPriceCheckRequest(hbeBookingRequest)
	if priceCheckResponse == nil {
		bookingResponse := models.BookingResponse{}
		bookingResponse.BookingStatus = models.BookingStatusFailedRestartEnum //BookingStatusFailedEnum
		bookingResponse.ErrorMessages = []*models.ErrorMessage{
			&models.ErrorMessage{Message: "Failed to booking reservation"}}
		return &bookingResponse
	}

	hbeBookingResponse := &models.BookingResponse{}
	if priceCheckResponse.Status == PriceCheckStatusMatched || priceCheckResponse.Status == PriceCheckStatusAvailable || priceCheckResponse.Status == PriceCheckStatusPriceChanged {
		totalPrice := roomresutils.ConvertStringToFloat32(getTotalPriceFromPriceCheckResponse(priceCheckResponse))

		totalPrice *= float32(len(hbeBookingRequest.Hotel.Rooms)) * m.GetExchangeRateTo()

		if priceCheckResponse.Status == PriceCheckStatusPriceChanged && totalPrice > hbeBookingRequest.Total*1.03 {
			hbeBookingResponse.BookingStatus = models.BookingStatusFailedRestartEnum
			hbeBookingResponse.ErrorMessages = []*models.ErrorMessage{
				&models.ErrorMessage{Message: "Failed to booking reservation"}}
			return hbeBookingResponse
		} else {
			bookingPath := priceCheckResponse.Links.Book.HRef
			bookingUrl := fmt.Sprintf(m.Settings.BaseEndPoint + bookingPath)

			bookingResponse := m.SendBookingRequest(hbeBookingRequest, bookingUrl)
			if bookingResponse == nil {
				hbeBookingResponse.BookingStatus = models.BookingStatusFailedEnum
				hbeBookingResponse.ErrorMessages = []*models.ErrorMessage{
					&models.ErrorMessage{Message: "Failed to booking reservation"}}
				return hbeBookingResponse
			} else if bookingResponse.BookingError != nil {
				if bookingResponse.BookingError.Type == BookingErrorPriceMismatch || bookingResponse.BookingError.Type == BookingErrorRoomsUnavailable || bookingResponse.BookingError.Type == BookingErrorUnauthenticated || bookingResponse.BookingError.Type == BookingErrorUnauthorized {
					hbeBookingResponse.BookingStatus = models.BookingStatusFailedRestartEnum
				} else {
					hbeBookingResponse.BookingStatus = models.BookingStatusFailedEnum
				}
				hbeBookingResponse.ErrorMessages = []*models.ErrorMessage{
					&models.ErrorMessage{Message: bookingResponse.BookingError.Message}}
				return hbeBookingResponse
			}

			mapping_bookresponse_to_hbe(bookingResponse, hbeBookingRequest, hbeBookingResponse)

			if hbeBookingResponse.Booking != nil {
				hbeBookingResponse.Booking.Total = totalPrice
			}

			return hbeBookingResponse
		}
	} else {
		// if priceCheckResponse.Status == PriceCheckStatusSoldOut {
		// 	hbeBookingResponse.BookingStatus = models.BookingStatusFailedRestartEnum
		// 	hbeBookingResponse.ErrorMessages = []*models.ErrorMessage{
		// 		&models.ErrorMessage{Message: "Failed to booking reservation"}}
		// 	return hbeBookingResponse
		// } else {
		// 	hbeBookingResponse.BookingStatus = models.BookingStatusFailedEnum
		// 	hbeBookingResponse.ErrorMessages = []*models.ErrorMessage{
		// 		&models.ErrorMessage{Message: "Failed to booking reservation"}}
		// 	return hbeBookingResponse
		// }
		hbeBookingResponse.BookingStatus = models.BookingStatusFailedRestartEnum
		hbeBookingResponse.ErrorMessages = []*models.ErrorMessage{
			&models.ErrorMessage{Message: "Failed to booking reservation"}}
		return hbeBookingResponse
	}
}

func (m *RapidClient) SearchRequest(hotelSearchRequest *models.HotelSearchRequest) *models.HotelSearchResponse {

	hotelSearchResponse := &models.HotelSearchResponse{}

	request := m.NewSearchRequest()

	mapping_hbe_to_searchrequest(hotelSearchRequest, request, m.Settings)

	requests := SplitBatchSearchRequests(request, m.Settings.HotelsPerBatch)

	response := m.SendSearchRequests(hotelSearchRequest, requests)

	//m.SetInstructions(response.Hotels)

	m.mapping_searchresponse_to_hbe(response.Hotels, hotelSearchRequest, hotelSearchResponse, m.RepositoryFactory)

	return hotelSearchResponse

}
func (m *RapidClient) GetInstructions(hotels []*Hotel) {
	for _, hotel := range hotels {
		hotel.CheckInInstructions = ""
		hotel.SpecialInstructions = ""
	}
}
func (m *RapidClient) SetInstructions(hotels []*Hotel) {

	if m.Log == nil {
		m.Log = utils.CreateRootLogScope()
	}
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})
	//GetPropertyURL := "https://api.ean.com/2.3/properties/content"

	for _, hotel := range hotels {
		urlParameters := fmt.Sprintf("?language=%s&property_id=%s", "en-US", hotel.PropertyId)
		httpClient := roomresutils.NewIntegrationHttp(m.Settings.PropertyEndPoint, m.CreateHttpSearchHeaders())
		httpResponse := httpClient.SendRequestWithCompression(
			&roomresutils.IntegrationHttpRequest{
				Method:        "GET",
				UrlParameters: urlParameters,
			})
		body := httpResponse.ResponseBody

		p := map[string]Property{}
		error := json.Unmarshal(body, &p)
		if error != nil {
			logScope.LogEvent(roomresutils.EventTypeError, "\nGetting Property information parsing error=\n", error.Error())
			logScope.LogEvent(roomresutils.EventTypeError, "\nGetting Property information response=\n", fmt.Sprintf("%s", body))
		}

		hotel.CheckInInstructions = p[hotel.PropertyId].CheckIn.Instructions
		hotel.SpecialInstructions = p[hotel.PropertyId].CheckIn.SpecialInstructions
	}

}
func (m *RapidClient) SendSearchRequest(hotelSearchRequest *models.HotelSearchRequest, request *SearchRequest) *SearchResponse {

	requestedAt := time.Now().UTC()

	var supplierHotelDetailsLogFlag bool
	var supplierBookingDetailsLogFlag bool

	if hotelSearchRequest.Details {
		if len(hotelSearchRequest.SpecificRoomRefs) > 0 {
			supplierBookingDetailsLogFlag = true
		} else {
			supplierHotelDetailsLogFlag = true
		}
	}

	if m.Log == nil {
		m.Log = utils.CreateRootLogScope()
	}
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})
	searchEndPoint := m.Settings.SearchEndPoint
	httpClient := roomresutils.NewIntegrationHttp(searchEndPoint, m.CreateHttpSearchHeaders())

	var environment string
	if m.Settings.ProviderId == RapidOtaProviderId {
		environment = "hotel_only"
	} else if m.Settings.ProviderId == RapidPkgProviderId {
		environment = "hotel_package"
	} else if m.Settings.ProviderId == HotelCollectProviderId {
		environment = "hotel_only"
	}

	var rate_cnt int
	if hotelSearchRequest.Details == true {
		rate_cnt = 100
	} else {
		rate_cnt = 1
	}
	hotelIds := request.PropertyIds
	hotelStr := ""
	for _, hotelId := range hotelIds {
		hotelStr += "&property_id=" + hotelId
	}
	var urlParameters string
	urlParameters = fmt.Sprintf("?checkin=%s&checkout=%s&currency=%s&language=%s&country_code=%s&sales_channel=%s&sales_environment=%s&sort_type=%s&rate_plan_count=%d&partner_point_of_sale=%s&billing_terms=%s&payment_terms=%s",
		request.CheckIn,
		request.CheckOut,
		request.Currency,
		request.Language,
		request.CountryCode,
		// request.PropertyIds[0],
		request.SalesChannel,
		environment,
		request.SortType,
		rate_cnt,
		m.Settings.PartnerPointOfSale, m.Settings.BillingTerms, m.Settings.PaymentTerms)

	urlParameters += request.Occupancy
	urlParameters += hotelStr

	if m.Settings.ProviderId == HotelCollectProviderId {
		urlParameters = urlParameters + "&filter=property_collect"
	}

	if !(m.Settings.ProviderId == HotelCollectProviderId || m.Settings.ProviderId == RapidOtaProviderId) {
		urlParameters = urlParameters + "&rate_option=member"
	}

	if supplierHotelDetailsLogFlag {
		m.ProviderActivityLogTaskQueueManager.AddTaskItem(&roomresutils.TaskItem{
			Payload: &model.ProviderActivityLogPayload{
				ActionTypeId: model.ProviderActivityType_HotelDetailsRequest,
				ActionId:     hotelSearchRequest.ActionId,
				UserId:       hotelSearchRequest.UserId,
				AgencyId:     hotelSearchRequest.AgencyId,
				ProviderId:   hotelSearchRequest.ProviderId,
				ProfileId:    repository.ProfileIdAuEnum,
				AcquiredAt:   requestedAt,
				LogData:      urlParameters,
			},
		})
	}

	if supplierBookingDetailsLogFlag {
		m.ProviderActivityLogTaskQueueManager.AddTaskItem(&roomresutils.TaskItem{
			Payload: &model.ProviderActivityLogPayload{
				ActionTypeId: model.ProviderActivityType_BookingDetailsRequest,
				ActionId:     hotelSearchRequest.ActionId,
				UserId:       hotelSearchRequest.UserId,
				AgencyId:     hotelSearchRequest.AgencyId,
				ProviderId:   hotelSearchRequest.ProviderId,
				ProfileId:    repository.ProfileIdAuEnum,
				AcquiredAt:   requestedAt,
				LogData:      urlParameters,
			},
		})
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendSearchRequest - request data", fmt.Sprintf("%s %s", roomresutils.HeadersToString(httpClient.Headers), urlParameters))
	}

	httpResponse := httpClient.SendRequestWithCompression(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})
	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" 2. SendSearchRequest - request", urlParameters)
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" 2. SendSearchRequest - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" 2. SendSearchRequest - error", fmt.Sprintf("%s", httpResponse.Err.Error()))
		return nil
	}
	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" 3. SendSearchRequest - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	/*
		just a code to find tag
		if hotelSearchRequest.Details && CheckDatesExclusionTag(fmt.Sprintf("%s", httpResponse.ResponseBody)) {
			logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" EXCLUSIONDATES - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		}
	*/

	hotels := []*Hotel{}
	err := json.Unmarshal([]byte(httpResponse.ResponseBody), &hotels)
	//hotelJson, _ := json.Marshal(hotels)
	//fmt.Printf("hotelJson = %s\n", hotelJson)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" 4. SendSearchRequest - request", urlParameters)
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" 4. SendSearchRequest - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" 4. SendSearchRequest - deserialization error", fmt.Sprintf("%s", err.Error()))
		return nil
	}

	if supplierHotelDetailsLogFlag {
		m.ProviderActivityLogTaskQueueManager.AddTaskItem(&roomresutils.TaskItem{
			Payload: &model.ProviderActivityLogPayload{
				ActionTypeId: model.ProviderActivityType_HotelDetailsResponse,
				ActionId:     hotelSearchRequest.ActionId,
				UserId:       hotelSearchRequest.UserId,
				AgencyId:     hotelSearchRequest.AgencyId,
				ProviderId:   hotelSearchRequest.ProviderId,
				ProfileId:    repository.ProfileIdAuEnum,
				AcquiredAt:   requestedAt,
				LogData:      fmt.Sprintf("%s", httpResponse.ResponseBody),
			},
		})
	}

	if supplierBookingDetailsLogFlag {
		m.ProviderActivityLogTaskQueueManager.AddTaskItem(&roomresutils.TaskItem{
			Payload: &model.ProviderActivityLogPayload{
				ActionTypeId: model.ProviderActivityType_BookingDetailsResponse,
				ActionId:     hotelSearchRequest.ActionId,
				UserId:       hotelSearchRequest.UserId,
				AgencyId:     hotelSearchRequest.AgencyId,
				ProviderId:   hotelSearchRequest.ProviderId,
				ProfileId:    repository.ProfileIdAuEnum,
				AcquiredAt:   requestedAt,
				LogData:      fmt.Sprintf("%s", httpResponse.ResponseBody),
			},
		})
	}

	return &SearchResponse{
		Hotels: hotels,
	}
}

func (m *RapidClient) SendPriceCheckRequest(bookingRequest *models.BookingRequest) *PriceCheckResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})
	if m.Log == nil {
		m.Log = utils.CreateRootLogScope()
	}

	request := m.NewPriceCheckRequest()
	mapping_hbe_to_pricecheckrequest(bookingRequest, request)
	url := fmt.Sprintf(m.Settings.PreBookingEndPoint+"/%s/rooms/%s/rates/%s",
		request.PropertyId,
		request.RoomId,
		request.RateId,
	)
	httpClient := roomresutils.NewIntegrationHttp(url, m.CreateHttpPriceCheckHeaders())
	var urlParameters string
	urlParameters = fmt.Sprintf("?token=%s", request.Token)

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" 1. SendPriceCheckRequest - request", fmt.Sprintf("%s %s", roomresutils.HeadersToString(httpClient.Headers), urlParameters))
	}

	m.ProviderLogRepository.CreateLogRecord(m.Settings.ProviderId, repository.ProviderLogType_PriceCheckRequest, bookingRequest.InternalRef, urlParameters)

	httpResponse := httpClient.SendRequestWithCompression(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	m.ProviderLogRepository.CreateLogRecord(m.Settings.ProviderId, repository.ProviderLogType_PriceCheckResponse, bookingRequest.InternalRef, string(httpResponse.ResponseBody))

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" 2. SendPriceCheckRequest - request", urlParameters)
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" 2. SendPriceCheckRequest - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" 2. SendPriceCheckRequest - error", fmt.Sprintf("%s", httpResponse.Err.Error()))
		return nil
	}
	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" 3. SendPriceCheckRequest - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	var priceCheckResponse PriceCheckResponse
	error := json.Unmarshal(httpResponse.ResponseBody, &priceCheckResponse)
	if error != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" 4. SendPriceCheckRequest - request", urlParameters)
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" 4. SendPriceCheckRequest - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" 4. SendPriceCheckRequest - deserialization error", fmt.Sprintf("%s", error.Error()))
		return nil
	}

	if priceCheckResponse.Status == "" { //error case
		errorResp := &RapidResponseError{}
		errorResponse := json.Unmarshal(httpResponse.ResponseBody, errorResp)
		if errorResponse != nil {
			logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" 4. SendPriceCheckRequest - deserialize error(ErrorResponse)", errorResponse.Error())

			return nil
		}

		priceCheckResponse.PriceCheckError = errorResp
	}

	return &priceCheckResponse

}
func (m *RapidClient) SendBookingRequest(hbeBookingRequest *models.BookingRequest, bookingUrl string) *BookingResponse {
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	bookingResponse := BookingResponse{}

	httpClient := roomresutils.NewIntegrationHttp(bookingUrl, m.CreateHttpBookingHeaders())
	requestData, requestDataLog := GenerateBookingRequestString(hbeBookingRequest, m.Settings, m.CryptAction)

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendBookingRequest - request data", fmt.Sprintf("%s %s", roomresutils.HeadersToString(httpClient.Headers), requestDataLog))
	}

	m.ProviderLogRepository.CreateLogRecord(m.Settings.ProviderId, repository.ProviderLogType_BookingMakeRequest, hbeBookingRequest.InternalRef, string(requestDataLog))

	httpResponse, errResponseA := httpClient.Send(requestData)

	m.ProviderLogRepository.CreateLogRecord(m.Settings.ProviderId, repository.ProviderLogType_BookingMakeResponse, hbeBookingRequest.InternalRef, string(httpResponse))

	if errResponseA != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingRequest - request", fmt.Sprintf("%s", string(requestDataLog)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingRequest - response", fmt.Sprintf("%s", string(httpResponse)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingRequest - error", errResponseA.Error())
		return nil
	}
	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" SendBookingRequest - response data", fmt.Sprintf("%s", httpResponse))
	}

	errorResponse := json.Unmarshal(httpResponse, &bookingResponse)
	if errorResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingRequest - request", fmt.Sprintf("%s", string(requestDataLog)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingRequest - response", fmt.Sprintf("%s", string(httpResponse)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingRequest - deserialize error", errorResponse.Error())
		return nil
	}

	if bookingResponse.ItineraryId == "" { //it is not from success code(201)
		errorResp := &RapidResponseError{}
		errorResponse = json.Unmarshal(httpResponse, errorResp)
		if errorResponse != nil {
			logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendBookingRequest - deserialize error(ErrorResponse)", errorResponse.Error())

			return nil
		}

		bookingResponse.BookingError = errorResp
	}

	return &bookingResponse
}

func (m *RapidClient) Init() {
	m.Log = utils.CreateRootLogScope()

}
func (m *RapidClient) GetBookingInfoFromCancelRequest(bookingCancelRequest *models.BookingCancelRequest, bookingEmail string) BookingInformationResponse {

	if m.Log == nil {
		m.Log = utils.CreateRootLogScope()
	}
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	itineraryURL := m.Settings.ItineraryEndPoint //"https://test.ean.com/2.3/itineraries/"

	/*if m.Settings.ItineraryEndPoint != "" {
		itineraryURL = m.Settings.ItineraryEndPoint
	}*/

	bookingInfoUrl := itineraryURL + "/" + bookingCancelRequest.Ref

	//urlParameters := fmt.Sprintf("?email=%s", "support@room-res.com")
	urlParameters := fmt.Sprintf("?email=%s", bookingEmail)

	httpClientForInfo := roomresutils.NewIntegrationHttp(bookingInfoUrl, m.CreateHttpSearchHeaders())

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" 1. GetBookingInfoFromCancelRequest - request", fmt.Sprintf("%s %s", roomresutils.HeadersToString(httpClientForInfo.Headers), bookingInfoUrl+urlParameters))
	}

	httpResponseForInfo := httpClientForInfo.SendRequestWithCompression(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	if httpResponseForInfo.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" 2. GetBookingInfoFromCancelRequest - request", bookingInfoUrl+urlParameters)
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" 2. GetBookingInfoFromCancelRequest - response", fmt.Sprintf("%s", httpResponseForInfo.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" 2. GetBookingInfoFromCancelRequest - error", fmt.Sprintf("%s", httpResponseForInfo.Err.Error()))
		return BookingInformationResponse{}
	}
	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" 3. GetBookingInfoFromCancelRequest - response", fmt.Sprintf("%s", httpResponseForInfo.ResponseBody))
	}

	body := httpResponseForInfo.ResponseBody
	bookingInfo := BookingInformationResponse{}
	error := json.Unmarshal(body, &bookingInfo)
	if error != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" 4. GetBookingInfoFromCancelRequest - request", bookingInfoUrl+urlParameters)
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" 4. GetBookingInfoFromCancelRequest - response", fmt.Sprintf("%s", httpResponseForInfo.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" 4. GetBookingInfoFromCancelRequest - deserialization error", fmt.Sprintf("%s", error.Error()))
	}
	return bookingInfo

}
func (m *RapidClient) CancelBooking(bookingCancelRequest *models.BookingCancelRequest) *models.BookingCancelResponse {

	if m.Log == nil {
		m.Log = utils.CreateRootLogScope()
	}
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})
	bookingInfo := m.GetBookingInfoFromCancelRequest(bookingCancelRequest, "bookings@room-res.com")

	if len(bookingInfo.Rooms) == 0 {
		bookingInfo = m.GetBookingInfoFromCancelRequest(bookingCancelRequest, "support@room-res.com")
	}

	statusCnt := 0
	for _, room := range bookingInfo.Rooms {
		if room.Links != nil {
			cancelUrl := room.Links.CancelLink.HRef
			httpClient := roomresutils.NewIntegrationHttp(m.Settings.BaseEndPoint+cancelUrl, m.CreateHttpSearchHeaders())

			if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
				logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" 1. CancelBooking - request", fmt.Sprintf("%s %s", roomresutils.HeadersToString(httpClient.Headers), cancelUrl))
			}

			m.ProviderLogRepository.CreateLogRecord(m.Settings.ProviderId, repository.ProviderLogType_BookingCancelRequest, bookingCancelRequest.InternalRef, cancelUrl)

			httpResponse := httpClient.SendRequest(
				&roomresutils.IntegrationHttpRequest{
					Method:        "DELETE",
					UrlParameters: "",
				})
			if httpResponse.Response.Status == "204 No Content" {
				statusCnt++
			}

			m.ProviderLogRepository.CreateLogRecord(m.Settings.ProviderId, repository.ProviderLogType_BookingCancelResponse, bookingCancelRequest.InternalRef, string(httpResponse.ResponseBody))

			logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" 1.2 CancelBooking - response", fmt.Sprintf("%s", httpResponse.ResponseBody))

			if httpResponse.Err != nil {
				logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" 2. CancelBooking - request", cancelUrl)
				logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" 2. CancelBooking - error", fmt.Sprintf("%s", httpResponse.Err.Error()))
				return &models.BookingCancelResponse{}
			}

		} else {
			logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" 2. CancelBooking - error", "no links")
			return &models.BookingCancelResponse{}
		}
	}
	var bookCancelResponse *models.BookingCancelResponse
	bookCancelResponse = new(models.BookingCancelResponse)

	if statusCnt == len(bookingInfo.Rooms) && len(bookingInfo.Rooms) > 0 {
		bookCancelResponse.Status = "200"
	} else {
		bookCancelResponse.Status = ""
	}

	bookCancelResponse.InternalRef = bookingCancelRequest.Ref
	bookCancelResponse.Ref = bookingCancelRequest.Ref
	return bookCancelResponse

}

func (m *RapidClient) SendSearchRequests(hotelSearchRequest *models.HotelSearchRequest, searchRequests []*SearchRequest) *SearchResponse {
	closableChannel := NewClosableChannel()
	var responses []*SearchResponse
	var i int = 0
	var maxBatches int = m.Settings.NumberOfThreads
	if len(searchRequests) < maxBatches {
		maxBatches = len(searchRequests)
	}
	for i < maxBatches {
		go m.SendSearchRequestChannel(hotelSearchRequest, closableChannel, searchRequests[i])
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
			go m.SendSearchRequestChannel(hotelSearchRequest, closableChannel, searchRequests[i])
			i++
		}
	}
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

func (m *RapidClient) SendSearchRequestChannel(hotelSearchRequest *models.HotelSearchRequest, closableChannel *ClosableChannel, searchRequest *SearchRequest) {

	defer func() {
		if err := recover(); err != nil {
			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	searchResponse := m.SendSearchRequest(hotelSearchRequest, searchRequest)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- searchResponse
	})
}

func (m *RapidClient) GetBookingInfo(request *models.BookingInfoRequest) *models.BookingInfoResponse {

	hbeBookingInfo := models.BookingInfoResponse{}
	if m.Log == nil {
		m.Log = utils.CreateRootLogScope()
	}
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})
	var urlParameters string
	urlParameters = fmt.Sprintf("?email=%s",
		request.BookingEmail)

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BookingInformationEndPoint+"/"+request.BookingId, m.CreateHttpSearchHeaders())

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" GetBookingInfo - request ", fmt.Sprintf("%s %s", roomresutils.HeadersToString(httpClient.Headers), m.Settings.BookingInformationEndPoint+"/"+request.BookingId+urlParameters))
	}

	httpResponse := httpClient.SendRequestWithCompression(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingInfo - request", fmt.Sprintf("%s", urlParameters))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingInfo - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingInfo - error", httpResponse.Err.Error())
		return nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" GetBookingInfo - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}
	bookingInformationResponse := BookingInformationResponse{}
	err := json.Unmarshal(httpResponse.ResponseBody, &bookingInformationResponse)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingInfo - request", fmt.Sprintf("%s", urlParameters))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingInfo - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingInfo - deserialize error", err.Error())
		return nil
	}

	hbeBookingInfo.BookingId = bookingInformationResponse.ItineraryId
	hbeBookingInfo.HotelPhoneNumber = ""
	hbeBookingInfo.HotelSupplierId = fmt.Sprintf("%d", request.ProviderId)

	m.mapping_bookinginfo_hbe(request, &bookingInformationResponse, &hbeBookingInfo)

	hbeBookingInfo.Detail = string(httpResponse.ResponseBody)

	/*
		bookingCancelRequest := &hbecommon.BookingCancelRequest{
			BaseRequest:          request.BaseRequest,
			InternalRef:          "",
			Ref:                  request.BookingId,
		}

		bookingInfo := m.GetBookingInfoFromCancelRequest(bookingCancelRequest, "bookings@room-res.com")

		if len(bookingInfo.Rooms) == 0 {
			bookingInfo = m.GetBookingInfoFromCancelRequest(bookingCancelRequest, "support@room-res.com")
		}

		m.mapping_bookinginfocancel_hbe(&bookingInfo, &hbeBookingInfo)
	*/

	return &hbeBookingInfo
}

func (m *RapidClient) GetPaymentOptions(paymentOptionUrl string) *PaymentOptionResposne {

	if m.Log == nil {
		m.Log = utils.CreateRootLogScope()
	}
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	//paymentOptionUrl = strings.ReplaceAll(paymentOptionUrl, "2.3", "v3")

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BaseEndPoint+paymentOptionUrl, m.CreateHttpSearchHeaders())

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" GetPaymentOptions - request ", fmt.Sprintf("%s %s", roomresutils.HeadersToString(httpClient.Headers), m.Settings.BaseEndPoint+paymentOptionUrl))
	}

	httpResponse := httpClient.SendRequestWithCompression(
		&roomresutils.IntegrationHttpRequest{
			Method: "GET",
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetPaymentOptions - request", fmt.Sprintf("%s", m.Settings.BaseEndPoint+paymentOptionUrl))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetPaymentOptions - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetPaymentOptions - error", httpResponse.Err.Error())
		return nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" GetPaymentOptions - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}
	paymentOptionResposne := &PaymentOptionResposne{}
	err := json.Unmarshal(httpResponse.ResponseBody, &paymentOptionResposne)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetPaymentOptions - request", fmt.Sprintf("%s", m.Settings.BaseEndPoint+paymentOptionUrl))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetPaymentOptions - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetPaymentOptions - deserialize error", err.Error())
		return nil
	}

	for _, item := range paymentOptionResposne.CreditCard.CardOptions {
		item.ProcessingCountry = "AU"
	}

	return paymentOptionResposne
}

func (m *RapidClient) GetDepositPolicies(url string) []*DepositPolicy {

	if m.Log == nil {
		m.Log = utils.CreateRootLogScope()
	}
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BaseEndPoint+url, m.CreateHttpSearchHeaders())

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" GetDepositPolicies - request ", fmt.Sprintf("%s %s", roomresutils.HeadersToString(httpClient.Headers), m.Settings.BaseEndPoint+url))
	}

	httpResponse := httpClient.SendRequestWithCompression(
		&roomresutils.IntegrationHttpRequest{
			Method: "GET",
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetDepositPolicies - request", fmt.Sprintf("%s", m.Settings.BaseEndPoint+url))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetDepositPolicies - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetDepositPolicies - error", httpResponse.Err.Error())
		return nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" GetDepositPolicies - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}
	result := []*DepositPolicy{}
	err := json.Unmarshal(httpResponse.ResponseBody, &result)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetDepositPolicies - request", fmt.Sprintf("%s", m.Settings.BaseEndPoint+url))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetDepositPolicies - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetDepositPolicies - deserialize error", err.Error())
		return nil
	}

	return result
}

func (m *RapidClient) mapping_bookinginfocancel_hbe(bookingInfo *BookingInformationResponse, hbeBookingInfo *models.BookingInfoResponse) {

	for _, room := range bookingInfo.Rooms {

		if room.Rate != nil && room.Rate.CancelRefund != nil {

			value, err := strconv.ParseFloat(room.Rate.CancelRefund.Amount, 64)

			if err == nil {
				hbeBookingInfo.TotalAmount += float32(value)
			}
		}
	}
}

func (m *RapidClient) mapping_bookinginfo_hbe(request *models.BookingInfoRequest, bookingInfo *BookingInformationResponse, hbeBookingInfo *models.BookingInfoResponse) {

	hbeBookingInfo.BookingId = bookingInfo.ItineraryId

	//  Rapid returns Expedia support phone instead of the hotel phone - do not use it here , use hotel content instead
	hbeBookingInfo.HotelPhoneNumber = "" //PhoneNumberString(bookingInfo.Phone)

	for _, room := range bookingInfo.Rooms {

		hbeBookingInfo.Status += room.Status

		if room.Rate != nil && room.Rate.Pricing != nil && room.Rate.Pricing.Totals != nil && room.Rate.Pricing.Totals.Inclusive != nil {

			if strings.ToLower(room.Status) == "canceled" && room.Rate.Refundable {

				nonRefundable, cancellationDealineStr := m.GenerateCancellationDeadline(room.Rate.CancelPenalty)

				m.Log.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" mapping_bookinginfo_hbe 1", fmt.Sprintf("%s", cancellationDealineStr))

				if !nonRefundable {

					cancellationDealine, err := time.Parse(utils.LayoutYYYYMMDD, cancellationDealineStr)

					if err == nil {

						if request.CancelledAt.Valid && request.CancelledAt.Time.Before(cancellationDealine) {

							m.Log.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+" mapping_bookinginfo_hbe 2", fmt.Sprintf("%s, %v", cancellationDealineStr, request.CancelledAt.Time))

							continue
						}
					}
				}
			}

			value, err := strconv.ParseFloat(room.Rate.Pricing.Totals.Inclusive.BillableCurrency.Value, 64)

			if err == nil {
				hbeBookingInfo.TotalAmount += float32(value)
			}

			if room.Rate.NonRefundableDateRanges != nil {

				hbeBookingInfo.NonRefundableDateRanges = []*models.NonRefundableDateRange{}

				for _, dateRange := range room.Rate.NonRefundableDateRanges {

					hbeBookingInfo.NonRefundableDateRanges = append(hbeBookingInfo.NonRefundableDateRanges,
						&models.NonRefundableDateRange{Start: dateRange.Start, End: dateRange.End})
				}
			}
		}
	}

}

func (m *RapidClient) FindBookingInfo(request *models.FindBookingInfoRequest) *models.BookingInfoResponse {
	return &models.BookingInfoResponse{HotelPhoneNumber: ""}
}

func (m *RapidClient) ListBookingReport(request *models.BookingReportRequest) *models.BookingReportResponse {

	return nil
}

func (m *RapidClient) SendSpecialRequest(bookingSpecialRequestRequest *models.BookingSpecialRequestRequest) *models.BookingSpecialRequestResponse {
	return nil
}

func (m *RapidClient) GetRoomCxl(roomCxlRequest *models.RoomCxlRequest) *models.RoomCxlResponse {
	return nil
}

func (m *RapidClient) CancelBookingConfirm(bookingCancelConfirmationRequest *models.BookingCancelConfirmationRequest) *models.BookingCancelConfirmationResponse {
	return nil
}
