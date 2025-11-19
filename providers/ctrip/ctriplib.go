package ctrip

import (
	"fmt"
	"roomres/hbemodels/models"

	//"net/url"
	"bytes"
	"encoding/json"
	repository "roomres/repository"
	roomresutils "roomres/utils"
	"strconv"
	"sync"
	"time"

	. "github.com/ahmetb/go-linq"
	"github.com/go-errors/errors"
)

type CtripClient struct {
	HotelsPerBatch  int
	NumberOfThreads int
	SmartTimeout    int

	AllianceId string
	SiteId     string
	ApiKey     string

	AuthEndPoint       string
	AuthRefreshEndPont string
	ServiceEndPoint    string

	CommissionProvider models.ICommissionProvider
	RepositoryFactory  *repository.RepositoryFactory

	Log roomresutils.ILog

	AccessToken string

	CtripMethods *CtripMethods
}

func NewHotelBookingProvider(hotelProviderSettings *models.HotelProviderSettings, logging roomresutils.ILog) *CtripClient {

	ctripClient := &CtripClient{

		Log: logging,

		AuthEndPoint:       hotelProviderSettings.AuthEndPoint,
		AuthRefreshEndPont: hotelProviderSettings.AuthRefreshEndPont,
		ServiceEndPoint:    hotelProviderSettings.ServiceEndPoint,

		AllianceId:         hotelProviderSettings.UserName,
		SiteId:             hotelProviderSettings.SiteId,
		ApiKey:             hotelProviderSettings.ApiKey,
		HotelsPerBatch:     hotelProviderSettings.HotelsPerBatch,
		NumberOfThreads:    hotelProviderSettings.NumberOfThreads,
		SmartTimeout:       hotelProviderSettings.SmartTimeout,
		CommissionProvider: hotelProviderSettings.CommissionProvider,
		RepositoryFactory:  hotelProviderSettings.RepositoryFactory,
	}

	logScope := ctripClient.Log.StartLogScope(roomresutils.LogScopeRef{})

	var ctripMethods *CtripMethods

	err := json.Unmarshal([]byte(hotelProviderSettings.Metadata), &ctripMethods)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip Methods", fmt.Sprintf("%s", hotelProviderSettings.Metadata))
	}

	ctripClient.CtripMethods = ctripMethods

	return ctripClient
}

func (m *CtripClient) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "application/json",
	}
}

func (m *CtripClient) PopulateBaseRequest(securityToken *repository.SecurityToken, baseRequest *BaseRequest) *BaseRequest {
	baseRequest.AllianceId = m.AllianceId
	baseRequest.SiteId = m.SiteId
	baseRequest.ApiKey = m.ApiKey

	if securityToken != nil {
		baseRequest.AccessToken = securityToken.AccessToken
	}

	return baseRequest
}

func (m *CtripClient) PopulateBaseServiceRequest(serviceRequest *ServiceRequest) *ServiceRequest {

	serviceRequest.Uuid = m.CtripMethods.Uuid

	return serviceRequest
}

func (m *CtripClient) NewAuthRequest() *AuthRequest {

	authRequest := &AuthRequest{}
	authRequest.ServiceEndPoint = m.AuthEndPoint

	m.PopulateBaseRequest(nil, &authRequest.BaseRequest)

	return authRequest
}

func (m *CtripClient) GetPersistedSecurityToken() *repository.SecurityToken {

	securityTokenRepository := m.RepositoryFactory.CreateSecurityTokenRepository()

	securityToken := securityTokenRepository.GetByProviderId(CtripProviderId)

	if securityToken == nil {

		securityToken = &repository.SecurityToken{ProviderId: CtripProviderId, ExpiredAt: time.Date(1901, 1, 1, 0, 0, 0, 0, time.UTC)}
	}

	return securityToken
}

func (m *CtripClient) PersistSecurityToken(securityToken *repository.SecurityToken) *repository.SecurityToken {

	securityTokenRepository := m.RepositoryFactory.CreateSecurityTokenRepository()

	return securityTokenRepository.Save(securityToken)
}

func (m *CtripClient) GetNewSecurityToken() *repository.SecurityToken {

	authRequest := m.NewAuthRequest()

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(authRequest.GenerateRequestedUrl(), m.CreateHttpHeaders())

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "GET",
			UrlParameters:        "",
			RequestBodySpecified: false,
		})

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "Ctrip Auth - response data", fmt.Sprintf("%s", authRequest.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeInfo3, "Ctrip Auth - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	if httpResponse.Err != nil {

		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip Auth - request", fmt.Sprintf("%s", authRequest.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip Auth - request", httpResponse.Err.Error())
	}

	var authResponse AuthResponse

	errResponse := json.NewDecoder(bytes.NewBuffer(httpResponse.ResponseBody)).Decode(&authResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip Auth - deserialization", fmt.Sprintf("%s", authRequest.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip Auth - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip Auth - deserialization", fmt.Sprintf("%v", errResponse))

		return nil
	}

	var securityToken repository.SecurityToken

	mapping_authresponse_securitytoken(&authResponse, &securityToken)

	return &securityToken
}

func (m *CtripClient) GetSecurityToken() *repository.SecurityToken {

	securityToken := m.GetPersistedSecurityToken()

	now := time.Now().UTC()

	if now.After(securityToken.ExpiredAt) {

		securityToken = m.GetNewSecurityToken()

		securityToken = m.PersistSecurityToken(securityToken)
	}

	return securityToken
}

func (m *CtripClient) NewAvailabilityHotelRequest(securityToken *repository.SecurityToken, hotelSearchRequest *models.HotelSearchRequest) *AvailabilityHotelRequest {

	request := &AvailabilityHotelRequest{
		SearchCandidate: &SearchCandidate{DateRange: &DateRange{}, Occupancy: &Occupancy{}},
		Settings:        &Settings{DisplayCurrency: "CNY", IsShowNonBookable: "F", PrimaryLangID: "en"},
	}

	request.ServiceEndPoint = m.ServiceEndPoint
	request.ServiceCode = m.CtripMethods.AvailabilityHotelSearch

	m.PopulateBaseRequest(securityToken, &request.BaseRequest)
	m.PopulateBaseServiceRequest(&request.ServiceRequest)

	return request
}

func (m *CtripClient) NewPreReservationCheckRequest(securityToken *repository.SecurityToken, bookingRequest *models.BookingRequest) *PreReservationCheckRequest {

	request := &PreReservationCheckRequest{}

	request.ServiceEndPoint = m.ServiceEndPoint
	request.ServiceCode = m.CtripMethods.PreReservationCheck

	request.AvailRequestSegments = &AvailRequestSegments{AvailRequestSegment: &AvailRequestSegment{}}

	request.AvailRequestSegments.PrimaryLangId = "en"
	request.AvailRequestSegments.TimeStamp = bookingRequest.CheckIn
	request.AvailRequestSegments.TransactionIdentifier = "7422CF9F311E48388D9ABA2AC7B54052"
	request.AvailRequestSegments.Version = 1.0

	m.PopulateBaseRequest(securityToken, &request.BaseRequest)
	m.PopulateBaseServiceRequest(&request.ServiceRequest)

	return request
}

func (m *CtripClient) NewReservationSaveRequest(securityToken *repository.SecurityToken, bookingRequest *models.BookingRequest) *ReservationSaveRequest {

	request := &ReservationSaveRequest{}

	request.ServiceEndPoint = m.ServiceEndPoint
	request.ServiceCode = m.CtripMethods.ReservationSave

	request.PrimaryLangId = "en"
	request.TimeStamp = bookingRequest.CheckIn
	request.Version = 1.0

	m.PopulateBaseRequest(securityToken, &request.BaseRequest)
	m.PopulateBaseServiceRequest(&request.ServiceRequest)

	return request
}

func (m *CtripClient) NewReservationSubmitRequest(securityToken *repository.SecurityToken, bookingRequest *models.BookingRequest) *ReservationSubmitRequest {

	request := &ReservationSubmitRequest{}

	request.ServiceEndPoint = m.ServiceEndPoint
	request.ServiceCode = m.CtripMethods.ReservationSubmit

	request.PrimaryLangId = "en"
	request.TimeStamp = bookingRequest.CheckIn
	request.Version = 1.0

	m.PopulateBaseRequest(securityToken, &request.BaseRequest)
	m.PopulateBaseServiceRequest(&request.ServiceRequest)

	return request
}

func (m *CtripClient) NewCancelRequest(securityToken *repository.SecurityToken, bookingCancelRequest *models.BookingCancelRequest) *CancellationRequest {

	request := &CancellationRequest{}

	request.ServiceEndPoint = m.ServiceEndPoint
	request.ServiceCode = m.CtripMethods.Cancellation

	request.PrimaryLangId = "en"
	request.TimeStamp = time.Now().UTC().String()
	request.Version = 1.0

	request.UniqueId = []*UniqueId{
		&UniqueId{Type: "1", Id: m.CtripMethods.Uuid},
		&UniqueId{Type: "28", Id: m.AllianceId},
		&UniqueId{Type: "503", Id: m.SiteId},
		&UniqueId{Type: "501", Id: bookingCancelRequest.Ref},
	}

	m.PopulateBaseRequest(securityToken, &request.BaseRequest)
	m.PopulateBaseServiceRequest(&request.ServiceRequest)

	return request
}

func (m *CtripClient) NewAvailabilityCityRequest(securityToken *repository.SecurityToken, hotelSearchRequest *models.HotelSearchRequest) *AvalabilityCityRequest {

	request := &AvalabilityCityRequest{
		SearchTypeEntity: &SearchTypeEntity{HotelCount: m.HotelsPerBatch},
		PublicSearchParameter: &PublicSearchParameter{
			OnlyPPPrice:        true,
			OnlyFGPrice:        false,
			FilterRoomByPerson: fmt.Sprintf("%d,999", hotelSearchRequest.RequestedRooms[0].Adults+hotelSearchRequest.RequestedRooms[0].Children),
			HotelList:          "",
		},
		Settings:       &Settings{DisplayCurrency: "CNY", IsShowNonBookable: "F", PrimaryLangID: "en"},
		FacilityEntity: &FacilityEntity{IsJustifyConfirm: "T"},
	}

	request.ServiceEndPoint = m.ServiceEndPoint
	request.ServiceCode = m.CtripMethods.AvailabilityCitySearch

	m.PopulateBaseRequest(securityToken, &request.BaseRequest)
	m.PopulateBaseServiceRequest(&request.ServiceRequest)

	return request
}

func (m *CtripClient) SplitSearchRequestsByCity(combinedSearchRequest *AvalabilityCityRequest) []*AvalabilityCityRequest {

	searchRequests := []*AvalabilityCityRequest{}

	cityHotels := map[int]*AvalabilityCityRequest{}

	for _, supplierHotelId := range combinedSearchRequest.SupplierHotelIds {

		_, cityCode, international := ExtractCtripHotelId(supplierHotelId)

		cityCodeInt, _ := strconv.Atoi(cityCode)

		if _, ok := cityHotels[cityCodeInt]; !ok {
			cityHotels[cityCodeInt] = combinedSearchRequest.Clone()
			cityHotels[cityCodeInt].SupplierHotelIds = []string{}
			cityHotels[cityCodeInt].PublicSearchParameter.CityCode = cityCodeInt
			cityHotels[cityCodeInt].International = international
			cityHotels[cityCodeInt].SearchTypeEntity.SearchType = func() string {

				if international {
					return "OnlineIntlGTASearch"
				} else {
					return "WirelessSearch"
				}
			}()

		}

		cityHotels[cityCodeInt].SupplierHotelIds = append(cityHotels[cityCodeInt].SupplierHotelIds, supplierHotelId)
	}

	From(cityHotels).Select(func(item interface{}) interface{} {
		return item.(KeyValue).Value.(*AvalabilityCityRequest)
	}).ToSlice(&searchRequests)

	return searchRequests
}

/*
func (m *CtripClient) GeneratePaginatedSearchRequests(singleCitySearchRequest *AvalabilityCityRequest) []*AvalabilityCityRequest {

	searchRequests := []*AvalabilityCityRequest{}

	pagesPerCity := 5

	for i := 0; i < pagesPerCity; i ++ {

		searchRequest := singleCitySearchRequest.Clone()
		searchRequest.SearchTypeEntity.PageIndex = i

		searchRequests = append(searchRequests, searchRequest)
	}

	return searchRequests
}
*/

func (m *CtripClient) GenerateBatchSearchRequests(singleCitySearchRequest *AvalabilityCityRequest) []*AvalabilityCityRequest {

	searchRequests := []*AvalabilityCityRequest{}

	searchRequest := singleCitySearchRequest.Clone()
	searchRequest.SupplierHotelIds = []string{}

	for _, supplierHotelId := range singleCitySearchRequest.SupplierHotelIds {

		if len(searchRequest.SupplierHotelIds) == m.HotelsPerBatch {

			searchRequest.PopulateHotelList()
			searchRequests = append(searchRequests, searchRequest)

			searchRequest := singleCitySearchRequest.Clone()
			searchRequest.SupplierHotelIds = []string{}
		}

		searchRequest.SupplierHotelIds = append(searchRequest.SupplierHotelIds, supplierHotelId)
	}

	searchRequest.PopulateHotelList()
	searchRequests = append(searchRequests, searchRequest)

	return searchRequests
}

func (m *CtripClient) SplitSearchRequests(combinedSearchRequest *AvalabilityCityRequest) []*AvalabilityCityRequest {

	searchRequests := []*AvalabilityCityRequest{}

	citySearchRequests := m.SplitSearchRequestsByCity(combinedSearchRequest)

	for _, citySearchRequest := range citySearchRequests {

		batchSearchRequests := m.GenerateBatchSearchRequests(citySearchRequest)

		searchRequests = append(searchRequests, batchSearchRequests...)
	}

	return searchRequests
}

func GenerateRoomInfoKey(roomTypeId int64, roomId int64) string {
	return fmt.Sprintf("%d-%d", roomTypeId, roomId)
}

func IndexRoomInfo(response *HotelRoomInfoResponse) map[string]*RoomStaticInfo {

	roomInfoMap := map[string]*RoomStaticInfo{}

	for _, hotelRoomInfo := range response.HotelRoomStaticInfos {

		for _, roomInfo := range hotelRoomInfo.RoomStaticInfo {

			key := GenerateRoomInfoKey(hotelRoomInfo.RoomTypeStaticInfo.RoomTypeId, roomInfo.RoomId)
			roomInfoMap[key] = roomInfo
		}
	}

	return roomInfoMap
}

func IsApplicable(applicability, roomApplicability string) bool {

	for i := 0; i < len(applicability); i++ {

		sBit := applicability[i : i+1]

		if sBit == "1" {

			if i >= len(roomApplicability) {

				return false
			}

			if sBit != roomApplicability[i:i+1] {

				return false
			}
		}
	}

	return true
}

func FilterByApplicability(availabilityResponse *AvailabilityHotelResponse, roomInfosMap map[string]*RoomStaticInfo, applicability string) {

	roomPriceItems := []*RoomPriceItem{}

	for _, roomPriceItem := range availabilityResponse.RoomPriceItems {

		roomPriceInfos := []*RoomPriceInfo{}

		for _, roomPriceInfo := range roomPriceItem.RoomPriceInfos {

			if roomInfo, ok := roomInfosMap[GenerateRoomInfoKey(roomPriceItem.RoomTypeId, roomPriceInfo.RoomId)]; ok {

				if roomInfo.ApplicabilityInfo != nil && IsApplicable(applicability, roomInfo.ApplicabilityInfo.Applicability) {

					roomPriceInfos = append(roomPriceInfos, roomPriceInfo)
				}
			}
		}

		if len(roomPriceInfos) > 0 {

			roomPriceItem.RoomPriceInfos = roomPriceInfos
			roomPriceItems = append(roomPriceItems, roomPriceItem)
		}
	}

	availabilityResponse.RoomPriceItems = roomPriceItems
}

func (m *CtripClient) SearchRequest(hotelSearchRequest *models.HotelSearchRequest) *models.HotelSearchResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	hotelSearchResponse := &models.HotelSearchResponse{}

	if len(hotelSearchRequest.RequestedRooms) > 1 {
		return hotelSearchResponse
	}

	securityToken := m.GetSecurityToken()

	if len(hotelSearchRequest.HotelIds) == 1 && (len(hotelSearchRequest.SpecificRoomRefs) > 0 || hotelSearchRequest.Details) {

		availabilityHotelRequest := m.NewAvailabilityHotelRequest(securityToken, hotelSearchRequest)

		mapping_hbe_hotelavailabilityrequest(hotelSearchRequest, availabilityHotelRequest)

		// send room static info request
		//SendHotelRoomInfoRequest

		var roomInfosMap map[string]*RoomStaticInfo
		var wg sync.WaitGroup
		wg.Add(1)

		go func() {

			defer wg.Done()

			responseChannel := make(chan *HotelRoomInfoResponse)

			hotelRoomInfoRequest := m.NewHotelRoomInfoRequest(securityToken)
			hotelRoomInfoRequest.Settings.ExtendedNodes = []string{"RoomInfo.ApplicabilityInfo"}

			fullHotelId := hotelSearchRequest.HotelIds[0]
			hotelIdText, _, _ := ExtractCtripHotelId(fullHotelId)
			hotelId, _ := strconv.ParseInt(hotelIdText, 10, 64)

			hotelRoomInfoRequest.SearchCandidate = &HotelInfoRequestSearchCandidate{HotelId: hotelId}

			go m.SendHotelRoomInfoRequestChannel(responseChannel, hotelRoomInfoRequest)

			response := <-responseChannel

			if response != nil {

				roomInfosMap = IndexRoomInfo(response)
			}
		}()

		response := m.SendHotelAvailabilityRequest(availabilityHotelRequest)

		wg.Wait()

		if roomInfosMap != nil {
			FilterByApplicability(response, roomInfosMap, "10000000")
		}

		mapping_hotelavailabilityresponse_to_hbe(m.CommissionProvider, response, hotelSearchRequest, hotelSearchResponse, logScope)

	} else {

		availabilityCityRequest := m.NewAvailabilityCityRequest(securityToken, hotelSearchRequest)

		mapping_hbe_cityavailabilityrequest(hotelSearchRequest, availabilityCityRequest)

		availabilityCityRequests := m.SplitSearchRequests(availabilityCityRequest)

		response := m.SendSearchRequests(availabilityCityRequests)

		mapping_searchresponse_to_hbe(response, hotelSearchRequest, hotelSearchResponse, logScope)
	}

	return hotelSearchResponse
}

func (m *CtripClient) SendHotelRoomInfoRequestChannel(responseChannel chan *HotelRoomInfoResponse, hotelRoomInfoRequest *HotelRoomInfoRequest) {

	defer func() {
		if err := recover(); err != nil {

			m.Log.LogEvent(roomresutils.EventTypeError,
				"Ctrip HotelRoomInfoRequestChannel ",
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			responseChannel <- nil
		}
	}()

	hotelRoomInfoResponse := m.SendHotelRoomInfoRequest(hotelRoomInfoRequest)

	responseChannel <- hotelRoomInfoResponse
}

func (m *CtripClient) SendSearchRequests(searchRequests []*AvalabilityCityRequest) *AvailabilityCityResponse {

	closableChannel := roomresutils.NewClosableChannel()

	var responses []*AvailabilityCityResponse

	var i int = 0
	var maxBatches int = m.NumberOfThreads

	if len(searchRequests) < maxBatches {
		maxBatches = len(searchRequests)
	}

	for i < maxBatches {
		go m.SendSearchRequestChannel(closableChannel, searchRequests[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = m.SmartTimeout

	/*
		if len(searchRequests) > 0 && searchRequests[0].Details {
			smartTimeout = 30
		}
	*/

	for len(responses) < len(searchRequests) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			responses = append(responses, response.(*AvailabilityCityResponse))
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

	if len(responses) < len(searchRequests) {
		m.Log.LogEvent(roomresutils.EventTypeInfo2,
			"Ctrip SendSearchRequest ",
			fmt.Sprintf("%d - %d", len(searchRequests), len(responses)),
		)
	}

	combinedSearchResponse := &AvailabilityCityResponse{Items: []*HotelSearchItem{}}

	for _, response := range responses {

		if response != nil && response.Items != nil {
			combinedSearchResponse.Items =
				append(
					combinedSearchResponse.Items,
					response.Items...,
				)
		}
	}

	return combinedSearchResponse
}

func (m *CtripClient) SendSearchRequestChannel(closableChannel *roomresutils.ClosableChannel, searchRequest *AvalabilityCityRequest) {

	defer func() {
		if err := recover(); err != nil {

			m.Log.LogEvent(roomresutils.EventTypeError,
				"Ctrip SendSearchRequest ",
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	searchResponse := m.SendSearchRequestAndPrepareResult(searchRequest)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- searchResponse
	})
}

func (m *CtripClient) SendSearchRequestAndPrepareResult(searchRequest *AvalabilityCityRequest) *AvailabilityCityResponse {
	return m.PrepareSearchResult(searchRequest, m.SendSearchRequest(searchRequest))
}

func (m *CtripClient) PrepareSearchResult(searchRequest *AvalabilityCityRequest, searchResponse *AvailabilityCityResponse) *AvailabilityCityResponse {

	indexedSupplierIds := map[string]byte{}
	for _, supplierId := range searchRequest.SupplierHotelIds {
		indexedSupplierIds[supplierId] = 0
	}

	foundHotelItems := []*HotelSearchItem{}

	for _, hotelItem := range searchResponse.Items {

		if hotelItem.Details == nil {
			continue
		}

		supplierId := GenerateCtripHotelId(fmt.Sprintf("%d", hotelItem.Details.HotelId), fmt.Sprintf("%d", searchRequest.PublicSearchParameter.CityCode), searchRequest.International)

		if _, ok := indexedSupplierIds[supplierId]; ok {

			hotelItem.Details.SupplierHotelId = supplierId

			foundHotelItems = append(foundHotelItems, hotelItem)
		}
	}

	searchResponse.Items = foundHotelItems

	return searchResponse
}

func (m *CtripClient) SendSearchRequest(searchRequest *AvalabilityCityRequest) *AvailabilityCityResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(searchRequest.GenerateRequestedUrl(), m.CreateHttpHeaders())

	requestBody, err := json.Marshal(searchRequest)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip AvalabilityCityRequest - serialization", fmt.Sprintf("%s", searchRequest.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip AvalabilityCityRequest - serialization", fmt.Sprintf("%v", searchRequest))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          requestBody,
		})

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "Ctrip AvalabilityCityRequest - response data", fmt.Sprintf("%s", searchRequest.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeInfo3, "Ctrip AvalabilityCityRequest - response data", fmt.Sprintf("%s", string(requestBody)))
		logScope.LogEvent(roomresutils.EventTypeInfo3, "Ctrip AvalabilityCityRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	if httpResponse.Err != nil {

		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip AvalabilityCityRequest - request", fmt.Sprintf("%s", searchRequest.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip AvalabilityCityRequest - response error", httpResponse.Err.Error())
	}

	var availabilityCityResponse AvailabilityCityResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &availabilityCityResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip AvalabilityCityRequest - deserialization", fmt.Sprintf("%s", searchRequest.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip AvalabilityCityRequest - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip AvalabilityCityRequest - deserialization", fmt.Sprintf("%v", errResponse))

		return nil
	}

	return &availabilityCityResponse
}

func (m *CtripClient) SendHotelAvailabilityRequest(request *AvailabilityHotelRequest) *AvailabilityHotelResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(request.GenerateRequestedUrl(), m.CreateHttpHeaders())

	requestBody, err := json.Marshal(request)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip AvailabilityHotelRequest - serialization", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip AvailabilityHotelRequest - serialization", fmt.Sprintf("%v", request))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          requestBody,
		})

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "Ctrip AvailabilityHotelRequest - response data", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeInfo3, "Ctrip AvailabilityHotelRequest - response data", fmt.Sprintf("%s", string(requestBody)))
		logScope.LogEvent(roomresutils.EventTypeInfo3, "Ctrip AvailabilityHotelRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	if httpResponse.Err != nil {

		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip AvailabilityHotelRequest - request", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip AvailabilityHotelRequest - request", httpResponse.Err.Error())
	}

	var availabilityHotelResponse AvailabilityHotelResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &availabilityHotelResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip AvailabilityHotelRequest - deserialization", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip AvailabilityHotelRequest - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip AvailabilityHotelRequest - deserialization", fmt.Sprintf("%v", errResponse))

		return nil
	}

	return &availabilityHotelResponse
}

func (m *CtripClient) SendPreReservationCheckRequest(request *PreReservationCheckRequest) *PreReservationCheckResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(request.GenerateRequestedUrl(), m.CreateHttpHeaders())

	requestBody, err := json.Marshal(request)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip PreReservationCheckRequest - serialization", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip PreReservationCheckRequest - serialization", fmt.Sprintf("%v", request))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          requestBody,
		})

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "Ctrip PreReservationCheckRequest - response data", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeInfo1, "Ctrip PreReservationCheckRequest - response data", fmt.Sprintf("%s", string(requestBody)))
		logScope.LogEvent(roomresutils.EventTypeInfo1, "Ctrip PreReservationCheckRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	if httpResponse.Err != nil {

		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip PreReservationCheckRequest - request", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip PreReservationCheckRequest - request", httpResponse.Err.Error())
	}

	var preReservationCheckResponse PreReservationCheckResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &preReservationCheckResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip PreReservationCheckRequest - deserialization", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip PreReservationCheckRequest - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip PreReservationCheckRequest - deserialization", fmt.Sprintf("%v", errResponse))

		return nil
	}

	return &preReservationCheckResponse
}

func (m *CtripClient) SendReservationSaveRequest(request *ReservationSaveRequest) *ReservationSaveResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(request.GenerateRequestedUrl(), m.CreateHttpHeaders())

	requestBody, err := json.Marshal(request)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip ReservationSaveRequest - serialization", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip ReservationSaveRequest - serialization", fmt.Sprintf("%v", request))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          requestBody,
		})

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "Ctrip ReservationSaveRequest - response data", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeInfo1, "Ctrip ReservationSaveRequest - response data", fmt.Sprintf("%s", string(requestBody)))
		logScope.LogEvent(roomresutils.EventTypeInfo1, "Ctrip ReservationSaveRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	if httpResponse.Err != nil {

		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip ReservationSaveRequest - request", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip ReservationSaveRequest - request", httpResponse.Err.Error())
	}

	var reservationSaveResponse ReservationSaveResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &reservationSaveResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip ReservationSaveRequest - deserialization", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip ReservationSaveRequest - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip ReservationSaveRequest - deserialization", fmt.Sprintf("%v", errResponse))

		return nil
	}

	return &reservationSaveResponse
}

func (m *CtripClient) SendReservationSubmitRequest(request *ReservationSubmitRequest) *ReservationSubmitResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(request.GenerateRequestedUrl(), m.CreateHttpHeaders())

	requestBody, err := json.Marshal(request)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip ReservationSubmitRequest - serialization", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip ReservationSubmitRequest - serialization", fmt.Sprintf("%v", request))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          requestBody,
		})

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "Ctrip ReservationSubmitRequest - response data", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeInfo1, "Ctrip ReservationSubmitRequest - response data", fmt.Sprintf("%s", string(requestBody)))
		logScope.LogEvent(roomresutils.EventTypeInfo1, "Ctrip ReservationSubmitRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	if httpResponse.Err != nil {

		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip ReservationSubmitRequest - request", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip ReservationSubmitRequest - request", httpResponse.Err.Error())
	}

	var reservationSubmitResponse ReservationSubmitResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &reservationSubmitResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip ReservationSaveRequest - deserialization", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip ReservationSaveRequest - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip ReservationSaveRequest - deserialization", fmt.Sprintf("%v", errResponse))

		return nil
	}

	return &reservationSubmitResponse
}

func (m *CtripClient) MakeBooking(hbeBookingRequest *models.BookingRequest) *models.BookingResponse {

	securityToken := m.GetSecurityToken()

	preReservationCheckRequest := m.NewPreReservationCheckRequest(securityToken, hbeBookingRequest)

	mapping_hbe_prereservationcheckrequest(hbeBookingRequest, preReservationCheckRequest)

	preReservationCheckResponse := m.SendPreReservationCheckRequest(preReservationCheckRequest)

	if !preReservationCheckResponse.IsSuccess() {

		bookingResponse := &models.BookingResponse{}

		bookingResponse.BookingStatus = models.BookingStatusFailedRestartEnum
		bookingResponse.ErrorMessages = []*models.ErrorMessage{
			&models.ErrorMessage{Message: "The selected room is no longer available , please select another room and re-submit the booking."}}

		return bookingResponse
	}

	if (preReservationCheckResponse.RoomStays.RoomStay.RoomStayTotal.InclusiveAmount-hbeBookingRequest.Total)/hbeBookingRequest.Total > 0.05 {

		bookingResponse := &models.BookingResponse{}

		bookingResponse.BookingStatus = models.BookingStatusFailedRestartEnum
		bookingResponse.ErrorMessages = []*models.ErrorMessage{
			&models.ErrorMessage{Message: "The hotel room rate has changed since your selection. Please confirm that you are willing to accept the new rate and re-submit the booking."}}

		return bookingResponse
	}

	reservationSaveRequest := m.NewReservationSaveRequest(securityToken, hbeBookingRequest)

	mapping_hbe_reservationsaverequest(m.CtripMethods, hbeBookingRequest, reservationSaveRequest)

	reservationSaveResponse := m.SendReservationSaveRequest(reservationSaveRequest)

	if !reservationSaveResponse.IsSuccess() {

		bookingResponse := &models.BookingResponse{}

		bookingResponse.BookingStatus = models.BookingStatusFailedRestartEnum
		bookingResponse.ErrorMessages = []*models.ErrorMessage{
			&models.ErrorMessage{Message: "The hotel room rate has changed since your selection. Please confirm that you are willing to accept the new rate and re-submit the booking."}}

		return bookingResponse
	}

	if (reservationSaveResponse.HotelReservations.HotelReservation.ResGlobalInfo.Total.InclusiveAmount-hbeBookingRequest.Total)/hbeBookingRequest.Total > 0.05 {

		bookingResponse := &models.BookingResponse{}

		bookingResponse.BookingStatus = models.BookingStatusFailedRestartEnum
		bookingResponse.ErrorMessages = []*models.ErrorMessage{
			&models.ErrorMessage{Message: "The hotel room rate has changed since your selection. Please confirm that you are willing to accept the new rate and re-submit the booking."}}

		return bookingResponse
	}

	reservationSubmitRequest := m.NewReservationSubmitRequest(securityToken, hbeBookingRequest)

	mapping_reservationsave_reservationsubmit(reservationSaveResponse, reservationSubmitRequest)

	reservationSubmitResponse := m.SendReservationSubmitRequest(reservationSubmitRequest)

	if !reservationSubmitResponse.IsSuccess() {

		bookingResponse := &models.BookingResponse{}

		bookingResponse.BookingStatus = models.BookingStatusFailedEnum
		bookingResponse.ErrorMessages = []*models.ErrorMessage{
			&models.ErrorMessage{Message: "Booking will be confirmed soon."}}

		return bookingResponse

	} else {

		bookingResponse := &models.BookingResponse{}

		bookingResponse.BookingStatus = models.BookingStatusConfirmedEnum

		bookingResponse.Booking = &models.Booking{
			Ref:               reservationSubmitResponse.ReservationPayment.ReservationId.Id,
			ItineraryId:       "",
			SupplierReference: "",
			SupplierName:      "",
			Total:             reservationSaveResponse.HotelReservations.HotelReservation.ResGlobalInfo.Total.InclusiveAmount,
		}

		return bookingResponse
	}
}

func (m *CtripClient) CancelBooking(bookingCancelRequest *models.BookingCancelRequest) *models.BookingCancelResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	securityToken := m.GetSecurityToken()

	request := m.NewCancelRequest(securityToken, bookingCancelRequest)

	httpClient := roomresutils.NewIntegrationHttp(request.GenerateRequestedUrl(), m.CreateHttpHeaders())

	requestBody, err := json.Marshal(request)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip CancelBooking - serialization", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip CancelBooking - serialization", fmt.Sprintf("%v", request))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          requestBody,
		})

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "Ctrip CancelBooking - response data", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeInfo1, "Ctrip CancelBooking - response data", fmt.Sprintf("%s", string(requestBody)))
		logScope.LogEvent(roomresutils.EventTypeInfo1, "Ctrip CancelBooking - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	if httpResponse.Err != nil {

		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip CancelBooking - request", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip CancelBooking - request", httpResponse.Err.Error())
	}

	var cancellationResponse CancellationResponse
	var bookingCancelResponse models.BookingCancelResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &cancellationResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip CancelBooking - deserialization", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip CancelBooking - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip CancelBooking - deserialization", fmt.Sprintf("%v", errResponse))

		bookingCancelResponse.Status = "Failed"

		return &bookingCancelResponse
	}

	if cancellationResponse.IsSuccess() {

		bookingCancelResponse.Status = "200"

		bookingCancelResponse.Ref = bookingCancelRequest.Ref
		bookingCancelResponse.InternalRef = bookingCancelRequest.InternalRef
	} else {

		bookingCancelResponse.Status = "Failed"
	}

	return &bookingCancelResponse
}

func (m *CtripClient) CancelBookingConfirm(bookingCancelConfirmationRequest *models.BookingCancelConfirmationRequest) *models.BookingCancelConfirmationResponse {
	return nil
}

func (m *CtripClient) SendSpecialRequest(bookingSpecialRequestRequest *models.BookingSpecialRequestRequest) *models.BookingSpecialRequestResponse {
	return nil
}

func (m *CtripClient) GetRoomCxl(roomCxlRequest *models.RoomCxlRequest) *models.RoomCxlResponse {
	return nil
}

func (m *CtripClient) GetBookingInfo(request *models.BookingInfoRequest) *models.BookingInfoResponse {
	return &models.BookingInfoResponse{HotelPhoneNumber: ""}
}

func (m *CtripClient) NewHotelRoomInfoRequest(securityToken *repository.SecurityToken) *HotelRoomInfoRequest {

	request := &HotelRoomInfoRequest{
		SearchCandidate: &HotelInfoRequestSearchCandidate{},
		Settings:        &HotelInfoRequestSettings{PrimaryLangId: "en"},
	}

	request.ServiceEndPoint = m.ServiceEndPoint
	request.ServiceCode = m.CtripMethods.RoomDescriptiveInfo

	m.PopulateBaseRequest(securityToken, &request.BaseRequest)
	m.PopulateBaseServiceRequest(&request.ServiceRequest)

	return request
}

func (m *CtripClient) NewHotelInfoRequest(securityToken *repository.SecurityToken) *HotelInfoRequest {

	request := &HotelInfoRequest{
		SearchCandidate: &HotelInfoRequestSearchCandidate{},
		Settings:        &HotelInfoRequestSettings{PrimaryLangId: "en"},
	}

	request.ServiceEndPoint = m.ServiceEndPoint
	request.ServiceCode = m.CtripMethods.HotelDescriptiveInfo

	m.PopulateBaseRequest(securityToken, &request.BaseRequest)
	m.PopulateBaseServiceRequest(&request.ServiceRequest)

	return request
}

func (m *CtripClient) GetHotelInfoByHotelId(hotelId int64, extendedNodes []string) *HotelInfoResponse {

	securityToken := m.GetSecurityToken()
	request := m.NewHotelInfoRequest(securityToken)

	request.SearchCandidate.HotelId = hotelId
	request.Settings.ExtendedNodes = extendedNodes

	return m.SendHotelInfoRequest(request)
}

func (m *CtripClient) SendHotelInfoRequest(request *HotelInfoRequest) *HotelInfoResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(request.GenerateRequestedUrl(), m.CreateHttpHeaders())

	requestBody, err := json.Marshal(request)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip HotelInfo - serialization", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip HotelInfo - serialization", fmt.Sprintf("%v", request))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          requestBody,
		})

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "Ctrip HotelInfo - response data", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeInfo3, "Ctrip HotelInfo - response data", fmt.Sprintf("%s", string(requestBody)))
		logScope.LogEvent(roomresutils.EventTypeInfo3, "Ctrip HotelInfo - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	if httpResponse.Err != nil {

		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip HotelInfo - request", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip HotelInfo - request", httpResponse.Err.Error())
	}

	var hotelInfoResponse HotelInfoResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &hotelInfoResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip HotelInfo - deserialization", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip HotelInfo - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip HotelInfo - deserialization", fmt.Sprintf("%v", errResponse))

		hotelInfoResponse.ResponseStatus.Status = "failed"

		return &hotelInfoResponse
	}

	return &hotelInfoResponse
}

func (m *CtripClient) SendHotelRoomInfoRequest(request *HotelRoomInfoRequest) *HotelRoomInfoResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(request.GenerateRequestedUrl(), m.CreateHttpHeaders())

	requestBody, err := json.Marshal(request)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip RoomInfo - serialization", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip RoomInfo - serialization", fmt.Sprintf("%v", request))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          requestBody,
		})

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "Ctrip RoomInfo - response data", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeInfo3, "Ctrip RoomInfo - response data", fmt.Sprintf("%s", string(requestBody)))
		logScope.LogEvent(roomresutils.EventTypeInfo3, "Ctrip RoomInfo - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	if httpResponse.Err != nil {

		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip RoomInfo - request", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip RoomInfo - request", httpResponse.Err.Error())
	}

	var hotelRoomInfoResponse HotelRoomInfoResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &hotelRoomInfoResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip RoomInfo - deserialization", fmt.Sprintf("%s", request.GenerateRequestedUrl()))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip RoomInfo - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, "Ctrip RoomInfo - deserialization", fmt.Sprintf("%v", errResponse))

		hotelRoomInfoResponse.ResponseStatus.Status = "failed"

		return &hotelRoomInfoResponse
	}

	return &hotelRoomInfoResponse
}

func (m *CtripClient) ListBookingReport(request *models.BookingReportRequest) *models.BookingReportResponse {
	return nil
}

func (m *CtripClient) FindBookingInfo(request *models.FindBookingInfoRequest) *models.BookingInfoResponse {
	return &models.BookingInfoResponse{HotelPhoneNumber: ""}
}

func (m *CtripClient) Init() {

}
