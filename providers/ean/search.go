package ean

import (
	"encoding/json"
	"fmt"
	"roomres/utils"
	"time"

	"github.com/go-errors/errors"
)

func (m *EanClient) SplitSearchRequests(combinedSearchRequest *SearchRequest) (searchRequests []*SearchRequest) {

	if len(combinedSearchRequest.HotelIds) > m.HotelsPerBatch {

		searchRequest := combinedSearchRequest.Clone()
		searchRequest.HotelIds = []string{}

		for _, hotelId := range combinedSearchRequest.HotelIds {

			if len(searchRequest.HotelIds) >= m.HotelsPerBatch {
				searchRequests = append(searchRequests, searchRequest)

				searchRequest = combinedSearchRequest.Clone()
				searchRequest.HotelIds = []string{}
			}

			searchRequest.HotelIds = append(searchRequest.HotelIds, hotelId)
		}

		searchRequests = append(searchRequests, searchRequest)

	} else {
		searchRequests = append(searchRequests, combinedSearchRequest)
	}

	return searchRequests
}

func (m *EanClient) SendSearchRequests(searchRequests []*SearchRequest) *SearchResponse {

	//var requestChannel chan *SearchResponse = make(chan *SearchResponse)
	closableChannel := utils.NewClosableChannel()

	var responses []*SearchResponse

	var i int = 0
	var maxBatches int = m.NumberOfThreads

	if len(searchRequests) < maxBatches {
		maxBatches = len(searchRequests)
	}

	for i < maxBatches {
		go m.SendSearchRequestChannel(closableChannel, searchRequests[i])
		i++
	}

	for len(responses) < len(searchRequests) {

		exit := false

		select {
		case response := <-closableChannel.Channel:
			if response == nil {
				responses = append(responses, nil)
			} else {
				responses = append(responses, response.(*SearchResponse))
			}
		case <-time.After(time.Second * 30):
			exit = true
			closableChannel.Close()
			break
		}

		if exit {
			break
		}

		if i < len(searchRequests) {
			go m.SendSearchRequestChannel(closableChannel, searchRequests[i])
			i++
		}
	}

	combinedSearchResponse := &SearchResponse{HotelList: &HotelList{}}

	for _, response := range responses {

		if response != nil && response.HotelList != nil {
			combinedSearchResponse.HotelList.HotelSummary =
				append(
					combinedSearchResponse.HotelList.HotelSummary,
					response.HotelList.HotelSummary...,
				)
		}
	}

	return combinedSearchResponse
}

func (m *EanClient) SendSearchRequestChannel(closableChannel *utils.ClosableChannel, searchRequest *SearchRequest) {

	defer func() {
		if err := recover(); err != nil {

			m.Log.LogEvent(utils.EventTypeError,
				m.GetProviderName()+" SendSearchRequest ",
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	searchResponse := m.SendSearchRequest(searchRequest)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- searchResponse
	})
}

func (m *EanClient) SendSearchRequest(searchRequest *SearchRequest) *SearchResponse {

	logScope := m.Log.StartLogScope(utils.LogScopeRef{})

	httpClient := utils.NewIntegrationHttp(m.SearchEndPoint, nil)

	requestedUrlParams := searchRequest.GenerateRequestedUrl()

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, m.GetProviderName()+" SendSearchRequest - request data", fmt.Sprintf("%s", requestedUrlParams))
	}

	httpResponse := httpClient.SendRequest(&utils.IntegrationHttpRequest{Method: "GET", UrlParameters: requestedUrlParams, RequestBodySpecified: false})

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, m.GetProviderName()+" SendSearchRequest - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	if httpResponse.Err != nil {
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendSearchRequest - request", fmt.Sprintf("%s", requestedUrlParams))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendSearchRequest - request", httpResponse.Err.Error())
	}

	var serviceResponse ServiceResponse

	//time1 := time.Now()

	preProcessedBody := []byte(utils.ConvertObjectsToArray(
		[]string{"HotelRoomResponse", "HotelSummary", "RateInfo", "Surcharge", "ValueAdd", "BedType", "Room"},
		string(httpResponse.ResponseBody)))

	//time2 := time.Now()
	//logScope.LogEvent(roomresutils.EventTypeError, "SendSearchRequest - deserialization", fmt.Sprintf("%s - %s", time1.Format("006-01-02T15:04:05.999999-07:00"), time2.Format("006-01-02T15:04:05.999999-07:00")))

	errResponse := json.Unmarshal(
		preProcessedBody,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendSearchRequest - deserialization", fmt.Sprintf("%v", searchRequest))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendSearchRequest - deserialization", fmt.Sprintf("%s", requestedUrlParams))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendSearchRequest - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendSearchRequest - deserialization", errResponse.Error())
	}

	return serviceResponse.HotelListResponse
}
