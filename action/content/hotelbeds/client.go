package hotelbeds

import (
	"encoding/json"
	"fmt"
	"roomres/model/hotelbeds"
	"roomres/repository"
	"roomres/rrcontext"
	roomresutils "roomres/utils"
	"time"
)

type HotelbedsClientAction struct {
	Context *rrcontext.Context

	Settings *hotelbeds.Settings
}

func NewHotelbedsClientAction(context *rrcontext.Context) *HotelbedsClientAction {

	settingsJson := context.Profiles[1].GetVariableValueOrEmpty(repository.HotelBedsSettingsEnum)

	var settings *hotelbeds.Settings

	err := json.Unmarshal([]byte(settingsJson), &settings)

	if err != nil {
		fmt.Println("NewHotelbedsClientAction Settings Error", err)
	}

	return &HotelbedsClientAction{
		Context: context,

		Settings: settings,
	}
}

func (m *HotelbedsClientAction) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "application/json",
		"Accept":       "application/json",
		"Api-Key":      m.Settings.ApiKey,
		"X-Signature":  m.GenerateSignature(m.Settings.ApiKey, m.Settings.SecretKey),
	}
}

func (m *HotelbedsClientAction) GenerateSignature(apiKey, secretKey string) string {

	return roomresutils.GetSHA256Hash(fmt.Sprintf("%s%s%d", apiKey, secretKey, time.Now().Unix()))
}

func (m *HotelbedsClientAction) SendContentRequest(request *hotelbeds.Request) (err error, data []byte) {

	urlParameters := fmt.Sprintf("?fields=all&from=%d&to=%d", request.From, request.To)

	httpClient := roomresutils.NewIntegrationHttp(request.ContentUrl, m.CreateHttpHeaders())

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	return httpResponse.Err, httpResponse.ResponseBody
}

func (m *HotelbedsClientAction) SendSpecificContentRequest(request *hotelbeds.Request) (err error, data []byte) {

	urlParameters := fmt.Sprintf("?fields=all")

	httpClient := roomresutils.NewIntegrationHttp(request.ContentUrl, m.CreateHttpHeaders())

	httpResponse := httpClient.SendRequest(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	return httpResponse.Err, httpResponse.ResponseBody
}