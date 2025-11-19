package unicaapi

import (
	"encoding/json"
	"fmt"
	"roomres/model/unicaapi"
	"roomres/repository"
	"roomres/rrcontext"
	roomresutils "roomres/utils"
)

type UnicaApiClientAction struct {
	Context *rrcontext.Context

	Settings *unicaapi.Settings
}

func NewUnicaApiClientAction(context *rrcontext.Context) *UnicaApiClientAction {
	settingsJson := context.Profiles[1].GetVariableValueOrEmpty(repository.UnicaSettingEnum)

	var settings *unicaapi.Settings

	err := json.Unmarshal([]byte(settingsJson), &settings)
	if err != nil {
		fmt.Println("NewUnicaApiClientAction Settings Error", err)
	}

	return &UnicaApiClientAction{
		Context: context,

		Settings: settings,

		/*
			Settings: &unicaapi.Settings{
				AccountId: "johndoe",
				ApiKey:    "06861fcd-1a22-4e49-8321-5d42e78ea68b",
				ApiUrlv1:  "http://prod-unica-apis.vervotech.com/api",
				ApiUrlv2:  "http://prod-unica-apis.vervotech.com/api/2.0",
			},
		*/
	}
}

func (m *UnicaApiClientAction) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "application/json",
		"Accept":       "application/json",
		"apikey":       m.Settings.ApiKey,
		"accountid":    m.Settings.AccountId,
	}
}

func (m *UnicaApiClientAction) GetHotelIds(request *unicaapi.GetHotelIdsRequest) (error, []int64) {

	urlParameters := fmt.Sprintf("?offset=%d&limit=%d&lastUpdateDateTime=%s", request.Offset, request.Limit, request.LastUpdateDateTime)

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ApiUrlv2+"/hotels/gethotelids", m.CreateHttpHeaders())

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	if httpResponse.Err != nil {
		return httpResponse.Err, nil
	}

	var response *unicaapi.GetHotelIdsResponse

	fmt.Println("httpResponse.ResponseBody", string(httpResponse.ResponseBody))
	err := json.Unmarshal(httpResponse.ResponseBody, &response)

	if err != nil {
		return err, nil
	}

	return nil, response.UnicaIds
}

func (m *UnicaApiClientAction) GetNewHotels(request *unicaapi.GeneralHotelsRequest) (error, *unicaapi.GeneralHotelsResponse) {

	urlParameters := fmt.Sprintf("?offset=%d&limit=%d&lastUpdateDateTime=%s", request.Offset, request.Limit, request.LastUpdateDateTime)

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ApiUrlv1+"/hotels/new", m.CreateHttpHeaders())

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	if httpResponse.Err != nil {
		return httpResponse.Err, nil
	}

	var response *unicaapi.GeneralHotelsResponse

	//fmt.Println("httpResponse.ResponseBody ", m.Settings.ApiUrlv1+"/hotels/new ", urlParameters, string(httpResponse.ResponseBody))
	err := json.Unmarshal(httpResponse.ResponseBody, &response)

	if err != nil {

		fmt.Println("GetNewHotels response ", urlParameters, string(httpResponse.ResponseBody))

		return err, nil
	}

	return nil, response
}

func (m *UnicaApiClientAction) GetUpdatedHotels(request *unicaapi.GeneralHotelsRequest) (error, *unicaapi.GeneralHotelsResponse) {

	urlParameters := fmt.Sprintf("?offset=%d&limit=%d&lastUpdateDateTime=%s", request.Offset, request.Limit, request.LastUpdateDateTime)

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ApiUrlv1+"/hotels/updated", m.CreateHttpHeaders())

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	if httpResponse.Err != nil {
		return httpResponse.Err, nil
	}

	var response *unicaapi.GeneralHotelsResponse

	//fmt.Println("httpResponse.ResponseBody", string(httpResponse.ResponseBody))
	err := json.Unmarshal(httpResponse.ResponseBody, &response)

	if err != nil {

		fmt.Println("GetUpdatedHotels response ", urlParameters, string(httpResponse.ResponseBody))

		return err, nil
	}

	return nil, response
}

func (m *UnicaApiClientAction) GetDeletedHotels(request *unicaapi.GeneralHotelsRequest) (error, *unicaapi.GeneralHotelsResponse) {

	urlParameters := fmt.Sprintf("?offset=%d&limit=%d&lastUpdateDateTime=%s", request.Offset, request.Limit, request.LastUpdateDateTime)

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ApiUrlv1+"/hotels/deleted", m.CreateHttpHeaders())

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	if httpResponse.Err != nil {
		return httpResponse.Err, nil
	}

	var response *unicaapi.GeneralHotelsResponse

	//fmt.Println("httpResponse.ResponseBody", string(httpResponse.ResponseBody))
	err := json.Unmarshal(httpResponse.ResponseBody, &response)

	if err != nil {

		fmt.Println("GetDeletedHotels response ", urlParameters, string(httpResponse.ResponseBody))

		return err, nil
	}

	return nil, response
}

func (m *UnicaApiClientAction) GetHotelContent(request *unicaapi.GetHotelContentRequest) (error, *unicaapi.GetHotelContentResponse) {

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ApiUrlv1+"/hotels/getHotelContent", m.CreateHttpHeaders())

	requestData, _ := json.Marshal(request)
	//fmt.Printf("requestData = %s\n", requestData)

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBody:          requestData,
			RequestBodySpecified: true,
		})

	if httpResponse.Err != nil {
		return httpResponse.Err, nil
	}

	var response *unicaapi.GetHotelContentResponse

	err := json.Unmarshal(httpResponse.ResponseBody, &response)

	if err != nil {
		return err, nil
	}

	return nil, response
}

func (m *UnicaApiClientAction) BookingVerificationTrigger(request *unicaapi.BookingVerificationRequest) (error, *unicaapi.BookingVerificationResponse) {

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.ApiUrlv1+"/contentfiles/verifymappings", m.CreateHttpHeaders())

	requestData, _ := json.Marshal(request)
	//fmt.Printf("requestData = %s\n", requestData)

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBody:          requestData,
			RequestBodySpecified: true,
		})

	if httpResponse.Err != nil {
		return httpResponse.Err, nil
	}

	var response *unicaapi.BookingVerificationResponse

	err := json.Unmarshal(httpResponse.ResponseBody, &response)

	if err != nil {
		return err, nil
	}

	return nil, response
}
