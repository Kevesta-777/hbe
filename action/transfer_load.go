package action

import (
	"encoding/json"
	"fmt"
	"roomres/model"
	"roomres/repository"

	utils "roomres/utils"
)

var TRANSFER_URL_DESTINATION string = "https://connect.htxstaging.com/products/getalldestinations" //"https://connect.holidaytaxis.com/products/getalldestinations"

func (m *TransferAction) LoadDestinations() error {
	respData, err := m.GetDestinations()
	if err != nil {
		fmt.Printf("Error = %s\n", err)
		return err
	}
	err = m.SaveDestinationsIntoDB(respData)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
		return err
	}
	m.TransferDestinationRepository.UpdateCountries()
	m.TransferDestinationRepository.UpdateIndexes()
	fmt.Printf("ProcessDestinations = %d\n", len(respData.Destinations))

	return nil
}

//Destinations
func (m *TransferAction) GetDestinations() (*model.TransferDestinations, error) {
	httpClient := utils.NewIntegrationHttp(TRANSFER_URL_DESTINATION, m.CreateHttpHeaders())

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})
	var searchResponse model.TransferDestinations

	fmt.Printf("%s \n", httpResponse.ResponseBody)

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &searchResponse)

	if errResponse != nil {
		fmt.Println(errResponse.Error())
		return nil, errResponse
	}

	return &searchResponse, nil
}

func (m *TransferAction) SaveDestinationsIntoDB(data *model.TransferDestinations) error {
	if data == nil {
		return nil
	}

	fmt.Printf("len of destinations = %d", len(data.Destinations))

	for _, item := range data.Destinations {
		destinationType := item.DestinationType
		destinationName := item.DestinationName

		if destinationType == "Resort" {
			geoCode := ""
			destinationCode := ""
			destinationTypeCode := ""
			for _, subItem := range item.DestinationCodes {
				if subItem.DestinationTypeCode == "GEO" {
					geoCode = subItem.DestinationCode
				} else {
					destinationCode = subItem.DestinationCode
					destinationTypeCode = subItem.DestinationTypeCode
				}
			}

			fmt.Printf("row=%s,%s,%s,%s,%s\n", destinationType, destinationName, geoCode, destinationCode, destinationTypeCode)

			m.TransferDestinationRepository.Save(&repository.TransferDestination{
				Name:     destinationName,
				Type:     destinationType,
				Code:     destinationCode,
				TypeCode: destinationTypeCode,
				GeoCodes: geoCode,
			})
		} else { //Airport
			geoCode := ""
			destinationCode := ""
			destinationTypeCode := ""
			for _, subItem := range item.DestinationCodes {
				destinationCode = subItem.DestinationCode
				destinationTypeCode = subItem.DestinationTypeCode
				fmt.Printf("row=%s,%s,%s,%s,%s\n", destinationType, destinationName, geoCode, destinationCode, destinationTypeCode)

				m.TransferDestinationRepository.Save(&repository.TransferDestination{
					Name:     destinationName,
					Type:     destinationType,
					Code:     destinationCode,
					TypeCode: destinationTypeCode,
					GeoCodes: geoCode,
				})
			}
		}
	}

	return nil
}

// some utils
func (m *TransferAction) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "application/json",
		"Accept":       "application/json",
		"API_KEY":      m.HolidayTaxClient.Settings.ApiKey,
		"AGENT_REF":    m.HolidayTaxClient.Settings.AgentRef,
	}
}
