package gta

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/clbanning/mxj"
	"github.com/jinzhu/gorm"
	"golang.org/x/net/html/charset"
	"roomres/hoteldataimport/utils"
)

var GTA_BASE_URL string = "https://interface.demo.gta-travel.com/wbsapi/RequestListenerServlet"

const ProviderID = 2

const (
	PATH_ITEM     = "Response.ResponseDetails.SearchItemInformationResponse.ItemDetails.ItemDetail"
	PATH_CURRENCY = "Response.ResponseDetails.SearchCurrencyResponse.CurrencyDetails.Currency"
	PATH_COUNTRY  = "Response.ResponseDetails.SearchCountryResponse.CountryDetails.Country"
	PATH_CITY     = "Response.ResponseDetails.SearchCityResponse.CityDetails.City"
	PATH_AREA     = "Response.ResponseDetails.SearchAreaResponse.AreaDetails.Area"
)

type GtaClient struct {
	DB       *gorm.DB
	Client   string
	Email    string
	Password string
	LangCode string
}

func InitClient(db *gorm.DB, client string, email string, password string, langCode string) *GtaClient {
	return &GtaClient{
		DB:       db,
		Client:   client,
		Email:    email,
		Password: password,
		LangCode: langCode,
	}
}

// some utils
func (m *GtaClient) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type":     "text/xml; charset=UTF-8",
		"Content-Encoding": "UTF-8",
	}
}

func (m *GtaClient) ProcessCurrencies() error {

	searchRequest := CurrencyRequest{
		RequestDetail: &SearchCurrencyRequest{},
	}

	searchRequest.Source = &Source{
		RequestorId: &RequestorId{
			Client:       m.Client,
			EmailAddress: m.Email,
			Password:     m.Password,
		},
		RequestorPreferences: &RequestorPreferences{
			Language:    m.LangCode,
			RequestMode: "SYNCHRONOUS",
		},
	}

	content, err := m.GetFeed(&searchRequest)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	//fmt.Printf("Response = %s\n", content)

	mxj.XmlCharsetReader = charset.NewReaderLabel
	mv, err := mxj.NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	values, err := mv.ValuesForPath(PATH_CURRENCY)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	//save into db
	err = m.SaveCurrenciesIntoDB(values)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}

func (m *GtaClient) ProcessCountries() error {

	searchRequest := CountryRequest{
		RequestDetail: &SearchCountryRequest{},
	}

	searchRequest.Source = &Source{
		RequestorId: &RequestorId{
			Client:       m.Client,
			EmailAddress: m.Email,
			Password:     m.Password,
		},
		RequestorPreferences: &RequestorPreferences{
			Language:    m.LangCode,
			RequestMode: "SYNCHRONOUS",
		},
	}

	content, err := m.GetFeed(&searchRequest)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	//fmt.Printf("Response = %s\n", content)

	mxj.XmlCharsetReader = charset.NewReaderLabel
	mv, err := mxj.NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	values, err := mv.ValuesForPath(PATH_COUNTRY)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	//save into db
	err = m.SaveCountriesIntoDB(values)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}

func (m *GtaClient) ProcessCities(limit int) error {
	countries, err := m.GetCountries()
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	fmt.Printf("Total cities = %d\n", len(countries))

	if limit == 0 {
		m.SendCitySearchRequests(countries)
	} else {
		interval := 1000 * 3600 / limit
		for i := 0; i < len(countries); i++ {
			go m.ProcessCity(countries[i].Id)
			time.Sleep(time.Duration(interval) * time.Millisecond)
		}
	}

	return nil
}

func (m *GtaClient) ProcessCity(countryCode string) error {

	searchRequest := CityRequest{
		RequestDetail: &SearchCityRequest{
			CountryCode: countryCode,
		},
	}

	searchRequest.Source = &Source{
		RequestorId: &RequestorId{
			Client:       m.Client,
			EmailAddress: m.Email,
			Password:     m.Password,
		},
		RequestorPreferences: &RequestorPreferences{
			Language:    m.LangCode,
			RequestMode: "SYNCHRONOUS",
		},
	}

	content, err := m.GetFeed(&searchRequest)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	//fmt.Printf("Response = %s\n", content)

	mxj.XmlCharsetReader = charset.NewReaderLabel
	mv, err := mxj.NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	values, err := mv.ValuesForPath(PATH_CITY)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	//save into db
	err = m.SaveCitiesIntoDB(values)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}

func (m *GtaClient) ProcessAreas() error {
	searchRequest := AreaRequest{
		RequestDetail: &SearchAreaRequest{},
	}

	searchRequest.Source = &Source{
		RequestorId: &RequestorId{
			Client:       m.Client,
			EmailAddress: m.Email,
			Password:     m.Password,
		},
		RequestorPreferences: &RequestorPreferences{
			Language:    m.LangCode,
			RequestMode: "SYNCHRONOUS",
		},
	}

	content, err := m.GetFeed(&searchRequest)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	//fmt.Printf("Response = %s\n", content)

	mxj.XmlCharsetReader = charset.NewReaderLabel
	mv, err := mxj.NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	values, err := mv.ValuesForPath(PATH_AREA)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	//save into db
	err = m.SaveAreasIntoDB(values)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}

func (m *GtaClient) ProcessHotels(limit int) error {
	areas, err := m.GetAreas()
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	fmt.Printf("Total areas = %d\n", len(areas))

	if limit == 0 {
		m.SendHotelSearchRequests(areas)
	} else {
		interval := 1000 * 3600 / limit
		for i := 0; i < len(areas); i++ {
			go m.ProcessHotel(areas[i].Id)
			time.Sleep(time.Duration(interval) * time.Millisecond)
		}
	}

	return nil
}

func (m *GtaClient) ProcessHotel(areaCode string) error {

	searchRequest := HotelRequest{
		RequestDetail: &SearchItemInformationRequest{
			ItemType: "hotel",
			ItemDestination: &ItemDestination{
				DestinationType: "area",
				DestinationCode: areaCode,
			},
		},
	}

	searchRequest.Source = &Source{
		RequestorId: &RequestorId{
			Client:       m.Client,
			EmailAddress: m.Email,
			Password:     m.Password,
		},
		RequestorPreferences: &RequestorPreferences{
			Language:    m.LangCode,
			RequestMode: "SYNCHRONOUS",
		},
	}

	content, err := m.GetFeed(&searchRequest)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	//fmt.Printf("Response = %s\n", content)

	mxj.XmlCharsetReader = charset.NewReaderLabel
	mv, err := mxj.NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	values, err := mv.ValuesForPath(PATH_ITEM)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	//save into db
	err = m.SaveHotelsIntoDB(values)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}

func (m *GtaClient) GetFeed(searchRequest interface{}) ([]byte, error) {
	serializer := utils.NewSerializer(true)
	httpClient := utils.NewIntegrationHttp(GTA_BASE_URL, m.CreateHttpHeaders())

	requestData, _ := serializer.Serialize(searchRequest)
	//fmt.Printf("Request = %s\n", requestData)
	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          []byte(requestData),
			Timeout:              time.Duration(30 * time.Second),
		})

	requestData = nil

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return nil, nil
	}

	return httpResponse.ResponseBody, nil
}

func (m *GtaClient) SaveCountriesIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of countries : %d\n", len(datas))
	for _, item := range datas {
		contentB, _ := json.Marshal(item)
		content := string(contentB)
		id := item.(map[string]interface{})["-Code"].(string)
		content = strings.Replace(content, "-Code", "Code", -1)
		content = strings.Replace(content, "#text", "Name", -1)
		fmt.Printf("Country : %s\n", content)

		var gtaCountry Gta_Country
		m.DB.Where(&Gta_Country{Id: id}).Assign(&Gta_Country{
			Id:      id,
			Content: content,
		}).FirstOrCreate(&gtaCountry)
	}

	return nil
}

func (m *GtaClient) SaveCurrenciesIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of currencies : %d\n", len(datas))
	for _, item := range datas {
		contentB, _ := json.Marshal(item)
		content := string(contentB)
		id := item.(map[string]interface{})["-Code"].(string)
		content = strings.Replace(content, "-Code", "Code", -1)
		content = strings.Replace(content, "#text", "Name", -1)
		fmt.Printf("Currency : %s\n", content)

		var gtaCurrency Gta_Currency
		m.DB.Where(&Gta_Currency{Id: id}).Assign(&Gta_Currency{
			Id:      id,
			Content: content,
		}).FirstOrCreate(&gtaCurrency)
	}

	return nil
}

func (m *GtaClient) SaveAreasIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of areas : %d\n", len(datas))
	for _, item := range datas {
		contentB, _ := json.Marshal(item)
		content := string(contentB)
		id := item.(map[string]interface{})["-Code"].(string)
		content = strings.Replace(content, "-Code", "Code", -1)
		content = strings.Replace(content, "#text", "Name", -1)
		fmt.Printf("Area : %s\n", content)

		var gtaArea Gta_Area
		m.DB.Where(&Gta_Area{Id: id}).Assign(&Gta_Area{
			Id:      id,
			Content: content,
		}).FirstOrCreate(&gtaArea)
	}

	return nil
}

func (m *GtaClient) SaveCitiesIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of cities : %d\n", len(datas))
	for _, item := range datas {
		contentB, _ := json.Marshal(item)
		content := string(contentB)
		id := item.(map[string]interface{})["-Code"].(string)
		content = strings.Replace(content, "-Code", "Code", -1)
		content = strings.Replace(content, "#text", "Name", -1)
		fmt.Printf("City : %s\n", content)

		var gtaCity Gta_City
		m.DB.Where(&Gta_City{Id: id}).Assign(&Gta_City{
			Id:      id,
			Content: content,
		}).FirstOrCreate(&gtaCity)
	}

	return nil
}

func (m *GtaClient) SaveHotelsIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of hotels : %d\n", len(datas))
	for _, item := range datas {
		contentB, _ := json.Marshal(item)
		content := string(contentB)
		//fmt.Printf("content=%s\n", content)
		itemCode := item.(map[string]interface{})["Item"].(map[string]interface{})["-Code"].(string)
		cityCode := item.(map[string]interface{})["City"].(map[string]interface{})["-Code"].(string)
		id := cityCode + ";" + itemCode
		content = strings.Replace(content, "-Code", "Code", -1)
		content = strings.Replace(content, "#text", "Value", -1)
		content = strings.Replace(content, "-Type", "Type", -1)
		content = strings.Replace(content, "-Id", "Id", -1)
		content = strings.Replace(content, "-RoomCount", "RoomCount", -1)
		content = strings.Replace(content, "-Height", "Height", -1)
		content = strings.Replace(content, "-Width", "Width", -1)
		//fmt.Printf("Hotel : %s\n", content)

		var gtaHotel Gta_Hotel
		m.DB.Where(&Gta_Hotel{Id: id}).Assign(&Gta_Hotel{
			Id:      id,
			Content: content,
		}).FirstOrCreate(&gtaHotel)
	}

	return nil
}

func (m *GtaClient) GetAreas() ([]*Gta_Area, error) {
	areas := []*Gta_Area{}
	m.DB.Find(&areas)

	return areas, nil
}

func (m *GtaClient) GetCities() ([]*Gta_City, error) {
	cities := []*Gta_City{}
	m.DB.Find(&cities)

	return cities, nil
}

func (m *GtaClient) GetCountries() ([]*Gta_Country, error) {
	countries := []*Gta_Country{}
	m.DB.Find(&countries)

	return countries, nil
}

func (m *GtaClient) SendCitySearchRequests(countries []*Gta_Country) error {

	//var requestChannel chan *AvailabilityResponse = make(chan *AvailabilityResponse)
	closableChannel := utils.NewClosableChannel()

	var responses []*ProcessResponse

	var i int = 0
	var maxBatches int = 5 //parallel maximum threads

	for i < maxBatches {
		go m.ProcessCityRequestChannel(closableChannel, countries[i].Id, i)
		i++
	}

	for len(responses) < len(countries) {

		exit := false

		select {
		case response := <-closableChannel.Channel:
			responses = append(responses, response.(*ProcessResponse))
		case <-time.After(time.Second * 20):
			exit = true
			closableChannel.Close()
			break
		}

		if exit {
			break
		}

		if i < len(countries) {
			go m.ProcessCityRequestChannel(closableChannel, countries[i].Id, i)
			i++
		}
	}

	return nil
}

func (m *GtaClient) SendHotelSearchRequests(areas []*Gta_Area) error {

	//var requestChannel chan *AvailabilityResponse = make(chan *AvailabilityResponse)
	closableChannel := utils.NewClosableChannel()

	var responses []*ProcessResponse

	var i int = 0
	var maxBatches int = 5 //parallel maximum threads

	for i < maxBatches {
		go m.ProcessHotelRequestChannel(closableChannel, areas[i].Id, i)
		i++
	}

	for len(responses) < len(areas) {

		exit := false

		select {
		case response := <-closableChannel.Channel:
			responses = append(responses, response.(*ProcessResponse))
		case <-time.After(time.Second * 20):
			exit = true
			closableChannel.Close()
			break
		}

		if exit {
			break
		}

		if i < len(areas) {
			go m.ProcessHotelRequestChannel(closableChannel, areas[i].Id, i)
			i++
		}
	}

	return nil
}

func (m *GtaClient) ProcessHotelRequestChannel(closableChannel *utils.ClosableChannel, areaCode string, idx int) {
	fmt.Printf("Processing #%d\n", idx)
	err := m.ProcessHotel(areaCode)

	closableChannel.Execute(func(channel chan interface{}) {
		if err != nil {
			channel <- &ProcessResponse{
				Result: err.Error(),
			}
		} else {
			channel <- &ProcessResponse{
				Result: "Success",
			}
		}
	})
}

func (m *GtaClient) ProcessCityRequestChannel(closableChannel *utils.ClosableChannel, countryCode string, idx int) {
	fmt.Printf("Processing #%d\n", idx)
	err := m.ProcessCity(countryCode)

	closableChannel.Execute(func(channel chan interface{}) {
		if err != nil {
			channel <- &ProcessResponse{
				Result: err.Error(),
			}
		} else {
			channel <- &ProcessResponse{
				Result: "Success",
			}
		}
	})
}
