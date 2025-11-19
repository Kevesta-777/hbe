package holidaytaxis

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"strings"

	model "roomres/model"

	roomresutils "roomres/utils"
)

type HolidayTaxClient struct {
	Settings *HolidayTaxSettings

	Log roomresutils.ILog
}

type HolidayTaxSettings struct {
	ApiKey   string `json:"ApiKey"`
	AgentRef string `json:"AgentRef"`

	NumberOfThreads int `json:"NumberOfThreads"`
	SmartTimeout    int `json:"SmartTimeout"`

	SearchEndPoint             string `json:"SearchEndPoint"`
	BookingEndPoint            string `json:"BookingEndPoint"`
	BookingCancelEndPoint      string `json:"BookingCancelEndPoint"`
	BookingDetailsEndpoint     string `json:"BookingDetailsEndpoint"`
	BookingUpdateEndPoint      string `json:"BookingUpateEndPoint"`
	GetAllRoutesEndpoint       string `json:"GetAllRoutesEndpoint"`
	GetPickupLocationsEndpoint string `json:"GetPickupLocationsEndpoint"`

	CreditCardInfo *models.CreditCardInfo `json:"CreditCard"`
}

type HolidayTaxSettingsData struct {
	Settings *HolidayTaxSettings `json:"Settings"`
}

func NewTransferBookingProvider(transferProviderSettings *models.TransferProviderSettings, log roomresutils.ILog) *HolidayTaxClient {

	settings := &HolidayTaxSettings{}

	err := json.Unmarshal([]byte(transferProviderSettings.Metadata), &settings)
	if err != nil {
		fmt.Printf("Error : settings : %s", transferProviderSettings.Metadata)
	}

	client := &HolidayTaxClient{
		Settings: settings,

		Log: log,
	}

	return client
}

func NewTransferBookingProviderByDbProfile(settingStr string, log roomresutils.ILog) *HolidayTaxClient {

	settings := &HolidayTaxSettingsData{}

	err := json.Unmarshal([]byte(settingStr), &settings)
	if err != nil {
		fmt.Printf("Error : settings : %s", settingStr)
	}

	client := &HolidayTaxClient{
		Settings: settings.Settings,

		Log: log,
	}

	return client
}

func (m *HolidayTaxClient) CreateHttpHeaders() map[string]string {
	fmt.Println("CreateHttpHeaders", m.Settings.ApiKey, m.Settings.AgentRef)
	return map[string]string{
		"Content-Type": "application/json",
		"Accept":       "application/json",
		"API_KEY":      m.Settings.ApiKey,
		"AGENT_REF":    m.Settings.AgentRef,
	}
}

func (m *HolidayTaxClient) CreateHttpHeadersForHolidayTaxis() map[string]string {
	return map[string]string{
		"Accept":           "application/json",
		"X-Requested-With": "xmlhttprequest",
	}
}

func (m *HolidayTaxClient) SearchRequest(transferSearchRequest *model.TransferSearchRequest) *model.TransferSearchResponse {
	response, _ := m.SendSearchRequest(transferSearchRequest)

	return response
}

func (m *HolidayTaxClient) MakeBooking(bookingRequest *model.TransferBookingRequest) (*model.TransferBookingResponse, error) {
	fmt.Printf("Called MakeBooking = %+v\n", bookingRequest)

	//trick for port to air
	transfer := bookingRequest.Request.Transfers[0]
	oldCodeType := transfer.ToDetails.CodeType
	if transfer.FromDetails.CodeType == "PRT" && transfer.ToDetails.CodeType == "AIR" {
		transfer.ToDetails.CodeType = "GEO"
	}

	if transfer.ToDetails.Accommodation != nil {
		transfer.ToDetails.Accommodation.CodeType = transfer.ToDetails.CodeType
	}

	if transfer.FromDetails.Accommodation != nil {
		transfer.FromDetails.Accommodation.CodeType = transfer.FromDetails.CodeType
	}

	transfer.Saleprice = roomresutils.StringFloatNormalisation(transfer.Saleprice)

	if bookingRequest.Request != nil && bookingRequest.Request.Pricing != nil {
		bookingRequest.Request.Pricing.SalePrice = roomresutils.StringFloatNormalisation(bookingRequest.Request.Pricing.SalePrice)
	}

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BookingEndPoint, m.CreateHttpHeaders())

	requestData, _ := json.Marshal(bookingRequest)
	fmt.Printf("requestData = %s\n", requestData)

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBody:          requestData,
			RequestBodySpecified: true,
		})

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "HolidayTaxis BookingEvent - request data", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeInfo1, "HolidayTaxis BookingEvent - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	if httpResponse.Err != nil {

		logScope.LogEvent(roomresutils.EventTypeError, "HolidayTaxis BookingEvent - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "HolidayTaxis BookingEvent - request", httpResponse.Err.Error())
	}

	bookingResponse := &model.TransferBookingResponse{}

	errResponse := json.Unmarshal(httpResponse.ResponseBody, bookingResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "HolidayTaxis BookingEvent - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "HolidayTaxis BookingEvent - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, "HolidayTaxis BookingEvent - deserialization", fmt.Sprintf("%v", errResponse))
		return nil, errResponse
	}

	if bookingResponse.Error != nil {
		if transfer.FromDetails.CodeType == "PRT" && transfer.ToDetails.Code2 != "" {
			transfer.ToDetails.CodeType = oldCodeType
			transfer.ToDetails.Code = transfer.ToDetails.Code2

			httpClient = roomresutils.NewIntegrationHttp(m.Settings.BookingEndPoint, m.CreateHttpHeaders())

			requestData, _ = json.Marshal(bookingRequest)
			fmt.Printf("requestData(again) = %s\n", requestData)

			httpResponse = httpClient.SendRequest(
				&roomresutils.IntegrationHttpRequest{
					Method:               "POST",
					UrlParameters:        "",
					RequestBody:          requestData,
					RequestBodySpecified: true,
				})

			if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

				logScope.LogEvent(roomresutils.EventTypeInfo1, "HolidayTaxis BookingEvent - response data", fmt.Sprintf("%s", requestData))
				logScope.LogEvent(roomresutils.EventTypeInfo1, "HolidayTaxis BookingEvent - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
			}

			if httpResponse.Err != nil {

				logScope.LogEvent(roomresutils.EventTypeError, "HolidayTaxis BookingEvent - request", fmt.Sprintf("%s", requestData))
				logScope.LogEvent(roomresutils.EventTypeError, "HolidayTaxis BookingEvent - request", httpResponse.Err.Error())
			}

			bookingResponse = &model.TransferBookingResponse{}

			errResponse = json.Unmarshal(httpResponse.ResponseBody, bookingResponse)

			if errResponse != nil {
				logScope.LogEvent(roomresutils.EventTypeError, "HolidayTaxis BookingEvent - deserialization", fmt.Sprintf("%s", requestData))
				logScope.LogEvent(roomresutils.EventTypeError, "HolidayTaxis BookingEvent - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
				logScope.LogEvent(roomresutils.EventTypeError, "HolidayTaxis BookingEvent - deserialization", fmt.Sprintf("%v", errResponse))
				return nil, errResponse
			}
		}
	}

	if bookingResponse.Error != nil {
		if transfer.FromDetails.CodeType == "PRT" && transfer.FromDetails.Code2 != "" {
			transfer.ToDetails.CodeType = oldCodeType
			transfer.FromDetails.Code = transfer.FromDetails.Code2

			httpClient = roomresutils.NewIntegrationHttp(m.Settings.BookingEndPoint, m.CreateHttpHeaders())

			requestData, _ = json.Marshal(bookingRequest)
			fmt.Printf("requestData(again) = %s\n", requestData)

			httpResponse = httpClient.SendRequest(
				&roomresutils.IntegrationHttpRequest{
					Method:               "POST",
					UrlParameters:        "",
					RequestBody:          requestData,
					RequestBodySpecified: true,
				})

			if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

				logScope.LogEvent(roomresutils.EventTypeInfo1, "HolidayTaxis BookingEvent - response data", fmt.Sprintf("%s", requestData))
				logScope.LogEvent(roomresutils.EventTypeInfo1, "HolidayTaxis BookingEvent - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
			}

			if httpResponse.Err != nil {

				logScope.LogEvent(roomresutils.EventTypeError, "HolidayTaxis BookingEvent - request", fmt.Sprintf("%s", requestData))
				logScope.LogEvent(roomresutils.EventTypeError, "HolidayTaxis BookingEvent - request", httpResponse.Err.Error())
			}

			bookingResponse = &model.TransferBookingResponse{}

			errResponse = json.Unmarshal(httpResponse.ResponseBody, bookingResponse)

			if errResponse != nil {
				logScope.LogEvent(roomresutils.EventTypeError, "HolidayTaxis BookingEvent - deserialization", fmt.Sprintf("%s", requestData))
				logScope.LogEvent(roomresutils.EventTypeError, "HolidayTaxis BookingEvent - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
				logScope.LogEvent(roomresutils.EventTypeError, "HolidayTaxis BookingEvent - deserialization", fmt.Sprintf("%v", errResponse))
				return nil, errResponse
			}
		}
	}

	return bookingResponse, nil
}

func (m *HolidayTaxClient) CancelBooking(bookingReference string, transferId string) (*model.TransferBookingResponse, error) {
	fmt.Printf("Called CancelBooking = %s/%s\n", bookingReference, transferId)

	url := fmt.Sprintf("%s/%s",
		m.Settings.BookingCancelEndPoint,
		bookingReference,
		// transferId,
	)

	httpClient := roomresutils.NewIntegrationHttp(url, m.CreateHttpHeaders())

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "DELETE",
			UrlParameters: "",
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return nil, httpResponse.Err
	}

	fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	searchResponse := &model.TransferBookingResponse{}

	errResponse := json.Unmarshal(httpResponse.ResponseBody, searchResponse)

	if errResponse != nil {
		fmt.Printf("error = %+v\n", errResponse)
		return nil, errResponse
	}

	return searchResponse, nil
}

func (m *HolidayTaxClient) UpdateBooking(bookingRequest *model.TransferBookingUpdateRequest) (*model.TransferBookingResponse, error) {
	fmt.Printf("Called UpdateBooking = %+v\n", bookingRequest)

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BookingUpdateEndPoint, m.CreateHttpHeaders())

	requestData, _ := json.Marshal(bookingRequest)
	fmt.Printf("requestData = %s\n", requestData)

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBody:          requestData,
			RequestBodySpecified: true,
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return nil, httpResponse.Err
	}

	fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	bookingResponse := &model.TransferBookingResponse{}

	errResponse := json.Unmarshal(httpResponse.ResponseBody, bookingResponse)

	if errResponse != nil {
		fmt.Printf("error = %+v\n", errResponse)
		return nil, errResponse
	}

	return bookingResponse, nil

}

func (m *HolidayTaxClient) GetBooking(bookingReference string) (*model.TransferBookingResponse, error) {
	url := fmt.Sprintf("%s/%s",
		m.Settings.BookingDetailsEndpoint,
		bookingReference,
	)

	httpClient := roomresutils.NewIntegrationHttp(url, m.CreateHttpHeaders())

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return nil, httpResponse.Err
	}

	fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	searchResponse := &model.TransferBookingResponse{}

	errResponse := json.Unmarshal(httpResponse.ResponseBody, searchResponse)

	if errResponse != nil {
		fmt.Printf("error = %+v\n", errResponse)
		return nil, errResponse
	}

	return searchResponse, nil
}

func (m *HolidayTaxClient) SendSearchRequest(searchRequest *model.TransferSearchRequest) (*model.TransferSearchResponse, error) {
	fmt.Printf("Called SendSearchRequest = %+v\n", searchRequest)
	var url string = ""
	oldToType := searchRequest.ToType
	if searchRequest.FromType == "PRT" && searchRequest.ToType == "AIR" && strings.Index(searchRequest.ToCode, ",") > -1 {
		searchRequest.ToType = "GEO"
	}

	url = fmt.Sprintf("%s/from/%s/%s/to/%s/%s/travelling/%s",
		m.Settings.SearchEndPoint,
		searchRequest.FromType,
		searchRequest.FromCode,
		searchRequest.ToType,
		searchRequest.ToCode,
		searchRequest.TravelTime,
	)

	if searchRequest.IsReturn && searchRequest.ReturnTime != "" {
		url = url + "/return/" + searchRequest.ReturnTime
	}

	url = fmt.Sprintf("%s/adults/%d/children/%d/infants/%d", url, searchRequest.Adults, searchRequest.Children, searchRequest.Infants)

	httpClient := roomresutils.NewIntegrationHttp(url, m.CreateHttpHeaders())

	fmt.Printf("requestData = %s\n", url)

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return nil, httpResponse.Err
	}

	fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	searchResponse := &model.TransferSearchResponse{}

	errResponse := json.Unmarshal(httpResponse.ResponseBody, searchResponse)

	if errResponse != nil {
		fmt.Printf("error = %+v\n", errResponse)
		return nil, errResponse
	}

	if searchResponse.Error != nil {
		if searchRequest.ToCode2 != "" {
			// try once more with code2, it is just available only From is PRT
			searchRequest.ToType = oldToType

			url = fmt.Sprintf("%s/from/%s/%s/to/%s/%s/travelling/%s",
				m.Settings.SearchEndPoint,
				searchRequest.FromType,
				searchRequest.FromCode,
				searchRequest.ToType,
				searchRequest.ToCode2,
				searchRequest.TravelTime,
			)

			if searchRequest.IsReturn && searchRequest.ReturnTime != "" {
				url = url + "/return/" + searchRequest.ReturnTime
			}

			url = fmt.Sprintf("%s/adults/%d/children/%d/infants/%d", url, searchRequest.Adults, searchRequest.Children, searchRequest.Infants)

			fmt.Printf("requestData(again) = %s\n", url)
			httpClient := roomresutils.NewIntegrationHttp(url, m.CreateHttpHeaders())

			httpResponse = httpClient.SendRequest(
				&roomresutils.IntegrationHttpRequest{
					Method:        "GET",
					UrlParameters: "",
				})

			if httpResponse.Err != nil {
				fmt.Printf("Error:%+v\n", httpResponse.Err)
				return nil, httpResponse.Err
			}

			fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
			searchResponse = &model.TransferSearchResponse{}

			errResponse = json.Unmarshal(httpResponse.ResponseBody, searchResponse)

			if errResponse != nil {
				fmt.Printf("error = %+v\n", errResponse)
				return nil, errResponse
			}
		}
	}

	if searchResponse.Error != nil {
		if searchRequest.FromCode2 != "" {
			// try once more with code2, it is just available only From is PRT
			searchRequest.ToType = oldToType

			url = fmt.Sprintf("%s/from/%s/%s/to/%s/%s/travelling/%s",
				m.Settings.SearchEndPoint,
				searchRequest.FromType,
				searchRequest.FromCode2,
				searchRequest.ToType,
				searchRequest.ToCode2,
				searchRequest.TravelTime,
			)

			if searchRequest.IsReturn && searchRequest.ReturnTime != "" {
				url = url + "/return/" + searchRequest.ReturnTime
			}

			url = fmt.Sprintf("%s/adults/%d/children/%d/infants/%d", url, searchRequest.Adults, searchRequest.Children, searchRequest.Infants)

			fmt.Printf("requestData(again) = %s\n", url)
			httpClient := roomresutils.NewIntegrationHttp(url, m.CreateHttpHeaders())

			httpResponse = httpClient.SendRequest(
				&roomresutils.IntegrationHttpRequest{
					Method:        "GET",
					UrlParameters: "",
				})

			if httpResponse.Err != nil {
				fmt.Printf("Error:%+v\n", httpResponse.Err)
				return nil, httpResponse.Err
			}

			fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
			searchResponse = &model.TransferSearchResponse{}

			errResponse = json.Unmarshal(httpResponse.ResponseBody, searchResponse)

			if errResponse != nil {
				fmt.Printf("error = %+v\n", errResponse)
				return nil, errResponse
			}
		}
	}

	if searchResponse.Error != nil {
		return nil, nil
	}

	if searchResponse.Travelling != nil {
		for _, product := range searchResponse.Travelling.Products {
			product.General.ProductImage = roomresutils.GetImageUrlByProductType(product.General.ProductType)
		}
	}

	return searchResponse, nil
}

func (m *HolidayTaxClient) GetAllRoutes(request *model.GetAllRoutesRequest) *model.GetAllRoutesResponse {
	response, _ := m.SendGetAllRoutesRequest(request)

	return response
}

func (m *HolidayTaxClient) SendGetAllRoutesRequest(searchRequest *model.GetAllRoutesRequest) (*model.GetAllRoutesResponse, error) {
	fmt.Printf("Called SendGetAllRoutesRequest = %+v\n", searchRequest)

	url := fmt.Sprintf("%s/%s/%s",
		m.Settings.GetAllRoutesEndpoint,
		searchRequest.Type,
		searchRequest.Code,
	)

	httpClient := roomresutils.NewIntegrationHttp(url, m.CreateHttpHeaders())

	requestData, _ := json.Marshal(searchRequest)
	fmt.Printf("requestData = %s\n", requestData)

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return nil, httpResponse.Err
	}

	fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	searchResponse := &model.GetAllRoutesResponse{}

	errResponse := json.Unmarshal(httpResponse.ResponseBody, searchResponse)

	if errResponse != nil {
		fmt.Printf("error = %+v\n", errResponse)
		return nil, errResponse
	}

	return searchResponse, nil
}

func (m *HolidayTaxClient) GetPickupLocationByHolidayTaxis(searchRequest *model.GetLocationRequest) (*model.GetLocationResponse, error) {
	fmt.Printf("Called SendSearchRequestByHolidayTaxis = %+v\n", searchRequest)

	urlParam := fmt.Sprintf("?term=%s&element=pickup&pickup=&gatewaytypeid=&gatewaytype=pickup&lang=en&formtab=private_address&location_types[]=gateway&location_types[]=resort&location_types[]=hotel&location_types[]=address",
		searchRequest.Query,
	)

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.GetPickupLocationsEndpoint, m.CreateHttpHeadersForHolidayTaxis())

	fmt.Printf("urlParam = %s\n", urlParam)

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParam,
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return nil, httpResponse.Err
	}

	fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	searchResponse := &model.GetLocationResponse{}

	errResponse := json.Unmarshal(httpResponse.ResponseBody, searchResponse)

	if errResponse != nil {
		fmt.Printf("error = %+v\n", errResponse)
		return nil, errResponse
	}

	return searchResponse, nil
}

func (m *HolidayTaxClient) GetDropoffLocationByHolidayTaxis(searchRequest *model.GetLocationRequest) (*model.GetLocationResponse, error) {
	fmt.Printf("Called GetDropoffLocationByHolidayTaxis = %+v\n", searchRequest)

	urlParam := fmt.Sprintf("?term=%s&element=dropoff&gatewaytype=dropoff&country=%s&pickup_result_language=en&latitude=%s&longitude=%s&gatewaytypeid=&lang=en&formtab=private_address&pickup=%d|%d&location_types[]=resort&location_types[]=hotel&location_types[]=address",
		searchRequest.Query,
		searchRequest.PickupLocation.CountryCode,
		searchRequest.PickupLocation.Latitude,
		searchRequest.PickupLocation.Longitude,
		searchRequest.PickupLocation.AirportId,
		searchRequest.PickupLocation.ResortId,
	)

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.GetPickupLocationsEndpoint, m.CreateHttpHeadersForHolidayTaxis())

	requestData, _ := json.Marshal(searchRequest)
	fmt.Printf("requestData = %s\n", requestData)

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParam,
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return nil, httpResponse.Err
	}

	fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	searchResponse := &model.GetLocationResponse{}

	errResponse := json.Unmarshal(httpResponse.ResponseBody, searchResponse)

	if errResponse != nil {
		fmt.Printf("error = %+v\n", errResponse)
		return nil, errResponse
	}

	return searchResponse, nil
}

func (m *HolidayTaxClient) Init() {

}
