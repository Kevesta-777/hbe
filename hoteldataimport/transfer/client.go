package transfer

import (
	"encoding/json"
	"fmt"

	"github.com/jinzhu/gorm"
	"roomres/hoteldataimport/utils"
)

var TRANSFER_URL_DESTINATION string = "https://connect.htxstaging.com/products/getalldestinations"

const ProviderID = 3

type TransferClient struct {
	DB       *gorm.DB
	ApiKey   string
	AgentRef string
}

func InitClient(db *gorm.DB, apiKey string, agentRef string) *TransferClient {
	return &TransferClient{
		DB:       db,
		ApiKey:   apiKey,
		AgentRef: agentRef,
	}
}

func (m *TransferClient) ProcessDestinations() error {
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
	fmt.Printf("ProcessDestinations = %d\n", len(respData.Destinations))

	return nil
}

//Destinations
func (m *TransferClient) GetDestinations() (*Destinations, error) {
	httpClient := utils.NewIntegrationHttp(TRANSFER_URL_DESTINATION, m.CreateHttpHeaders())

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})
	var searchResponse *Destinations

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &searchResponse)

	if errResponse != nil {
		fmt.Println(errResponse.Error())
		return nil, errResponse
	}

	return searchResponse, nil
}

func (m *TransferClient) SaveDestinationsIntoDB(data *Destinations) error {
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

			var temp Transfer_Destination
			m.DB.Where(&Transfer_Destination{Name: destinationName, Type: destinationType, Code: destinationCode, TypeCode: destinationTypeCode}).Assign(&Transfer_Destination{
				Name:     destinationName,
				Type:     destinationType,
				Code:     destinationCode,
				TypeCode: destinationTypeCode,
				GeoCodes: geoCode,
			}).FirstOrCreate(&temp)
		}
	}

	return nil
}

// some utils
func (m *TransferClient) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "application/json",
		"Accept":       "application/json",
		"API_KEY":      m.ApiKey,
		"AGENT_REF":    m.AgentRef,
	}
}
