package getaroom

import (
	"crypto/tls"
	"encoding/json"
	"encoding/xml"
	"io/ioutil"
	"net/http"
	"net/url"
	"roomres/hbemodels/models"
	roomresutils "roomres/utils"
	"strconv"
	"strings"
	"time"
)

func (m *GetaroomClient) NewSearchRequest() *SearchRequest {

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

func (m *GetaroomClient) SendSearchRequestChannel(hotelSearchRequest *models.HotelSearchRequest, closableChannel *ClosableChannel, searchRequest *SearchRequest) {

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

func (m *GetaroomClient) SendSearchRequests(hotelSearchRequest *models.HotelSearchRequest, searchRequests []*SearchRequest) *SearchResponse {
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

			if response == nil {
				responses = append(responses, nil)
			} else {
				responses = append(responses, response.(*SearchResponse))
			}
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

func (m *GetaroomClient) CreateHttpSearchHeaders() map[string]string {

	return map[string]string{
		"Content-Type": "application/json",
		"Accept":       "application/json",
	}
}

func (m *GetaroomClient) SendSearchRequest(hotelSearchRequest *models.HotelSearchRequest, request *SearchRequest) *SearchResponse {

	if m.Settings.IgnoreSSL {
		http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})
	searchEndPoint := m.Settings.SearchEndPoint
	// preBookingEndPoint := m.Settings.PropertyEndPoint;
	apiKey := m.Settings.ApiKey
	auth_token := m.Settings.SecretKey
	layout := "2006-01-02"
	check_in_date, _ := time.Parse(layout, hotelSearchRequest.CheckIn)
	check_out_date, _ := time.Parse(layout, hotelSearchRequest.CheckOut)
	formatted_checkin := check_in_date.Format("01/02/2006")
	formatted_checkout := check_out_date.Format("01/02/2006")

	var path = searchEndPoint + "?check_in=" + formatted_checkin + "&check_out=" + formatted_checkout + "&api_key=" + apiKey + "&auth_token=" + auth_token + request.Occupancy + "&transaction_id=123456" + "&booking_currency=" + m.Settings.Currency

	if !hotelSearchRequest.Details {
		path += "&lowest_by_type=true"
	}

	// var roomReference RoomReference
	// if (hotelSearchRequest.Details && len(hotelSearchRequest.SpecificRoomRefs)>0) {
	// 	type RoomReference struct {
	// 		RoomId string
	// 		RatePlanCode string
	// 	}
	// 	hotelId:=hotelSearchRequest.HotelIds[0]
	// 	s := strings.Split(hotelId, "_")
	// 	error:= json.Unmarshal([]byte(hotelSearchRequest.SpecificRoomRefs[0]),&roomReference)
	// 	fmt.Println("error",error)
	// 	preBookingPath := preBookingEndPoint + "/" +  s[1] + "/room_availability?" + request.Occupancy + "&" +"check_in="+ formatted_checkin + "&check_out=" + formatted_checkout + "&api_key="+ apiKey +"&auth_token="+ auth_token + "&room_id=" + roomReference.RoomId + "&rate_plan_code=" + roomReference.RatePlanCode + "&point_of_sale=web"
	// 	httpClient := roomresutils.NewIntegrationHttp(preBookingPath, m.CreateHttpSearchHeaders())
	// 	httpResponse := httpClient.SendRequestWithCompression(
	// 		&roomresutils.IntegrationHttpRequest{
	// 			Method:        "GET",
	// 		})
	// 	body := httpResponse.ResponseBody
	// 	var availabilityResponse *AvailabilityResponse
	// 	conv_error := xml.Unmarshal(body, &availabilityResponse)
	// 	if conv_error != nil {
	// 		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+"  Prebook - request", conv_error.Error())
	// 	}
	// 	if availabilityResponse.Status.Success == nil{
	// 		hotels := []*Hotel{}
	// 		return &SearchResponse{
	// 			Hotels: hotels,
	// 		}
	// 	}
	// }

	data := url.Values{}
	for _, hotelId := range request.PropertyIds {
		s := strings.Split(hotelId, "_")
		data.Add("property_id[]", s[1])
	}
	client := &http.Client{}
	r, err := http.NewRequest("POST", path, strings.NewReader(data.Encode())) // URL-encoded payload

	logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+"  SendSearchRequest - request", strconv.Itoa(len(request.PropertyIds)))

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+"  SendSearchRequest - request", err.Error())
	}
	r.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Add("Content-Length", strconv.Itoa(len(data.Encode())))
	res, err := client.Do(r)
	if err != nil {
		test_str, _ := json.Marshal(err)
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+"  SendSearchRequest - Response", string(test_str))
	}
	defer res.Body.Close()
	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		// log.Fatal(err)
	}
	//fmt.Printf("\nbody of getaroomlib---->%s\n", body)
	var availabilityResponse *AvailabilityResponse
	conv_error := xml.Unmarshal(body, &availabilityResponse)
	if conv_error != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" Search Response Parsing- error", conv_error.Error())
	}

	hotels := []*Hotel{}
	propertyIds := []string{}
	for _, roomStay := range availabilityResponse.RoomStays {
		if !contains(propertyIds, roomStay.Room.PropertyId) {
			propertyIds = append(propertyIds, roomStay.Room.PropertyId)
		}
	}

	for _, propertyId := range propertyIds {
		roomStays := []*RoomStay{}
		for _, roomStay := range availabilityResponse.RoomStays {
			if roomStay.Room.PropertyId == propertyId {
				roomStays = append(roomStays, roomStay)
			}
		}
		hotel := &Hotel{
			RoomStays:  roomStays,
			PropertyId: propertyId,
		}
		hotels = append(hotels, hotel)
	}

	logScope.LogEvent(roomresutils.EventTypeInfo1, m.GetProviderName()+"  SendSearchRequest - response num hotels:", strconv.Itoa(len(hotels)))

	return &SearchResponse{
		Hotels: hotels,
	}
}

func (m *GetaroomClient) SearchRequest(hotelSearchRequest *models.HotelSearchRequest) *models.HotelSearchResponse {

	hotelSearchResponse := &models.HotelSearchResponse{}
	request := m.NewSearchRequest()
	mapping_hbe_to_searchrequest(hotelSearchRequest, request, m.Settings)

	if hotelSearchRequest.Details && len(hotelSearchRequest.SpecificRoomRefs) > 0 {

		preBookResult := m.PrebookAvailability(hotelSearchRequest, request)

		m.mapping_searchresponse_to_hbe(preBookResult.Hotels, hotelSearchRequest, hotelSearchResponse, m.RepositoryFactory)

		/*
			preBookResult:=m.Prebook(hotelSearchRequest,request)
			if(preBookResult==false){
				hotels := []*models.Hotel{}
				hotelSearchResponse.Hotels = hotels
				fmt.Printf("\nreturn empty hotels-----\n")
				return hotelSearchResponse
			}

		*/
	} else if hotelSearchRequest.Details {

		response := m.SendSingleHotelSearchRequest(hotelSearchRequest, request)

		m.mapping_searchresponse_to_hbe(response.Hotels, hotelSearchRequest, hotelSearchResponse, m.RepositoryFactory)

	} else {
		requests := SplitBatchSearchRequests(request, m.Settings.HotelsPerBatch)
		response := m.SendSearchRequests(hotelSearchRequest, requests)
		// response := m.SendSearchRequest(hotelSearchRequest, request)
		m.mapping_searchresponse_to_hbe(response.Hotels, hotelSearchRequest, hotelSearchResponse, m.RepositoryFactory)
	}
	return hotelSearchResponse
}
