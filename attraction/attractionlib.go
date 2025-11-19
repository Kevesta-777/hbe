package attraction

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	model "roomres/model"
	"roomres/model/attraction"
	"roomres/repository"
	"strings"

	roomresutils "roomres/utils"
)

type AttractionClient struct {
	Settings              *AttractionSettings
	CommissionProvider    models.ICommissionProvider
	RepositoryFactory     *repository.RepositoryFactory
	ProviderLogRepository repository.IProviderlogRepository
	Log                   roomresutils.ILog
}

type AttractionSettings struct {
	ApiKey string `json:"ApiKey"`
	Secret string `json:"Secret"`

	NumberOfThreads int `json:"NumberOfThreads"`
	SmartTimeout    int `json:"SmartTimeout"`

	ContentApiEndPoint  string `json:"ContentEndPoint"`
	ActivityApiEndPoint string `json:"ActivityEndPoint"`

	CreditCardInfo *models.CreditCardInfo `json:"CreditCard"`
}

type AttractionSettingsData struct {
	Settings *AttractionSettings `json:"Settings"`
}

func NewAttractionBookingProvider(attractionProviderSettings *models.AttractionProviderSettings, log roomresutils.ILog) *AttractionClient {

	settings := &AttractionSettings{}

	err := json.Unmarshal([]byte(attractionProviderSettings.Metadata), &settings)
	if err != nil {
		fmt.Printf("Error : settings : %s", attractionProviderSettings.Metadata)
	}

	client := &AttractionClient{
		Settings:           settings,
		CommissionProvider: attractionProviderSettings.CommissionProvider,
		RepositoryFactory:  attractionProviderSettings.RepositoryFactory,

		Log: log,
	}

	return client
}

func NewAttractionBookingProviderByDbProfile(settingStr string, log roomresutils.ILog) *AttractionClient {

	settings := &AttractionSettingsData{}

	err := json.Unmarshal([]byte(settingStr), &settings)
	if err != nil {
		fmt.Printf("Error : settings : %s", settingStr)
	}

	client := &AttractionClient{
		Settings: settings.Settings,

		Log: log,
	}

	return client
}
func NewAttractionBookingProviderByDbProfileSecond(settingStr string, log roomresutils.ILog, repositoryFactory *repository.RepositoryFactory) *AttractionClient {

	settings := &AttractionSettingsData{}

	err := json.Unmarshal([]byte(settingStr), &settings)
	if err != nil {
		fmt.Printf("Error : settings : %s", settingStr)
	}

	client := &AttractionClient{
		Settings:              settings.Settings,
		RepositoryFactory:     repositoryFactory,
		ProviderLogRepository: repositoryFactory.CreateProviderlogRepository(),
		Log:                   log,
	}

	return client
}
func (m *AttractionClient) GetProviderName() string {
	return "Attraction"
}

func (m *AttractionClient) CreateHttpHeaders() map[string]string {
	signature := GenerateSignature(m.Settings.ApiKey, m.Settings.Secret)
	return map[string]string{
		"Content-Type": "application/json",
		"Accept":       "application/json",
		"Api-Key":      m.Settings.ApiKey,
		"X-Signature":  signature,
	}
}

func (m *AttractionClient) CreateHttpHeadersSearch() map[string]string {
	signature := GenerateSignature(m.Settings.ApiKey, m.Settings.Secret)
	fmt.Println("signature", signature)
	return map[string]string{
		"Content-Type":     "application/json",
		"Accept":           "application/json",
		"Content-Encoding": "gzip",
		"Api-Key":          m.Settings.ApiKey,
		"X-Signature":      signature,
	}
}

func (m *AttractionClient) GetDestinations() []*model.AttractionDestination {
	err, countryResponse := m.SendContentAPIForCountry()
	if err != nil {
		return nil
	}

	result := []*model.AttractionDestination{}

	for _, country := range countryResponse.Countries {
		err, destinationResponse := m.SendContentAPIForDestination(country.Code)
		fmt.Println("country", country.Name)
		if err == nil {
			dests := destinationResponse.Country
			if dests != nil {
				fmt.Println("destinations", len(dests.Destinations))
				for _, dest := range dests.Destinations {
					result = append(result, &model.AttractionDestination{
						Type:        "DESTINATION",
						Code:        dest.Code,
						Name:        dest.Name,
						CountryCode: country.Code,
						CountryName: country.Name,
					})
				}
			}
		}
	}

	return result
}

func (m *AttractionClient) GetSegments() []*model.SegmentationGroup {
	err, response := m.SendContentAPIForSegments()
	if err != nil {
		return nil
	}

	result := []*model.SegmentationGroup{}

	for _, segmentGroup := range response.SegmentationGroups {
		group := &model.SegmentationGroup{
			Code:     segmentGroup.Code,
			Name:     segmentGroup.Name,
			Segments: []*model.Segment{},
		}
		if segmentGroup.Segments != nil {
			for _, segment := range segmentGroup.Segments {
				group.Segments = append(group.Segments, &model.Segment{
					Code: segment.Code,
					Name: segment.Name,
				})
			}
		}

		result = append(result, group)
	}

	return result
}

func (m *AttractionClient) SearchRequest(attractionSearchRequest *model.AttractionSearchRequest) *model.AttractionSearchResponse {
	searchRequest := &attraction.SearchRequest{
		Filters:  []*attraction.SearchFilter{},
		From:     attractionSearchRequest.From,
		To:       attractionSearchRequest.To,
		Language: "en",
		Pagination: &attraction.Pagination{
			ItemsPerPage: attractionSearchRequest.PageSize,
			Page:         attractionSearchRequest.PageIndex,
		},
		Paxes: attractionSearchRequest.Paxes,
		Order: "DEFAULT",
	}

	//define filters
	searchFilterItems := []*attraction.SearchFilterItem{}
	if attractionSearchRequest.Destination != "" {
		searchFilterItems = append(searchFilterItems, &attraction.SearchFilterItem{
			Type:  "destination",
			Value: attractionSearchRequest.Destination,
		})
	}
	if attractionSearchRequest.ActivityCode != "" {
		searchFilterItems = append(searchFilterItems, &attraction.SearchFilterItem{
			Type:  "service",
			Value: attractionSearchRequest.ActivityCode,
		})
	}
	if attractionSearchRequest.HotelCode != "" {
		searchFilterItems = append(searchFilterItems, &attraction.SearchFilterItem{
			Type:  "hotel",
			Value: attractionSearchRequest.HotelCode,
		})
	}
	if attractionSearchRequest.MaxPrice > 0 {
		searchFilterItems = append(searchFilterItems, &attraction.SearchFilterItem{
			Type:  "priceTo",
			Value: roomresutils.ConvertFloat32ToString(attractionSearchRequest.MaxPrice),
		})
	}
	if attractionSearchRequest.MinPrice > 0 {
		searchFilterItems = append(searchFilterItems, &attraction.SearchFilterItem{
			Type:  "priceFrom",
			Value: roomresutils.ConvertFloat32ToString(attractionSearchRequest.MinPrice),
		})
	}
	if attractionSearchRequest.Latitude != 0 && attractionSearchRequest.Longitude != 0 {
		searchFilterItems = append(searchFilterItems, &attraction.SearchFilterItem{
			Type:      "gps",
			Latitude:  roomresutils.ConvertFloat32ToString(attractionSearchRequest.Latitude),
			Longitude: roomresutils.ConvertFloat32ToString(attractionSearchRequest.Longitude),
		})
	}

	if attractionSearchRequest.SegmentCodes != nil && len(attractionSearchRequest.SegmentCodes) > 0 {
		for _, segmentCode := range attractionSearchRequest.SegmentCodes {
			searchFilterItems = append(searchFilterItems, &attraction.SearchFilterItem{
				Type:  "segment",
				Value: roomresutils.ConvertIntToString(segmentCode),
			})
		}
	}

	if attractionSearchRequest.ActivityTypeCode > 0 {
		searchFilterItems = append(searchFilterItems, &attraction.SearchFilterItem{
			Type:  "segment",
			Value: roomresutils.ConvertIntToString(attractionSearchRequest.ActivityTypeCode),
		})
	}

	if attractionSearchRequest.DurationCode > 0 {
		searchFilterItems = append(searchFilterItems, &attraction.SearchFilterItem{
			Type:  "segment",
			Value: roomresutils.ConvertIntToString(attractionSearchRequest.DurationCode),
		})
	}

	if attractionSearchRequest.RecommendActivityCode > 0 {
		searchFilterItems = append(searchFilterItems, &attraction.SearchFilterItem{
			Type:  "segment",
			Value: roomresutils.ConvertIntToString(attractionSearchRequest.RecommendActivityCode),
		})
	}

	if attractionSearchRequest.ThemeCode > 0 {
		searchFilterItems = append(searchFilterItems, &attraction.SearchFilterItem{
			Type:  "segment",
			Value: roomresutils.ConvertIntToString(attractionSearchRequest.ThemeCode),
		})
	}

	if attractionSearchRequest.SpecialistTourTargetCode > 0 {
		searchFilterItems = append(searchFilterItems, &attraction.SearchFilterItem{
			Type:  "segment",
			Value: roomresutils.ConvertIntToString(attractionSearchRequest.SpecialistTourTargetCode),
		})
	}

	if attractionSearchRequest.SupplierCode > 0 {
		searchFilterItems = append(searchFilterItems, &attraction.SearchFilterItem{
			Type:  "segment",
			Value: roomresutils.ConvertIntToString(attractionSearchRequest.SupplierCode),
		})
	}

	searchRequest.Filters = append(searchRequest.Filters, &attraction.SearchFilter{
		SearchFilterItems: searchFilterItems,
	})

	err, response := m.SearchActivity(searchRequest)

	if err != nil {
		return &model.AttractionSearchResponse{
			Error: err,
		}
	}

	searchResult := &model.AttractionSearchResult{}
	m.MappingSearchResponse(response, searchResult)
	fmt.Println("after mapping", len(searchResult.Activities))
	return &model.AttractionSearchResponse{
		Result: searchResult,
	}
}

func (m *AttractionClient) GetDetailActivity(detailRequest *model.AttractionDetailRequest) *model.AttractionDetailResponse {
	paxes := []*attraction.Pax{}
	for _, pax := range detailRequest.Paxes {
		paxes = append(paxes, &attraction.Pax{
			Age: pax.Age,
		})
	}

	request := &attraction.DetailRequest{
		Code: detailRequest.ActivityCode,
		From: detailRequest.From,
		To:   detailRequest.To,
		// ModalityCode: detailRequest.ModalityCode,
		Language: "en",
		Paxes:    paxes,
	}

	err, response := m.GetActivityDetail(request)

	if err != nil {
		return &model.AttractionDetailResponse{
			Error: err,
		}
	}

	if response.Activity == nil {
		return &model.AttractionDetailResponse{
			Result: nil,
		}
	}

	modalityCodes := strings.Split(detailRequest.ModalityCode, "#")
	if len(modalityCodes) > 1 {
		//result := m.MappingDetailResponse(response, modalityCodes[1])
		result := m.MappingDetailResponse(response, modalityCodes[0])
		return &model.AttractionDetailResponse{
			Result: result,
		}
	} else {
		result := m.MappingDetailResponse(response, "")
		return &model.AttractionDetailResponse{
			Result: result,
		}
	}
}

func (m *AttractionClient) GetBooking(bookingReference string) *attraction.BookingDetailResponse {

	err, response := m.GetBookingDetail(bookingReference)

	if err != nil {
		return &attraction.BookingDetailResponse{
			// Errors: err,
		}
	}

	return &attraction.BookingDetailResponse{
		Booking: response.Booking,
		Errors:  response.Errors,
	}
}

func (m *AttractionClient) MakeBooking(clientReference string, bookingRequest *model.AttractionBookingRequest) (*attraction.ConfirmRequest, *attraction.BookingDetailResponse) {
	activities := []*attraction.ActivitySimple{}

	paxes := []*attraction.Pax{}
	for _, pax := range bookingRequest.Paxes {
		paxes = append(paxes, &attraction.Pax{
			Age:     pax.Age,
			Name:    pax.Firstname,
			Surname: pax.Lastname,
			Type:    pax.Type,
		})
	}

	activity := &attraction.ActivitySimple{
		RateKey: bookingRequest.RateKey,
		From:    bookingRequest.From,
		To:      bookingRequest.To,
	}

	activity.Paxes = paxes
	activity.PreferedLanguage = "en"
	activity.ServiceLanguage = "en"

	if len(bookingRequest.Answers) > 0 {

		for _, answer := range bookingRequest.Answers {

			activity.Answers = append(activity.Answers, &attraction.Answer{
				Question: &attraction.Question{
					Code:     answer.Question.Code,
					Required: true,
				},
				Answer: answer.Answer,
			})
		}
	}

	activities = append(activities, activity)

	request := &attraction.ConfirmRequest{
		Language:        "en",
		ClientReference: clientReference,
		Holder: &attraction.Holder{
			Surname:    paxes[0].Surname,
			Name:       paxes[0].Name,
			Email:      bookingRequest.Email,
			Telephones: []string{bookingRequest.Phone},
		},
		Activities: activities,
	}
	err, response := m.BookingConfirm(request)
	if err != nil {
		return request, &attraction.BookingDetailResponse{
			//Error: err,
		}
	}

	respStr, _ := json.Marshal(response)
	fmt.Println("Booking response", string(respStr))

	//result := m.MappingBookingResponse(response2)

	return request, &attraction.BookingDetailResponse{
		Booking: response.Booking,
		Errors:  response.Errors,
	}
}

//func (m *AttractionClient) MakeBooking_test(bookingRequest *model.AttractionBookingRequest) (
//	interface{}, interface{}, interface{},
//	*attraction.BookingDetailResponse) {
//
//	bookingDetailsResponse := &attraction.BookingDetailResponse{
//		OperationId: "",
//		Booking:     &attraction.Booking{
//
//			Reference:       "UHNUG6767G",
//			Status:          "CONFIRMED",
//			Currency:        "AUD",
//
//			//CreationDate:    time.Time{},
//			//CreationUser:    time.Time{},
//			PaymentData:     nil,
//			PendingAmount:   0,
//			ClientReference: "",
//			Holder:          nil,
//			Total:           55,
//			TotalNet:        55,
//			Activities:      nil,
//			Paxes:           nil,
//		},
//	}
//
//	return nil , nil, nil, bookingDetailsResponse
//}

func (m *AttractionClient) MakeBooking_live(bookingRequest *model.AttractionBookingRequest) *model.AttractionBookingResponse {
	activities := []*attraction.ActivitySimple{}
	paxes := []*attraction.Pax{}
	for _, pax := range bookingRequest.Paxes {
		paxes = append(paxes, &attraction.Pax{
			Age:     pax.Age,
			Name:    pax.Firstname,
			Surname: pax.Lastname,
			Type:    pax.Type,
		})
	}

	activities = append(activities, &attraction.ActivitySimple{
		RateKey: bookingRequest.RateKey,
		From:    bookingRequest.From,
		To:      bookingRequest.To,
	})

	request := &attraction.PreConfirmRequest{
		Language: "en",
		Holder: &attraction.Holder{
			Surname:    paxes[0].Surname,
			Name:       paxes[0].Name,
			Email:      bookingRequest.Email,
			Telephones: []string{bookingRequest.Phone},
		},
		Activities: activities,
	}

	err, response := m.PreBookingConfirm(request)

	if err != nil {
		return &model.AttractionBookingResponse{
			//Error: err,
		}
	}

	respStr, _ := json.Marshal(response)
	fmt.Println("Prebooking response", respStr)

	activities[0].Paxes = paxes
	activities[0].PreferedLanguage = "en"
	activities[0].ServiceLanguage = "en"

	request2 := &attraction.ConfirmRequest{
		Language: "en",
		Holder: &attraction.Holder{
			Surname:    paxes[0].Surname,
			Name:       paxes[0].Name,
			Email:      bookingRequest.Email,
			Telephones: []string{bookingRequest.Phone},
		},
		Activities: activities,
	}
	err, response2 := m.BookingConfirm(request2)
	if err != nil {
		return &model.AttractionBookingResponse{
			//Error: err,
		}
	}

	respStr, _ = json.Marshal(response)
	fmt.Println("Booking response", respStr)

	//result := m.MappingBookingResponse(response2)

	return &model.AttractionBookingResponse{
		Booking: response2.Booking,
		//Error: response2.Errors,
	}
}

//func (m *AttractionClient) CancelBooking(bookingReference string, attractionId string) (*model.AttractionBookingResponse, error) {
//	fmt.Printf("Called CancelBooking = %s/%s\n", bookingReference, attractionId)
//
//	url := fmt.Sprintf("%s/%s",
//		m.Settings.,
//		bookingReference,
//		// attractionId,
//	)
//
//	httpClient := roomresutils.NewIntegrationHttp(url, m.CreateHttpHeaders())
//
//	httpResponse := httpClient.SendRequest(
//		&roomresutils.IntegrationHttpRequest{
//			Method:        "DELETE",
//			UrlParameters: "cancellationFlag=CANCELLATION",
//		})
//
//	if httpResponse.Err != nil {
//		fmt.Printf("Error:%+v\n", httpResponse.Err)
//		return nil, httpResponse.Err
//	}
//
//	fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
//	searchResponse := &model.AttractionBookingResponse{}
//
//	errResponse := json.Unmarshal(httpResponse.ResponseBody, searchResponse)
//
//	if errResponse != nil {
//		fmt.Printf("error = %+v\n", errResponse)
//		return nil, errResponse
//	}
//
//	return searchResponse, nil
//}

// func (m *AttractionClient) MakeBooking(bookingRequest *model.AttractionBookingRequest) (*model.AttractionBookingResponse, error) {
// 	fmt.Printf("Called MakeBooking = %+v\n", bookingRequest)

// 	//trick for port to air
// 	attraction := bookingRequest.Request.Attractions[0]
// 	if attraction.FromDetails.CodeType == "PRT" && attraction.ToDetails.CodeType == "AIR" {
// 		attraction.ToDetails.CodeType = "GEO"
// 	}

// 	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

// 	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BookingEndPoint, m.CreateHttpHeaders())

// 	requestData, _ := json.Marshal(bookingRequest)
// 	fmt.Printf("requestData = %s\n", requestData)

// 	httpResponse := httpClient.SendRequest(
// 		&roomresutils.IntegrationHttpRequest{
// 			Method:               "POST",
// 			UrlParameters:        "",
// 			RequestBody:          requestData,
// 			RequestBodySpecified: true,
// 		})

// 	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

// 		logScope.LogEvent(roomresutils.EventTypeInfo3, "Attractionis BookingEvent - response data", fmt.Sprintf("%s", requestData))
// 		logScope.LogEvent(roomresutils.EventTypeInfo3, "Attractionis BookingEvent - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
// 	}

// 	if httpResponse.Err != nil {

// 		logScope.LogEvent(roomresutils.EventTypeError, "Attractionis BookingEvent - request", fmt.Sprintf("%s", requestData))
// 		logScope.LogEvent(roomresutils.EventTypeError, "Attractionis BookingEvent - request", httpResponse.Err.Error())
// 	}

// 	bookingResponse := &model.AttractionBookingResponse{}

// 	errResponse := json.Unmarshal(httpResponse.ResponseBody, bookingResponse)

// 	if errResponse != nil {
// 		logScope.LogEvent(roomresutils.EventTypeError, "Attractionis BookingEvent - deserialization", fmt.Sprintf("%s", requestData))
// 		logScope.LogEvent(roomresutils.EventTypeError, "Attractionis BookingEvent - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
// 		logScope.LogEvent(roomresutils.EventTypeError, "Attractionis BookingEvent - deserialization", fmt.Sprintf("%v", errResponse))
// 		return nil, errResponse
// 	}

// 	return bookingResponse, nil
// }

// func (m *AttractionClient) CancelBooking(bookingReference string, attractionId string) (*model.AttractionBookingResponse, error) {
// 	fmt.Printf("Called CancelBooking = %s/%s\n", bookingReference, attractionId)

// 	url := fmt.Sprintf("%s/%s",
// 		m.Settings.BookingCancelEndPoint,
// 		bookingReference,
// 		// attractionId,
// 	)

// 	httpClient := roomresutils.NewIntegrationHttp(url, m.CreateHttpHeaders())

// 	httpResponse := httpClient.SendRequest(
// 		&roomresutils.IntegrationHttpRequest{
// 			Method:        "DELETE",
// 			UrlParameters: "",
// 		})

// 	if httpResponse.Err != nil {
// 		fmt.Printf("Error:%+v\n", httpResponse.Err)
// 		return nil, httpResponse.Err
// 	}

// 	fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
// 	searchResponse := &model.AttractionBookingResponse{}

// 	errResponse := json.Unmarshal(httpResponse.ResponseBody, searchResponse)

// 	if errResponse != nil {
// 		fmt.Printf("error = %+v\n", errResponse)
// 		return nil, errResponse
// 	}

// 	return searchResponse, nil
// }

// func (m *AttractionClient) UpdateBooking(bookingRequest *model.AttractionBookingUpdateRequest) (*model.AttractionBookingResponse, error) {
// 	fmt.Printf("Called UpdateBooking = %+v\n", bookingRequest)

// 	httpClient := roomresutils.NewIntegrationHttp(m.Settings.BookingUpdateEndPoint, m.CreateHttpHeaders())

// 	requestData, _ := json.Marshal(bookingRequest)
// 	fmt.Printf("requestData = %s\n", requestData)

// 	httpResponse := httpClient.SendRequest(
// 		&roomresutils.IntegrationHttpRequest{
// 			Method:               "POST",
// 			UrlParameters:        "",
// 			RequestBody:          requestData,
// 			RequestBodySpecified: true,
// 		})

// 	if httpResponse.Err != nil {
// 		fmt.Printf("Error:%+v\n", httpResponse.Err)
// 		return nil, httpResponse.Err
// 	}

// 	fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
// 	bookingResponse := &model.AttractionBookingResponse{}

// 	errResponse := json.Unmarshal(httpResponse.ResponseBody, bookingResponse)

// 	if errResponse != nil {
// 		fmt.Printf("error = %+v\n", errResponse)
// 		return nil, errResponse
// 	}

// 	return bookingResponse, nil

// }

// func (m *AttractionClient) SendSearchRequest(searchRequest *model.AttractionSearchRequest) (*model.AttractionSearchResponse, error) {
// 	fmt.Printf("Called SendSearchRequest = %+v\n", searchRequest)

// 	if searchRequest.FromType == "PRT" && searchRequest.ToType == "AIR" {
// 		searchRequest.ToType = "GEO"
// 	}
// 	url := fmt.Sprintf("%s/from/%s/%s/to/%s/%s/travelling/%s",
// 		m.Settings.SearchEndPoint,
// 		searchRequest.FromType,
// 		searchRequest.FromCode,
// 		searchRequest.ToType,
// 		searchRequest.ToCode,
// 		searchRequest.TravelTime,
// 	)

// 	if searchRequest.IsReturn && searchRequest.ReturnTime != "" {
// 		url = url + "/return/" + searchRequest.ReturnTime
// 	}

// 	url = fmt.Sprintf("%s/adults/%d/children/%d/infants/%d", url, searchRequest.Adults, searchRequest.Children, searchRequest.Infants)

// 	httpClient := roomresutils.NewIntegrationHttp(url, m.CreateHttpHeaders())

// 	requestData, _ := json.Marshal(searchRequest)
// 	fmt.Printf("requestData = %s\n", requestData)

// 	httpResponse := httpClient.SendRequest(
// 		&roomresutils.IntegrationHttpRequest{
// 			Method:        "GET",
// 			UrlParameters: "",
// 		})

// 	if httpResponse.Err != nil {
// 		fmt.Printf("Error:%+v\n", httpResponse.Err)
// 		return nil, httpResponse.Err
// 	}

// 	fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
// 	searchResponse := &model.AttractionSearchResponse{}

// 	errResponse := json.Unmarshal(httpResponse.ResponseBody, searchResponse)

// 	if errResponse != nil {
// 		fmt.Printf("error = %+v\n", errResponse)
// 		return nil, errResponse
// 	}

// 	if searchResponse.Error != nil {
// 		return nil, nil
// 	}

// 	if searchResponse.Travelling != nil {
// 		for _, product := range searchResponse.Travelling.Products {
// 			product.General.ProductImage = roomresutils.GetImageUrlByProductType(product.General.ProductType)
// 		}
// 	}

// 	return searchResponse, nil
// }

// func (m *AttractionClient) GetAllRoutes(request *model.GetAllRoutesRequest) *model.GetAllRoutesResponse {
// 	response, _ := m.SendGetAllRoutesRequest(request)

// 	return response
// }

// func (m *AttractionClient) SendGetAllRoutesRequest(searchRequest *model.GetAllRoutesRequest) (*model.GetAllRoutesResponse, error) {
// 	fmt.Printf("Called SendGetAllRoutesRequest = %+v\n", searchRequest)

// 	url := fmt.Sprintf("%s/%s/%s",
// 		m.Settings.GetAllRoutesEndpoint,
// 		searchRequest.Type,
// 		searchRequest.Code,
// 	)

// 	httpClient := roomresutils.NewIntegrationHttp(url, m.CreateHttpHeaders())

// 	requestData, _ := json.Marshal(searchRequest)
// 	fmt.Printf("requestData = %s\n", requestData)

// 	httpResponse := httpClient.SendRequest(
// 		&roomresutils.IntegrationHttpRequest{
// 			Method:        "GET",
// 			UrlParameters: "",
// 		})

// 	if httpResponse.Err != nil {
// 		fmt.Printf("Error:%+v\n", httpResponse.Err)
// 		return nil, httpResponse.Err
// 	}

// 	fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
// 	searchResponse := &model.GetAllRoutesResponse{}

// 	errResponse := json.Unmarshal(httpResponse.ResponseBody, searchResponse)

// 	if errResponse != nil {
// 		fmt.Printf("error = %+v\n", errResponse)
// 		return nil, errResponse
// 	}

// 	return searchResponse, nil
// }

// func (m *AttractionClient) GetPickupLocationByAttractionis(searchRequest *model.GetLocationRequest) (*model.GetLocationResponse, error) {
// 	fmt.Printf("Called SendSearchRequestByAttractionis = %+v\n", searchRequest)

// 	urlParam := fmt.Sprintf("?term=%s&element=pickup&pickup=&gatewaytypeid=&gatewaytype=pickup&lang=en&formtab=private_address&location_types[]=gateway&location_types[]=resort&location_types[]=hotel&location_types[]=address",
// 		searchRequest.Query,
// 	)

// 	httpClient := roomresutils.NewIntegrationHttp(m.Settings.GetPickupLocationsEndpoint, m.CreateHttpHeadersForAttractionis())

// 	fmt.Printf("urlParam = %s\n", urlParam)

// 	httpResponse := httpClient.SendRequest(
// 		&roomresutils.IntegrationHttpRequest{
// 			Method:        "GET",
// 			UrlParameters: urlParam,
// 		})

// 	if httpResponse.Err != nil {
// 		fmt.Printf("Error:%+v\n", httpResponse.Err)
// 		return nil, httpResponse.Err
// 	}

// 	fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
// 	searchResponse := &model.GetLocationResponse{}

// 	errResponse := json.Unmarshal(httpResponse.ResponseBody, searchResponse)

// 	if errResponse != nil {
// 		fmt.Printf("error = %+v\n", errResponse)
// 		return nil, errResponse
// 	}

// 	return searchResponse, nil
// }

// func (m *AttractionClient) GetDropoffLocationByAttractionis(searchRequest *model.GetLocationRequest) (*model.GetLocationResponse, error) {
// 	fmt.Printf("Called GetDropoffLocationByAttractionis = %+v\n", searchRequest)

// 	urlParam := fmt.Sprintf("?term=%s&element=dropoff&gatewaytype=dropoff&country=%s&pickup_result_language=en&latitude=%s&longitude=%s&gatewaytypeid=&lang=en&formtab=private_address&pickup=%d|%d&location_types[]=resort&location_types[]=hotel&location_types[]=address",
// 		searchRequest.Query,
// 		searchRequest.PickupLocation.CountryCode,
// 		searchRequest.PickupLocation.Latitude,
// 		searchRequest.PickupLocation.Longitude,
// 		searchRequest.PickupLocation.AirportId,
// 		searchRequest.PickupLocation.ResortId,
// 	)

// 	httpClient := roomresutils.NewIntegrationHttp(m.Settings.GetPickupLocationsEndpoint, m.CreateHttpHeadersForAttractionis())

// 	requestData, _ := json.Marshal(searchRequest)
// 	fmt.Printf("requestData = %s\n", requestData)

// 	httpResponse := httpClient.SendRequest(
// 		&roomresutils.IntegrationHttpRequest{
// 			Method:        "GET",
// 			UrlParameters: urlParam,
// 		})

// 	if httpResponse.Err != nil {
// 		fmt.Printf("Error:%+v\n", httpResponse.Err)
// 		return nil, httpResponse.Err
// 	}

// 	fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
// 	searchResponse := &model.GetLocationResponse{}

// 	errResponse := json.Unmarshal(httpResponse.ResponseBody, searchResponse)

// 	if errResponse != nil {
// 		fmt.Printf("error = %+v\n", errResponse)
// 		return nil, errResponse
// 	}

// 	return searchResponse, nil
// }

// func (m *AttractionClient) Init() {

// }
