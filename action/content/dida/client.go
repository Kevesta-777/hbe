package dida

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"roomres/model/dida"
	"roomres/repository"
	"roomres/rrcontext"
	roomresutils "roomres/utils"
)

type DidaClientAction struct {
	Context                        *rrcontext.Context
	HotelProviderContentRepository repository.IHotelProviderContentRepository
	Settings                       *dida.Settings
}

func NewDidaClientAction(context *rrcontext.Context) *DidaClientAction {

	settingsJson := context.Profiles[1].GetVariableValueOrEmpty(repository.DidaSettingsEnum)

	var settings *dida.Settings

	err := json.Unmarshal([]byte(settingsJson), &settings)

	if err != nil {
		fmt.Println("NewDidaClientAction Settings Error", err)
	}

	return &DidaClientAction{
		Context:                        context,
		HotelProviderContentRepository: context.RepositoryFactory.CreateHotelProviderContentRepository(),
		Settings:                       settings,
	}
}

func (m *DidaClientAction) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "application/json",
	}
}

func (m *DidaClientAction) GetContentUrl(request *dida.Request) (err error, url string) {

	request.Header = &dida.Header{
		ClientID:   m.Settings.ClientID,
		LicenseKey: m.Settings.LicenseKey,
	}

	request.IsGetUrlOnly = true

	httpClient := roomresutils.NewIntegrationHttp(m.Settings.StaticInformationEndPoint, m.CreateHttpHeaders())

	requestData, err := json.Marshal(request)

	httpResponse, errResponseA := httpClient.Send(requestData)

	//fmt.Println("url --->", string(httpResponse))

	if errResponseA != nil {
		return errResponseA, ""
	}

	var response dida.Response

	errResponse := json.Unmarshal(
		httpResponse,
		&response)

	if errResponse != nil {
		return errResponse, ""
	}

	return nil, response.Url
}

func (m *DidaClientAction) DownloadContentFile(url, fileName string) (err error) {

	method := "GET"

	client := &http.Client{}
	req, err := http.NewRequest(method, url, nil)

	if err != nil {
		return err
	}

	res, err := client.Do(req)

	defer res.Body.Close()

	file, err := os.Create(fileName)
	if err != nil {
		fmt.Printf("error creating file %s \n", err)
		return err
	}

	defer file.Close()

	buffReader := bufio.NewReader(res.Body)

	buffReader.WriteTo(file)

	return nil
}

func (m *DidaClientAction) DeleteContentFile(fileName string) {
	err := os.Remove(fileName)
	if err != nil {
		fmt.Printf("Error deleting file %s: %v\n", fileName, err)
	}
}
