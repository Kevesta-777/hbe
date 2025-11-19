package restel

import (
	"encoding/xml"
	"fmt"
	"roomres/utils"
	"strings"
	"time"

	"golang.org/x/net/html/charset"
)

func (m *RestelClient) SendCancelFeeDetailRequests(requests []*CancelFeeDetailRequest) []*CancelFeeDetailResponse {

	//fmt.Printf("SendSearchRequests - Start %d\n", len(searchRequests))
	//var requestChannel chan *SearchResponse = make(chan *SearchResponse)
	closableChannel := NewClosableChannel()

	var responses []*CancelFeeDetailResponse

	var i int = 0
	var maxBatches int = m.Settings.NumberOfThreads

	if len(requests) < maxBatches {
		maxBatches = len(requests)
	}

	for i < maxBatches {
		go m.SendCancelFeeDetailRequestChannel(closableChannel, requests[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = m.Settings.SmartTimeout

	for len(responses) < len(requests) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			responses = append(responses, response.(*CancelFeeDetailResponse))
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

		if i < len(requests) {
			go m.SendCancelFeeDetailRequestChannel(closableChannel, requests[i])
			i++
		}
	}

	return responses
}

func (m *RestelClient) SendCancelFeeDetailRequestChannel(closableChannel *ClosableChannel, request *CancelFeeDetailRequest) {

	//("SendSearchRequestChannel : %+v, %+v\n", closableChannel, searchRequest)

	defer func() {
		if err := recover(); err != nil {

			// m.Log.LogEvent(roomresutils.EventTypeError,
			// 	"RESTEL SendSearchRequest ",
			// 	fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			// )

			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	searchResponse := m.SendCancelFeeDetailRequest(request)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- searchResponse
	})
}

func (m *RestelClient) SendCancelFeeDetailRequest(request *CancelFeeDetailRequest) *CancelFeeDetailResponse {
	serializer := NewSerializer(true)
	httpClient := NewIntegrationHttp(m.Settings.BaseEndPoint, m.CreateHttpHeaders())

	requestData, _ := serializer.Serialize(request)

	//fmt.Printf("%+v\n", searchRequest)
	//fmt.Printf("Cancellation requestData = %s\n", requestData)
	//LogToFile("restel", "[144] Cancel Fee Detail Request Data")
	//LogToFile("restel", string(requestData))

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
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return nil
	}

	//fmt.Printf("Cancellation Response = %s\n", httpResponse.ResponseBody)
	//LogToFile("restel", "[144] Cancel Fee Detail Response Data")
	//LogToFile("restel", string(httpResponse.ResponseBody))

	var response *CancelFeeDetailResponse

	responseData := ReplaceSpecialCharacters(string(httpResponse.ResponseBody))

	decoder := xml.NewDecoder(strings.NewReader(responseData))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&response)

	//errResponse := xml.Unmarshal(httpResponse.ResponseBody, &searchResponse)

	if errResponse != nil {
		fmt.Printf("error = %+v, %s\n", errResponse, errResponse)
		return nil
	}

	response.CancelFeeDetailResponseParam.RequestKey = GetStringArrayHash(request.CancelFeeDetailRequestParam.BookingLine)

	//fmt.Printf("Response = %+v\n", searchResponse)

	return response
}

//added for certification test
func (m *RestelClient) SendCancelFeeInformationRequest(request *CancelFeeInformationRequest) *CancelFeeDetailResponse {
	logScope := m.Log.StartLogScope(utils.LogScopeRef{})
	serializer := NewSerializer(true)
	httpClient := NewIntegrationHttp(m.Settings.BaseEndPoint, m.CreateHttpHeaders())

	request.ServiceNumber = m.CxlFeeInfomationEndpoint
	requestData, _ := serializer.Serialize(request)

	logScope.LogEvent(utils.EventTypeInfo3, m.GetProviderName()+" SendCancelFeeInformationRequest - request data", fmt.Sprintf("%s", string(requestData)))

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
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendCancelFeeInformationRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendCancelFeeInformationRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendCancelFeeInformationRequest - error", httpResponse.Err.Error())
		return nil
	}

	if logScope.AllowLogging(utils.EventTypeInfo3) {
		logScope.LogEvent(utils.EventTypeInfo3, m.GetProviderName()+" SendCancelFeeInformationRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
	}

	var response *CancelFeeDetailResponse

	decoder := xml.NewDecoder(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&response)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendSearchRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendSearchRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendSearchRequest - unmarshal error", errResponse.Error())
		return nil
	}

	return response
}
