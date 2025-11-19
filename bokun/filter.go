package bokun

import (
	"fmt"
	"strconv"
	"time"

	roomresutils "roomres/utils"
)

func (m *BokunApiClient) VerifyTours(searchRequest *ActivityQuery, candidates []*SearchResultItem) []*SearchResultItem {
	var i int = 0
	var maxBatches int = m.Settings.NumberOfThreads

	if len(candidates) < maxBatches {
		maxBatches = len(candidates)
	}
	closableChannel := roomresutils.NewClosableChannel()

	for i < maxBatches {
		go m.CheckAvailabilityRequestBatchChannel(closableChannel, searchRequest, candidates[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = m.Settings.SmartTimeout
	var responses []*SearchResultItem

	for len(responses) < len(candidates) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:

			if response == nil {
				responses = append(responses, nil)
			} else {
				responses = append(responses, response.(*SearchResultItem))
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

		if i < len(candidates) {
			go m.CheckAvailabilityRequestBatchChannel(closableChannel, searchRequest, candidates[i])
			i++
		}
	}

	if len(responses) < len(candidates) {
		m.Log.LogEvent(roomresutils.EventTypeInfo2,
			"Bokun - FilterSearchResult ",
			fmt.Sprintf("%d - %d", len(candidates), len(responses)),
		)
	}

	filteredResponse := []*SearchResultItem{}

	for _, response := range responses {
		if response != nil {
			filteredResponse = append(filteredResponse, response)
		}
	}

	return filteredResponse
}

func (m *BokunApiClient) CheckAvailabilityRequestBatchChannel(closableChannel *roomresutils.ClosableChannel, searchRequest *ActivityQuery, searchResultItem *SearchResultItem) {

	defer func() {
		if err := recover(); err != nil {

			m.Log.LogEvent(roomresutils.EventTypeError, "Bokun - CheckAvailabilityRequestBatchChannel", fmt.Sprintf("%v", err))

			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	id, _ := strconv.Atoi(searchResultItem.Id)

	err, response := m.GetAvailabilities(&AvailabilitiesQuery{
		Id:    id,
		Start: searchRequest.StartDate,
		End:   searchRequest.EndDate,
	})

	if err != nil {
		m.Log.LogEvent(roomresutils.EventTypeError, "Bokun - CheckAvailabilityRequestBatchChannel", fmt.Sprintf("%v", err))

		closableChannel.Execute(func(channel chan interface{}) {
			channel <- nil
		})
	} else {
		if len(response) == 0 {
			m.Log.LogEvent(roomresutils.EventTypeWarning, "Bokun - CheckAvailabilityRequestBatchChannel - No availability", searchResultItem.Id)

			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		} else {
			closableChannel.Execute(func(channel chan interface{}) {
				channel <- searchResultItem
			})
		}
	}
}
