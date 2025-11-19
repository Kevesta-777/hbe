package hoteldo

import (
	"encoding/xml"
	"fmt"
	roomresutils "roomres/utils"
	"time"
)

func (m *HotelDoClient) SendHotelInformationRequestChannel(closableChannel *ClosableChannel, hotelId string) {

	defer func() {
		if err := recover(); err != nil {
			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	hotel := m.SendHotelInformationRequest(hotelId)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- hotel
	})
}

//local functions
func (m *HotelDoClient) SendHotelInformationRequests(hotelIds []string) []*HotelInformation {

	closableChannel := NewClosableChannel()

	var i int = 0
	var maxBatches int = m.Settings.NumberOfThreads

	if len(hotelIds) < maxBatches {
		maxBatches = len(hotelIds)
	}

	hotels := []*HotelInformation{}

	for i < maxBatches {
		go m.SendHotelInformationRequestChannel(closableChannel, hotelIds[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = m.Settings.SmartTimeout

	for len(hotels) < len(hotelIds) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			hotels = append(hotels, response.(*HotelInformation))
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

		if i < len(hotelIds) {
			go m.SendHotelInformationRequestChannel(closableChannel, hotelIds[i])
			i++
		}
	}
	return hotels
}

func (m *HotelDoClient) SendHotelInformationRequest(hotelId string) *HotelInformation {
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.GetHotelInformationEndpoint, m.CreateHttpHeaders())

	var urlParameters string

	urlParameters = fmt.Sprintf("?a=%s&c=%s&ip=201.147.113.232&l=ing&h=%s&hash=ha:true",
		m.Settings.AffiliateID, m.Settings.ProfileCurrency, hotelId)

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendHotelInformationRequest - request", fmt.Sprintf("%s %s", m.Settings.GetHotelInformationEndpoint, urlParameters))
	}

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendHotelInformationRequest - request", fmt.Sprintf("%s %s", m.Settings.GetHotelInformationEndpoint, urlParameters))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendHotelInformationRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendHotelInformationRequest - error", httpResponse.Err.Error())

		return nil
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {
		logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" SendHotelInformationRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
	}

	var hotelInformation *HotelInformation
	errResponse := xml.Unmarshal(httpResponse.ResponseBody, &hotelInformation)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendHotelInformationRequest - request", fmt.Sprintf("%s %s", m.Settings.GetHotelInformationEndpoint, urlParameters))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendHotelInformationRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendHotelInformationRequest - json.Unmarshal", errResponse.Error())

		return nil
	}

	return hotelInformation
}
