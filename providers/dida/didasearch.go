package dida

import (
	"encoding/json"
	"fmt"
	roomresutils "roomres/utils"
	"time"

	"github.com/go-errors/errors"
)

func (m *DidaClient) SplitSearchRequests(combinedSearchRequest *PriceSearchRequest) (searchRequests []*PriceSearchRequest) {

	if len(combinedSearchRequest.HotelIDList) > m.HotelsPerBatch {

		searchRequest := combinedSearchRequest.Clone()
		searchRequest.HotelIDList = []int{}

		for _, hotelId := range combinedSearchRequest.HotelIDList {

			if len(searchRequest.HotelIDList) >= m.HotelsPerBatch {
				searchRequests = append(searchRequests, searchRequest)

				searchRequest = combinedSearchRequest.Clone()
				searchRequest.HotelIDList = []int{}
			}

			searchRequest.HotelIDList = append(searchRequest.HotelIDList, hotelId)
		}

		searchRequests = append(searchRequests, searchRequest)

	} else {
		searchRequests = append(searchRequests, combinedSearchRequest)
	}

	return searchRequests
}

func (m *DidaClient) SendSearchRequests(searchRequests []*PriceSearchRequest) *PriceSearchResponse {

	//var requestChannel chan *PriceSearchResponse = make(chan *PriceSearchResponse)
	closableChannel := roomresutils.NewClosableChannel()

	var responses []*PriceSearchResponse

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
				responses = append(responses, response.(*PriceSearchResponse))
			}
		case <-time.After(time.Second * 20):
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

	combinedSearchResponse := &PriceSearchResponse{PriceSearchResponseSuccess: &PriceSearchResponseSuccess{
		PriceDetails: &PriceDetail{}, // Initialize PriceDetails
	}}

	for _, response := range responses {
		if response != nil && response.PriceSearchResponseSuccess != nil && response.PriceSearchResponseSuccess.PriceDetails != nil {
			combinedSearchResponse.PriceSearchResponseSuccess.PriceDetails.HotelList = append(
				combinedSearchResponse.PriceSearchResponseSuccess.PriceDetails.HotelList,
				response.PriceSearchResponseSuccess.PriceDetails.HotelList...,
			)
		}
	}

	return combinedSearchResponse
}

func (m *DidaClient) SendSearchRequestChannel(closableChannel *roomresutils.ClosableChannel, searchRequest *PriceSearchRequest) {

	defer func() {
		if err := recover(); err != nil {

			m.Log.LogEvent(roomresutils.EventTypeError,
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

func (m *DidaClient) SendSearchRequest(searchRequest *PriceSearchRequest) *PriceSearchResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.PriceSearchEndPoint, m.CreateHttpHeaders())

	requestData, err := json.Marshal(searchRequest)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "Dida SendSearchRequest - serialization", fmt.Sprintf("%v", searchRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "Dida SendSearchRequest - serialization", err.Error())
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendSearchRequest - request data", fmt.Sprintf("%s", requestData))
	}

	httpResponse, errResponseA := httpClient.Send(requestData)

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendSearchRequest - response data", fmt.Sprintf("%s", httpResponse))
	}

	if errResponseA != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - request", errResponseA.Error())
	}

	var serviceResponse PriceSearchResponse

	errResponse := json.Unmarshal(
		httpResponse,
		&serviceResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - deserialization", fmt.Sprintf("%v", searchRequest))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - deserialization", fmt.Sprintf("%s", httpResponse))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSearchRequest - deserialization", errResponse.Error())
	}

	return &serviceResponse
}
