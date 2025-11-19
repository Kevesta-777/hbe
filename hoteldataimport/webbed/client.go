package webbed

import (
	"encoding/json"
	"encoding/xml"
	"fmt"

	"github.com/jinzhu/gorm"
	"roomres/hoteldataimport/utils"
)

var WEBBED_BASE_URL string = "http://search.fitruums.com/1/PostGet/NonStaticXMLAPI.asmx/"

const ProviderID = 11

const (
	PATH_DESTINATIONS = "GetDestinations"
	PATH_TRANSFERS    = "GetTransferTypes"
	PATH_RESORTS      = "GetResorts"
	PATH_MEALS        = "GetMeals"
	PATH_HOTELS       = "GetStaticHotelsAndRooms"
)

type WebBedClient struct {
	DB       *gorm.DB
	UserName string
	Password string
}

func InitClient(db *gorm.DB, username string, password string) *WebBedClient {
	return &WebBedClient{
		DB:       db,
		UserName: username,
		Password: password,
	}
}

func (m *WebBedClient) ProcessDestinations() error {
	content := m.GetFeedData(PATH_DESTINATIONS, "&destinationCode=&sortBy=Destination&sortOrder=Ascending&exactDestinationMatch=0")

	fmt.Printf("content=%s\n", content)

	var destinations DestinationResponse
	err := xml.Unmarshal(content, &destinations)

	//save into db
	err = m.SaveDestinationsIntoDB(destinations.Destinations)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}

func (m *WebBedClient) ProcessMeals() error {
	content := m.GetFeedData(PATH_MEALS)

	//fmt.Printf("content=%s\n", content)

	var mealResponse MealResponse
	err := xml.Unmarshal(content, &mealResponse)

	//save into db
	err = m.SaveMealsIntoDB(mealResponse.Meals)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}
func (m *WebBedClient) ProcessTransfers() error {
	content := m.GetFeedData(PATH_TRANSFERS, "&transferTypeCode=")

	//fmt.Printf("content=%s\n", content)

	var transferResponse TransferResponse
	err := xml.Unmarshal(content, &transferResponse)

	//save into db
	err = m.SaveTransfersIntoDB(transferResponse.TransferTypes)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}
func (m *WebBedClient) ProcessResorts() error {
	//destinations := []*WebBed_Destination{}
	//m.DB.Find(&destinations)

	content := m.GetFeedData(PATH_RESORTS, "&destinationCode=&destinationID=&sortBy=Resort&sortOrder=Ascending&exactDestinationMatch=0")

	var resortResponse ResortResponse
	err := xml.Unmarshal(content, &resortResponse)

	//save into db
	err = m.SaveResortsIntoDB(resortResponse.Resorts)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}

	return err
}

func (m *WebBedClient) ProcessHotels() error {
	destinations := []*WebBed_Destination{}
	m.DB.Find(&destinations)

	for _, dest := range destinations {
		content := m.GetFeedData(PATH_HOTELS, "&destination="+dest.Id+"&hotelIDs=&resortIDs=&accommodationTypes=&sortBy=&sortOrder=&exactDestinationMatch=")

		fmt.Printf("content=%s\n", content)

		var hotelResponse HotelResponse
		err := xml.Unmarshal(content, &hotelResponse)

		//save into db
		err = m.SaveHotelsIntoDB(hotelResponse.Hotels)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
		}
	}

	return nil
}

func (m *WebBedClient) SaveDestinationsIntoDB(datas []*Destination) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of destinations : %d\n", len(datas))
	for _, item := range datas {
		content, _ := json.Marshal(item)
		var temp WebBed_Destination
		m.DB.Where(&WebBed_Destination{Id: item.Id}).Assign(&WebBed_Destination{
			Id:      item.Id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *WebBedClient) SaveMealsIntoDB(datas []*MealType) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of meals : %d\n", len(datas))
	for _, item := range datas {
		content, _ := json.Marshal(item)
		var temp WebBed_Meal
		m.DB.Where(&WebBed_Meal{Id: item.Id}).Assign(&WebBed_Meal{
			Id:      item.Id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *WebBedClient) SaveTransfersIntoDB(datas []*TransferType) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of transfer type : %d\n", len(datas))
	for _, item := range datas {
		content, _ := json.Marshal(item)

		var temp WebBed_Transfer
		m.DB.Where(&WebBed_Transfer{Id: item.Id}).Assign(&WebBed_Transfer{
			Id:      item.Id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *WebBedClient) SaveResortsIntoDB(datas []*Resort) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of resorts : %d\n", len(datas))
	for _, item := range datas {
		content, _ := json.Marshal(item)
		var temp WebBed_Resort
		m.DB.Where(&WebBed_Resort{Id: item.Id}).Assign(&WebBed_Resort{
			Id:      item.Id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *WebBedClient) SaveHotelsIntoDB(datas []*Hotel) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of hotels : %d\n", len(datas))
	for _, item := range datas {
		content, _ := json.Marshal(item)
		var temp WebBed_Hotel
		m.DB.Where(&WebBed_Hotel{Id: item.Id}).Assign(&WebBed_Hotel{
			Id:      item.Id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *WebBedClient) GetFeedData(feedPath string, additional ...string) []byte {
	full_url := WEBBED_BASE_URL + feedPath

	httpClient := utils.NewIntegrationHttp(full_url, m.CreateHttpHeaders())

	urlParameters := fmt.Sprintf("?userName=%s&password=%s&language=en",
		m.UserName,
		m.Password,
	)
	if len(additional) > 0 {
		for _, addition := range additional {
			urlParameters += addition
		}
	}

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	return httpResponse.ResponseBody
}

// some utils
func (m *WebBedClient) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}
}
func ConvertFloat64ToString(s float64) string {
	return fmt.Sprintf("%f", s)
}
