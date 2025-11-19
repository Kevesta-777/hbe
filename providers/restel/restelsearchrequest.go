package restel

import (
	"encoding/xml"
	"fmt"
	"roomres/utils"
	"strings"
	"time"

	"golang.org/x/net/html/charset"
)

//local functions
func (m *RestelClient) SendSearchRequests(searchRequests []*SearchRequest) *SearchResponse {

	//fmt.Printf("SendSearchRequests - Start %d\n", len(searchRequests))
	//var requestChannel chan *SearchResponse = make(chan *SearchResponse)
	closableChannel := NewClosableChannel()

	var responses []*SearchResponse

	var i int = 0
	var maxBatches int = m.Settings.NumberOfThreads

	if len(searchRequests) < maxBatches {
		maxBatches = len(searchRequests)
	}

	for i < maxBatches {
		go m.SendSearchRequestChannel(closableChannel, searchRequests[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = m.Settings.SmartTimeout

	if len(searchRequests) > 0 && searchRequests[0].Details {
		smartTimeout = 30
	}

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
			go m.SendSearchRequestChannel(closableChannel, searchRequests[i])
			i++
		}
	}

	//fmt.Printf("RESTEL SendSearchRequest %d - %d\n", len(searchRequests), len(responses))

	combinedSearchResponse := &SearchResponse{
		ParamResult: &ParamResult{
			HotelResults: &HotelResults{
				Hotels: []*HotelResult{},
			},
		},
	}

	for _, response := range responses {

		if response != nil && response.ParamResult.HotelResults != nil {
			combinedSearchResponse.ParamResult.HotelResults.Hotels =
				append(
					combinedSearchResponse.ParamResult.HotelResults.Hotels,
					response.ParamResult.HotelResults.Hotels...,
				)
		}
	}

	return combinedSearchResponse
}

func (m *RestelClient) SendSearchRequestChannel(closableChannel *ClosableChannel, searchRequest *SearchRequest) {

	//("SendSearchRequestChannel : %+v, %+v\n", closableChannel, searchRequest)

	defer func() {
		if err := recover(); err != nil {

			// m.Log.LogEvent(utils.EventTypeError,
			// 	"RESTEL SendSearchRequest ",
			// 	fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			// )

			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	searchResponse := m.SendSearchRequest(searchRequest)

	//HotelID update with request one
	for _, hotel := range searchResponse.ParamResult.HotelResults.Hotels {
		hotel.HotelCode = "rtl_" + hotel.HotelCode + "|" + searchRequest.RestelSearchParam.Country + "|" + searchRequest.RestelSearchParam.Province
	}

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- searchResponse
	})
}
func (m *RestelClient) GetProviderName() string {
	return "Restel"
}

func (m *RestelClient) SendSearchRequest(searchRequest *SearchRequest) *SearchResponse {
	logScope := m.Log.StartLogScope(utils.LogScopeRef{})

	serializer := NewSerializer(true)
	httpClient := NewIntegrationHttp(m.Settings.BaseEndPoint, m.CreateHttpHeaders())

	requestData, _ := serializer.Serialize(searchRequest)

	logScope.LogEvent(utils.EventTypeInfo3, m.GetProviderName()+" SendSearchRequest - request data", fmt.Sprintf("%s", string(requestData)))

	bodyParameters := m.CreateHttpBodyParameters()
	bodyParameters["xml"] = string(requestData)

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			//RequestBody:          requestData,
			BodyParameters: bodyParameters,
		})

	requestData = nil

	if httpResponse.Err != nil {
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendSearchRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendSearchRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendSearchRequest - error", httpResponse.Err.Error())
		return nil
	}

	if logScope.AllowLogging(utils.EventTypeInfo3) {
		logScope.LogEvent(utils.EventTypeInfo3, m.GetProviderName()+" SendSearchRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
	}

	var searchResponse *SearchResponse

	responseData := ReplaceSpecialCharacters(string(httpResponse.ResponseBody))

	decoder := xml.NewDecoder(strings.NewReader(responseData))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&searchResponse)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendSearchRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendSearchRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendSearchRequest - unmarshal error", errResponse.Error())
		return nil
	}

	//remove invalid lins by checking room number
	roomNumber := utils.ConvertIntToString(searchRequest.RestelSearchParam.Type1RoomNumber)
	if searchResponse.ParamResult != nil && searchResponse.ParamResult.HotelResults != nil {
		hotels := []*HotelResult{}
		for _, hotelResult := range searchResponse.ParamResult.HotelResults.Hotels {
			roomPlans := []*RoomPlan{}
			for _, roomPlan := range hotelResult.HotelRestrict.RoomPlans {
				roomLines := []*RoomLine{}
				for _, roomLine := range roomPlan.RoomLine {
					linStrList := []string{}
					for _, linStr := range roomLine.CompressedAvailability {
						if strings.Split(linStr, "#")[1] == roomNumber {
							linStrList = append(linStrList, linStr)
						}
					}

					if len(linStrList) > 0 {
						roomLine.CompressedAvailability = linStrList
						roomLines = append(roomLines, roomLine)
					}
				}
				if len(roomLines) > 0 {
					roomPlan.RoomLine = roomLines
					roomPlans = append(roomPlans, roomPlan)
				}
			}

			if len(roomPlans) > 0 {
				hotelResult.HotelRestrict.RoomPlans = roomPlans
				hotels = append(hotels, hotelResult)
			}
		}
		searchResponse.ParamResult.HotelResults.Hotels = hotels
	}

	return searchResponse
}
