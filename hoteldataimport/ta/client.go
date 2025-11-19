package ta

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strings"
	"time"

	"roomres/hoteldataimport/utils"
	//. "github.com/clbanning/mxj"
	"github.com/jinzhu/gorm"
	"golang.org/x/net/html/charset"
)

var TA_BASE_URL string = "http://javatest.teamamericany.com:8080/TADoclit/services/TADoclit"

const ProviderID = 10

const (
	FEED_CITIES   = 1
	FEED_VENDOR   = 2
	FEED_MEALTYPE = 3
	FEED_MEALPLAN = 4
)

type TaClient struct {
	DB       *gorm.DB
	UserName string
	Password string
	CityCode string
	Type     string
}

func InitClient(db *gorm.DB, username string, password string, citycode string, types string) *TaClient {
	return &TaClient{
		DB:       db,
		UserName: username,
		Password: password,
		CityCode: citycode,
		Type:     types,
	}
}

// some utils
func (m *TaClient) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "x-www-form-urlencorded",
		"Accept":       "application/xml",
	}
}

func (m *TaClient) GetCityData(searchRequest TeamListCitiesRequest) (*TeamListCitiesResponse, error) {
	httpClient := utils.NewIntegrationHttp(TA_BASE_URL, m.CreateHttpHeaders())

	searchRequest.UserName = m.UserName
	searchRequest.Password = m.Password

	fullRequestData := TeamAmericaRequest{
		SoapBody: &SoapBody{
			BodyData: searchRequest,
		},
		SoapEnv:    "http://schemas.xmlsoap.org/soap/envelope/",
		Xsd:        "http://www.wso2.org/php/xsd",
		SoapHeader: &SoapHeader{},
	}

	xmlStr, _ := xml.Marshal(fullRequestData)

	fmt.Printf("Request Data = %s\n", xmlStr)

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          []byte(xmlStr),
			Timeout:              time.Duration(10 * time.Second),
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return nil, nil
	}

	fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	var fullResponse *ListCitiesResponse

	decoder := xml.NewDecoder(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&fullResponse)

	if errResponse != nil {
		fmt.Printf("error = %+v, %s\n", errResponse, errResponse)
		return nil, nil
	}

	listCitiesResponse := fullResponse.SoapBody

	return listCitiesResponse, nil
}

func (m *TaClient) GetVendorData(searchRequest TeamListVendorRequest) (*TeamListVendorResponse, error) {
	httpClient := utils.NewIntegrationHttp(TA_BASE_URL, m.CreateHttpHeaders())

	fullRequestData := TeamAmericaRequest{
		SoapBody: &SoapBody{
			BodyData: searchRequest,
		},
		SoapEnv:    "http://schemas.xmlsoap.org/soap/envelope/",
		Xsd:        "http://www.wso2.org/php/xsd",
		SoapHeader: &SoapHeader{},
	}

	xmlStr, _ := xml.Marshal(fullRequestData)

	//fmt.Printf("Request Data = %s\n", xmlStr)

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          []byte(xmlStr),
			Timeout:              time.Duration(10 * time.Second),
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return nil, nil
	}

	//fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	var fullResponse *ListVendorResponse

	decoder := xml.NewDecoder(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&fullResponse)

	if errResponse != nil {
		fmt.Printf("error = %+v, %s\n", errResponse, errResponse)
		return nil, nil
	}

	listVendorResponse := fullResponse.SoapBody

	return listVendorResponse, nil
}

func (m *TaClient) GetMealPlanData(searchRequest TeamListMealPlanRequest) (*TeamListMealPlanResponse, error) {
	httpClient := utils.NewIntegrationHttp(TA_BASE_URL, m.CreateHttpHeaders())

	searchRequest.UserName = m.UserName
	searchRequest.Password = m.Password

	fullRequestData := TeamAmericaRequest{
		SoapBody: &SoapBody{
			BodyData: searchRequest,
		},
		SoapEnv:    "http://schemas.xmlsoap.org/soap/envelope/",
		Xsd:        "http://www.wso2.org/php/xsd",
		SoapHeader: &SoapHeader{},
	}

	xmlStr, _ := xml.Marshal(fullRequestData)

	fmt.Printf("Request Data = %s\n", xmlStr)

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          []byte(xmlStr),
			Timeout:              time.Duration(10 * time.Second),
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return nil, nil
	}

	fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	var fullResponse *ListMealPlanResponse

	decoder := xml.NewDecoder(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&fullResponse)

	if errResponse != nil {
		fmt.Printf("error = %+v, %s\n", errResponse, errResponse)
		return nil, nil
	}

	listMealPlanResponse := fullResponse.SoapBody

	return listMealPlanResponse, nil
}

func (m *TaClient) GetMealTypeData(searchRequest TeamListMealTypeRequest) (*TeamListMealTypeResponse, error) {
	httpClient := utils.NewIntegrationHttp(TA_BASE_URL, m.CreateHttpHeaders())

	searchRequest.UserName = m.UserName
	searchRequest.Password = m.Password

	fullRequestData := TeamAmericaRequest{
		SoapBody: &SoapBody{
			BodyData: searchRequest,
		},
		SoapEnv:    "http://schemas.xmlsoap.org/soap/envelope/",
		Xsd:        "http://www.wso2.org/php/xsd",
		SoapHeader: &SoapHeader{},
	}

	xmlStr, _ := xml.Marshal(fullRequestData)

	fmt.Printf("Request Data = %s\n", xmlStr)

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          []byte(xmlStr),
			Timeout:              time.Duration(10 * time.Second),
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return nil, nil
	}

	fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	var fullResponse *ListMealTypeResponse

	decoder := xml.NewDecoder(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&fullResponse)

	if errResponse != nil {
		fmt.Printf("error = %+v, %s\n", errResponse, errResponse)
		return nil, nil
	}

	listMealTypeResponse := fullResponse.SoapBody

	return listMealTypeResponse, nil
}

func (m *TaClient) GetProductInfoData(searchRequest TeamProductInfoRequest) ([]*ProductInfo, error) {
	httpClient := utils.NewIntegrationHttp(TA_BASE_URL, m.CreateHttpHeaders())

	//searchRequest.UserName = m.UserName
	//searchRequest.Password = m.Password

	fullRequestData := TeamAmericaRequest{
		SoapBody: &SoapBody{
			BodyData: searchRequest,
		},
		SoapEnv:    "http://schemas.xmlsoap.org/soap/envelope/",
		Xsd:        "http://www.wso2.org/php/xsd",
		SoapHeader: &SoapHeader{},
	}

	xmlStr, _ := xml.Marshal(fullRequestData)

	//fmt.Printf("Request Data = %s\n", xmlStr)

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          []byte(xmlStr),
			Timeout:              time.Duration(30 * time.Second),
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return nil, nil
	}

	//fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	var fullResponse *ProductInfoResponse

	decoder := xml.NewDecoder(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&fullResponse)

	if errResponse != nil {
		fmt.Printf("error = %+v, %s\n", errResponse, errResponse)
		return nil, nil
	}

	ProductInfos := fullResponse.ProductInfo

	return ProductInfos, nil
}

func (m *TaClient) SaveCitiesIntoDB(datas []*CityData) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Number of cities : %d\n data %+v\n", len(datas), datas[0])
	for _, item := range datas {
		content, _ := json.Marshal(item)
		id := item.CityCode
		var temp TA_City
		m.DB.Where(&TA_City{Id: id}).Assign(&TA_City{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *TaClient) SaveVendorIntoDB(datas []*VendorData) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Number of vendor : %d\n", len(datas))
	for _, item := range datas {
		content, _ := json.Marshal(item)
		id := item.VendorID
		var temp TA_Vendor
		m.DB.Where(&TA_Vendor{Id: id}).Assign(&TA_Vendor{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *TaClient) SaveMealPlanIntoDB(datas []*MealPlanData) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Number of MealPlan : %d\n data %+v\n", len(datas), datas[0])
	for _, item := range datas {
		content, _ := json.Marshal(item)
		id := item.MealPlanId
		var temp TA_MealPlan
		m.DB.Where(&TA_MealPlan{Id: id}).Assign(&TA_MealPlan{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *TaClient) SaveMealTypeIntoDB(datas []*MealTypeData) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Number of MealType : %d\n data %+v\n", len(datas), datas[0])
	for _, item := range datas {
		content, _ := json.Marshal(item)
		id := item.RoomTypeId
		var temp TA_MealType
		m.DB.Where(&TA_MealType{Id: id}).Assign(&TA_MealType{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *TaClient) SaveHotel(datas []*ProductInfo) error {
	if len(datas) == 0 {
		return nil
	}

	fmt.Printf("Number of Product : %d\n", len(datas))
	content, _ := json.Marshal(datas)
	id := datas[0].TeamVendorID
	var temp TA_Hotel
	m.DB.Where(&TA_Hotel{Id: id}).Assign(&TA_Hotel{
		Id:      id,
		Content: string(content),
	}).FirstOrCreate(&temp)

	return nil
}

func (m *TaClient) ProcessCities() error {
	base := BaseTeamAmericaRequest{
		UserName: m.UserName,
		Password: m.Password,
	}
	searchRequest := TeamListCitiesRequest{
		BaseTeamAmericaRequest: base,
	}

	resp, err := m.GetCityData(searchRequest)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	value := resp.CityResponse.CityDatas
	//save into db
	err = m.SaveCitiesIntoDB(value)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}

func (m *TaClient) ProcessVendor() error {

	start := 0
	limit := 1000
	for true {
		cities := []*TA_City{}
		m.DB.Offset(start).Limit(limit).Find(&cities)

		if len(cities) == 0 {
			break
		}
		start += limit
		fmt.Printf("Number of cities : %d\n", len(cities))
		for _, item := range cities {
			base := BaseTeamAmericaRequest{
				UserName: m.UserName,
				Password: m.Password,
			}
			searchRequest := TeamListVendorRequest{
				BaseTeamAmericaRequest: base,
				CityCode:               item.Id,
				Type:                   "",
			}

			resp, err := m.GetVendorData(searchRequest)

			if err != nil {
				fmt.Println(err.Error())
				return err
			}

			value := resp.VendorResponse.VendorDatas
			//save into db
			err = m.SaveVendorIntoDB(value)
			if err != nil {
				fmt.Printf("Error = %s\n", err)
			}
		}
	}
	return nil
}

func (m *TaClient) ProcessMealType() error {

	base := BaseTeamAmericaRequest{
		UserName: m.UserName,
		Password: m.Password,
	}
	searchRequest := TeamListMealTypeRequest{
		BaseTeamAmericaRequest: base,
	}

	resp, err := m.GetMealTypeData(searchRequest)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	value := resp.MealTypeResponse.MealTypeDatas
	//save into db
	err = m.SaveMealTypeIntoDB(value)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}

func (m *TaClient) ProcessMealplan() error {

	base := BaseTeamAmericaRequest{
		UserName: m.UserName,
		Password: m.Password,
	}
	searchRequest := TeamListMealPlanRequest{
		BaseTeamAmericaRequest: base,
	}

	resp, err := m.GetMealPlanData(searchRequest)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	value := resp.MealPlanResponse.MealPlanDatas
	//save into db
	err = m.SaveMealPlanIntoDB(value)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}

func (m *TaClient) ProcessHotel() error {
	start := 0
	limit := 1000
	for true {
		vendors := []*TA_Vendor{}
		m.DB.Offset(start).Limit(limit).Find(&vendors)

		if len(vendors) == 0 {
			break
		}
		start += limit
		fmt.Printf("Number of vendors : %d\n", len(vendors))
		for _, item := range vendors {
			base := BaseTeamAmericaRequest{
				UserName: m.UserName,
				Password: m.Password,
			}
			searchRequest := TeamProductInfoRequest{
				BaseTeamAmericaRequest: base,
				VendorID:               item.Id,
			}

			productInfos, err := m.GetProductInfoData(searchRequest)

			if err != nil {
				fmt.Println(err.Error())
				return err
			}

			err = m.SaveHotel(productInfos)
			if err != nil {
				fmt.Printf("Error = %s\n", err)
			}
		}
	}

	return nil
}
