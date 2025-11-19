package bokun

import (
	"bytes"
	"encoding/json"
	"fmt"
	"roomres/repository"
	roomresutils "roomres/utils"
)

func (m *BokunApiClient) SearchActivity(searchRequest *ActivityQuery) (error, *SearchResultsDto) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	path := "/activity.json/search?lang=" + m.Settings.Language + "&currency=" + m.Settings.Currency
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ApiEndPoint+path, m.CreateHttpHeaders("POST", path))

	requestData, _ := json.Marshal(searchRequest)
	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SearchActivity - request", string(requestData))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBody:          requestData,
			RequestBodySpecified: true,
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SearchActivity - request", string(requestData))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SearchActivity - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SearchActivity - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	var serviceResponse SearchResultsDto

	body, err := roomresutils.RetrieveCompressedDataByReader(httpResponse.Response.Header, bytes.NewReader(httpResponse.ResponseBody))

	var errResponse error

	if err != nil {
		errResponse = err
	} else {

		errResponse = json.Unmarshal(
			body,
			&serviceResponse)
	}

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SearchActivity - request", string(requestData))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SearchActivity - response", fmt.Sprintf("%s", body))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SearchActivity - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, &serviceResponse
}

// func (m *BokunApiClient) GetActivityContent(activityContentRequest *attraction.ActivityContentRequest) (error, *attraction.ActivityContentResponse) {

// 	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

// 	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ContentApiEndPoint+"/activities", m.CreateHttpHeaders())

// 	requestData, _ := json.Marshal(activityContentRequest)
// 	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
// 		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetActivityContent - request", fmt.Sprintf("%s", requestData))
// 	}

// 	httpResponse := httpClient.SendRequest(
// 		&roomresutils.IntegrationHttpRequest{
// 			Method:               "POST",
// 			UrlParameters:        "",
// 			RequestBody:          requestData,
// 			RequestBodySpecified: true,
// 		})

// 	if httpResponse.Err != nil {
// 		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetActivityContent - request", fmt.Sprintf("%s", requestData))
// 		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetActivityContent - response error", httpResponse.Err.Error())
// 		return httpResponse.Err, nil
// 	}

// 	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
// 		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetActivityContent - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
// 	}

// 	var serviceResponse attraction.ActivityContentResponse

// 	errResponse := json.Unmarshal(
// 		httpResponse.ResponseBody,
// 		&serviceResponse)

// 	if errResponse != nil {
// 		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetActivityContent - request", fmt.Sprintf("%s", requestData))
// 		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetActivityContent - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
// 		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetActivityContent - deserialization", errResponse.Error())
// 		return errResponse, nil
// 	}

// 	return nil, &serviceResponse
// }

func (m *BokunApiClient) GetActivityDetail(activityId int) (error, *ActivityDto) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	path := fmt.Sprintf("/activity.json/%d?lang=%s&currency=%s", activityId, m.Settings.Language, m.Settings.Currency)
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ApiEndPoint+path, m.CreateHttpHeaders("GET", path))

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetActivityDetail - request", fmt.Sprintf("%s", path))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetActivityDetail - request", fmt.Sprintf("%s", path))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetActivityDetail - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetActivityDetail - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	var serviceResponse ActivityDto
	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetActivityDetail - request", fmt.Sprintf("%s", path))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetActivityDetail - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetActivityDetail - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, &serviceResponse
}

func (m *BokunApiClient) GetAvailabilities(request *AvailabilitiesQuery) (error, []*Availability) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	path := fmt.Sprintf("/activity.json/%d/availabilities?start=%s&end=%s&lang=%s&currency=%s", request.Id, request.Start, request.End, m.Settings.Language, m.Settings.Currency)
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ApiEndPoint+path, m.CreateHttpHeaders("GET", path))

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetAvailabilities - request", path)
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetAvailabilities - request", path)
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetAvailabilities - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetAvailabilities - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	serviceResponse := []*Availability{}
	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetAvailabilities - request", fmt.Sprintf("%s", path))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetAvailabilities - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetAvailabilities - deserialization", errResponse.Error())
		return errResponse, nil
	}

	//filter availabilityCount is valid only
	result := []*Availability{}
	for _, availability := range serviceResponse {
		if availability.AvailabilityCount > 0 {
			result = append(result, availability)
		}
	}

	return nil, result
}

func (m *BokunApiClient) ReserveBooking(request *ReserveBookingRequest) (error, *BookingDetailsDto) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	path := "/booking.json/guest/" + request.SessionId + "/reserve?paymentParameters=" + request.PaymentParameters + "&currency=" + m.Settings.Currency
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ApiEndPoint+path, m.CreateHttpHeaders("POST", path))

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" ReserveBooking - request", path)
	}

	requestBody, _ := json.Marshal(request.Body)

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "POST",
			UrlParameters: "",
			RequestBody:   requestBody,
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" ReserveBooking - request", path)
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" ReserveBooking - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" ReserveBooking - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	serviceResponse := &BookingDetailsDto{}
	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" ReserveBooking - request", fmt.Sprintf("%s", path))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" ReserveBooking - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" ReserveBooking - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, serviceResponse
}

func (m *BokunApiClient) ReserveAndPayBooking(request *ReservePayConfirmBookingRequest) (error, *BookingDetailsDto) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	path := "/booking.json/guest/" + request.SessionId + "/reserve-pay-confirm?sendCustomerNotification=true&currency=" + m.Settings.Currency
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ApiEndPoint+path, m.CreateHttpHeaders("POST", path))

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" ReserveAndPayBooking - request", path)
	}

	requestBody, _ := json.Marshal(request.Body)

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "POST",
			UrlParameters: "",
			RequestBody:   requestBody,
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" ReserveAndPayBooking - request", path)
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" ReserveAndPayBooking - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" ReserveAndPayBooking - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	serviceResponse := &BookingDetailsDto{}
	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" ReserveAndPayBooking - request", fmt.Sprintf("%s", path))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" ReserveAndPayBooking - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" ReserveAndPayBooking - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, serviceResponse
}

func (m *BokunApiClient) ConfirmBooking(request *ConfirmBookingRequest) (error, *BookingDetailsDto) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	path := "/booking.json/guest/" + request.ConfirmationCode + "/confirm?sendCustomerNotification=true&lang=" + m.Settings.Language + "&currency=" + m.Settings.Currency
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ApiEndPoint+path, m.CreateHttpHeaders("POST", path))

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" ConfirmBooking - request", path)
	}

	requestBody, _ := json.Marshal(request.Body)

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "POST",
			UrlParameters: "",
			RequestBody:   requestBody,
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" ConfirmBooking - request", path)
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" ConfirmBooking - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" ConfirmBooking - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	serviceResponse := &BookingDetailsDto{}
	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" ConfirmBooking - request", fmt.Sprintf("%s", path))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" ConfirmBooking - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" ConfirmBooking - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, serviceResponse
}

func (m *BokunApiClient) PickupPlaces(request *PickupPlacesQuery) (error, *ActivityPlacesDto) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	path := fmt.Sprintf("/activity.json/%d/pickup-places?lang=%s&currency=%s", request.Id, m.Settings.Language, m.Settings.Currency)
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ApiEndPoint+path, m.CreateHttpHeaders("GET", path))

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" PickupPlaces - request", path)
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" PickupPlaces - request", path)
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" PickupPlaces - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" PickupPlaces - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	serviceResponse := &ActivityPlacesDto{}
	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" PickupPlaces - request", fmt.Sprintf("%s", path))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" PickupPlaces - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" PickupPlaces - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, serviceResponse
}

func (m *BokunApiClient) PriceList(request *PriceListQuery) (error, *ActivityPriceListDto) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	path := fmt.Sprintf("/activity.json/%d/price-list?currency=%s", request.Id, m.Settings.Currency)
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ApiEndPoint+path, m.CreateHttpHeaders("GET", path))

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" PriceList - request", path)
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" PriceList - request", path)
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" PriceList - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" PriceList - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	serviceResponse := &ActivityPriceListDto{}
	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" PriceList - request", fmt.Sprintf("%s", path))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" PriceList - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" PriceList - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, serviceResponse
}

func (m *BokunApiClient) GetCart(request *GetCartQuery) (error, *ShoppingCart) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	path := "/cart.json/" + request.SessionId + "?lang=" + m.Settings.Language + "&currency=" + m.Settings.Currency
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ApiEndPoint+path, m.CreateHttpHeaders("GET", path))

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetCart - request", path)
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+"GetCart - request", path)
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetCart - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetCart - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	serviceResponse := &ShoppingCart{}
	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetCart - request", fmt.Sprintf("%s", path))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetCart - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetCart - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, serviceResponse

}

func (m *BokunApiClient) CartAddActivity(request *CartAddActivityRequest) (error, *ShoppingCart) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	path := "/cart.json/" + request.SessionId + "/activity?lang=" + m.Settings.Language + "&currency=" + m.Settings.Currency
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ApiEndPoint+path, m.CreateHttpHeaders("POST", path))

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" CartAddActivity - request", path)
	}

	requestBody, _ := json.Marshal(request.Body)

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBody:          requestBody,
			RequestBodySpecified: true,
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" CartAddActivity - request", path)
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" CartAddActivity - request body", string(requestBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" CartAddActivity - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" CartAddActivity - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	serviceResponse := &ShoppingCart{}
	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" CartAddActivity - request", fmt.Sprintf("%s", path))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" CartAddActivity - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" CartAddActivity - deserialization", errResponse.Error())
		return errResponse, nil
	}

	if serviceResponse.ActivityBookings == nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" CartAddActivity - request", fmt.Sprintf("%s", path))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" CartAddActivity - request body", string(requestBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" CartAddActivity - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		return fmt.Errorf("Something is wrong"), nil
	}

	return nil, serviceResponse
}

func (m *BokunApiClient) GetCheckoutOptions(request *GetCheckoutOptionsQuery) (error, *Checkout) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	path := "/checkout.json/options/shopping-cart/" + request.SessionId + "?lang=" + m.Settings.Language + "&currency=" + m.Settings.Currency
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ApiEndPoint+path, m.CreateHttpHeaders("GET", path))

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetCheckoutOptions - request", path)
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+"GetCheckoutOptions - request", path)
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetCheckoutOptions - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetCheckoutOptions - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	serviceResponse := &Checkout{}
	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetCheckoutOptions - request", fmt.Sprintf("%s", path))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetCheckoutOptions - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetCheckoutOptions - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, serviceResponse

}

func (m *BokunApiClient) CheckoutSubmit(request *CheckoutSubmitRequest, internalBookingId int) (error, *CheckoutResponse) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	path := "/checkout.json/submit?lang=" + m.Settings.Language + "&currency=" + m.Settings.Currency
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ApiEndPoint+path, m.CreateHttpHeaders("POST", path))

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" CheckoutSubmit - request", path)
	}

	requestBody, _ := json.Marshal(request.Body)
	fmt.Println("requestBody", string(requestBody))

	m.ProviderLogRepository.CreateLogRecord(MultiTour_ProviderId, repository.ProviderLogType_BookingMakeRequest, fmt.Sprintf("%d", internalBookingId), string(requestBody))

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBody:          requestBody,
			RequestBodySpecified: true,
		},
	)

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" CheckoutSubmit - request", path)
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" CheckoutSubmit - request data", string(requestBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" CheckoutSubmit - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}

	m.ProviderLogRepository.CreateLogRecord(MultiTour_ProviderId, repository.ProviderLogType_BookingMakeResponse, fmt.Sprintf("%d", internalBookingId), string(httpResponse.ResponseBody))

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" CheckoutSubmit - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	serviceResponse := &CheckoutResponse{}
	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" CheckoutSubmit - request", fmt.Sprintf("%s", path))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" CheckoutSubmit - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" CheckoutSubmit - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, serviceResponse
}

func (m *BokunApiClient) CancelBooking(request *CancelBookingRequest, internalBookingId int) (error, *CancelBookingResponse) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	path := "/booking.json/cancel-booking/" + request.ConfirmationCode + "?lang=" + m.Settings.Language + "&currency=" + m.Settings.Currency
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ApiEndPoint+path, m.CreateHttpHeaders("POST", path))

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" CancelBooking - request", path)
	}

	requestBody, _ := json.Marshal(request.Body)

	m.ProviderLogRepository.CreateLogRecord(MultiTour_ProviderId, repository.ProviderLogType_BookingCancelConfirmationRequest, fmt.Sprintf("%d", internalBookingId), string(requestBody))

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBody:          requestBody,
			RequestBodySpecified: true,
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" CancelBooking - request", path)
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" CancelBooking - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}

	m.ProviderLogRepository.CreateLogRecord(MultiTour_ProviderId, repository.ProviderLogType_BookingCancelConfirmationResponse, fmt.Sprintf("%d", internalBookingId), string(httpResponse.ResponseBody))

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" CancelBooking - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	serviceResponse := &CancelBookingResponse{}
	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" CancelBooking - request", fmt.Sprintf("%s", path))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" CancelBooking - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" CancelBooking - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, serviceResponse
}

func (m *BokunApiClient) GetBookingStatus(request *GetBookingStatusQuery) (error, *BookingDetailsDto) {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	path := "/booking.json/booking/" + request.Id + "?lang=" + m.Settings.Language + "&currency=" + m.Settings.Currency
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ApiEndPoint+path, m.CreateHttpHeaders("GET", path))

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetBookingStatus - request", path)
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingStatus - request", path)
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingStatus - response error", httpResponse.Err.Error())
		return httpResponse.Err, nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" GetBookingStatus - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	serviceResponse := &BookingDetailsDto{}
	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingStatus - request", fmt.Sprintf("%s", path))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingStatus - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" GetBookingStatus - deserialization", errResponse.Error())
		return errResponse, nil
	}

	return nil, serviceResponse

}

func (m *BokunApiClient) EditBooking(request interface{}) error {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	path := "/booking.json/edit"
	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ApiEndPoint+path, m.CreateHttpHeaders("POST", path))

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" CheckoutSubmit - request", path)
	}

	requestBody, _ := json.Marshal(request)
	fmt.Println("requestBody", string(requestBody))

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBody:          requestBody,
			RequestBodySpecified: true,
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" EditBooking - request", path)
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" EditBooking - request data", string(requestBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" EditBooking - response error", httpResponse.Err.Error())
		return httpResponse.Err
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" EditBooking - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	serviceResponse := &CheckoutResponse{}
	errResponse := json.Unmarshal(
		httpResponse.ResponseBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" EditBooking - request", fmt.Sprintf("%s", path))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" EditBooking - response", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" EditBooking - deserialization", errResponse.Error())
		return errResponse
	}

	return nil
}
