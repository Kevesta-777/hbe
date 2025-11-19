package hbemodels

import (
	"encoding/json"
	"fmt"
	"os"
	"roomres/hbemodels/models"
	"roomres/rrcontext"
	"roomres/utils"
)

type HbeSearchClient struct {
	HbeSearchHostUrl string
	HbeSignature     string
	Context          *rrcontext.Context
}

func NewHbeSearchClientWithDefaults(context *rrcontext.Context) *HbeSearchClient {

	return &HbeSearchClient{
		HbeSearchHostUrl: os.Getenv("ROOMRES_HBESEARCH_HOST"),
		HbeSignature:     os.Getenv("HBE_SIGNATURE"),
		Context:          context,
	}
}

func (m *HbeSearchClient) SearchRequest(hotelSearchRequest *models.HotelSearchRequest) *models.SearchResponse {

	return m.SendSearchRequest(hotelSearchRequest)
}

func (m *HbeSearchClient) SendSearchRequest(searchRequest *models.HotelSearchRequest) *models.SearchResponse {

	logScope := m.Context.Log.StartLogScope(utils.LogScopeRef{})

	httpClient := utils.NewIntegrationHttp(
		m.HbeSearchHostUrl,
		map[string]string{
			"Hbe-Signature": m.HbeSignature,
		})

	requestData, err := json.Marshal(searchRequest)

	if err != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Search Service - serialization", fmt.Sprintf("%v", searchRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Search Service - serialization", err.Error())
	}

	/*if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, "HBE Search Service - request data", fmt.Sprintf("%s", requestData))
	}*/

	responseData, errResponse := httpClient.Send(requestData)

	/*if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, "HBE Search Service - response data", fmt.Sprintf("%s", responseData))
	}*/

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Search Service - request", fmt.Sprintf("%v", searchRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Search Service - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(utils.EventTypeError, "HBE Search Service - request", errResponse.Error())
	}

	var searchResponse *models.SearchResponse

	errResponse = json.Unmarshal(responseData, &searchResponse)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, "HBE Search Service - deserialization", fmt.Sprintf("%v", searchRequest))
		logScope.LogEvent(utils.EventTypeError, "HBE Search Service - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(utils.EventTypeError, "HBE Search Service - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(utils.EventTypeError, "HBE Search Service - deserialization", errResponse.Error())
	}

	return searchResponse
}
