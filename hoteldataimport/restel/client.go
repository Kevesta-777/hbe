package restel

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strings"
	"time"

	"github.com/clbanning/mxj"
	"github.com/jinzhu/gorm"
	"golang.org/x/net/html/charset"
	"roomres/hoteldataimport/utils"
)

var RESTEL_BASE_URL string = "http://xml.hotelresb2b.com/xml/listen_xml.jsp"

const ProviderID = 12

const (
	FEED_CITIES   = 1
	FEED_VENDOR   = 2
	FEED_MEALTYPE = 3
	FEED_MEALPLAN = 4
)

const (
	PATH_COUNTRIES      = "respuesta.parametros.paises.pais"
	PATH_PROVINCES      = "respuesta.parametros.provincias.provincia"
	PATH_HOTELDIRECTORY = "respuesta.parametros.hoteles.hotel"
)

type RestelClient struct {
	DB           *gorm.DB
	UserName     string
	UserPassword string
	Client       string
	AccessCode   string
	UserCode     string
	BaseRestel   *BaseRestelRequest
}

func InitClient(db *gorm.DB, username string, password string, client string, accesscode string, usercode string) *RestelClient {
	return &RestelClient{
		DB:           db,
		UserName:     username,
		UserPassword: password,
		Client:       client,
		AccessCode:   accesscode,
		UserCode:     usercode,
	}
}

// some utils
func (m *RestelClient) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}
}

func (m *RestelClient) CreateHttpBodyParameters() map[string]string {
	return map[string]string{
		"clausu":    m.UserPassword,
		"codigousu": m.UserName,
		"afiliacio": m.Client,
		"secacc":    m.AccessCode,
		"codusu":    m.UserCode,
	}
}

func (m *RestelClient) GetHotelCode(searchRequest *RestelHotelCodeRequest) (*HotelCodeResponse, error) {
	serializer := utils.NewSerializer(true)
	httpClient := utils.NewIntegrationHttp(RESTEL_BASE_URL, m.CreateHttpHeaders())

	requestData, _ := serializer.Serialize(searchRequest)

	fmt.Printf("requestData = %s\n", requestData)

	bodyParameters := m.CreateHttpBodyParameters()
	bodyParameters["xml"] = string(requestData)

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			//RequestBody:          requestData,
			BodyParameters: bodyParameters,
		})

	requestData = nil

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return nil, nil
	}

	fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	var hotelCodeResponse *HotelCodeResponse

	decoder := xml.NewDecoder(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&hotelCodeResponse)

	if errResponse != nil {
		fmt.Printf("error = %+v, %s\n", errResponse, errResponse)
		return nil, nil
	}

	return hotelCodeResponse, nil
}

func (m *RestelClient) GetHotelInfo(searchRequest *RestelHotelInfoRequest) (*HotelInfoResponse, error) {
	serializer := utils.NewSerializer(true)
	httpClient := utils.NewIntegrationHttp(RESTEL_BASE_URL, m.CreateHttpHeaders())

	requestData, _ := serializer.Serialize(searchRequest)

	//fmt.Printf("requestData = %s\n", requestData)

	bodyParameters := m.CreateHttpBodyParameters()
	bodyParameters["xml"] = string(requestData)

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			//RequestBody:          requestData,
			BodyParameters: bodyParameters,
		})

	requestData = nil

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return nil, nil
	}

	//fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	var hotelInfoResponse *HotelInfoResponse

	decoder := xml.NewDecoder(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&hotelInfoResponse)

	if errResponse != nil {
		fmt.Printf("error = %+v, %s\n", errResponse, errResponse)
		return nil, nil
	}

	return hotelInfoResponse, nil
}

func (m *RestelClient) GetRoomType(searchRequest *RestelRoomTypeRequest) (*RoomTypeResponse, error) {
	serializer := utils.NewSerializer(true)
	httpClient := utils.NewIntegrationHttp(RESTEL_BASE_URL, m.CreateHttpHeaders())

	requestData, _ := serializer.Serialize(searchRequest)

	//fmt.Printf("requestData = %s\n", requestData)

	bodyParameters := m.CreateHttpBodyParameters()
	bodyParameters["xml"] = string(requestData)

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			//RequestBody:          requestData,
			BodyParameters: bodyParameters,
		})

	requestData = nil

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return nil, nil
	}

	//fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	var hotelInfoResponse *RoomTypeResponse

	decoder := xml.NewDecoder(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&hotelInfoResponse)

	if errResponse != nil {
		fmt.Printf("error = %+v, %s\n", errResponse, errResponse)
		return nil, nil
	}

	return hotelInfoResponse, nil
}

func (m *RestelClient) SaveHotelCodeIntoDB(datas []*HotelCodeDetail) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Number of hotelcodes : %d\n data %+v\n", len(datas), datas[0])
	for _, item := range datas {
		content, _ := json.Marshal(item)
		id := item.Code
		var temp Restel_HotelCode
		m.DB.Where(&Restel_HotelCode{Id: id}).Assign(&Restel_HotelCode{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *RestelClient) SaveHotelInfoIntoDB(data []*Hotel) error {
	if data == nil {
		return nil
	}

	content, _ := json.Marshal(data[0])
	//fmt.Printf("hotelinfo data : %s\n", content)

	id := data[0].HotelCode
	var hotelData Restel_HotelInfo
	m.DB.Where(&Restel_HotelInfo{Id: id}).Assign(&Restel_HotelInfo{
		Id:      id,
		Content: string(content),
	}).FirstOrCreate(&hotelData)

	return nil
}

func (m *RestelClient) SaveRoomTypeIntoDB(hotelCode string, data []*RoomType) error {
	if data == nil {
		return nil
	}

	content, _ := json.Marshal(data)
	//fmt.Printf("hotelinfo data : %s\n", content)

	id := hotelCode
	var hotelData Restel_HotelInfo
	m.DB.Where(&Restel_HotelInfo{Id: id}).Assign(&Restel_HotelInfo{
		Id:       id,
		RoomType: string(content),
	}).FirstOrCreate(&hotelData)

	return nil
}

func (m *RestelClient) GetHotelCodeList() ([]*HotelCodeDetail, error) {
	base := &BaseRestelRequest{
		ServiceNumber: "27",
	}
	searchRequest := RestelHotelCodeRequest{
		BaseRestelRequest: base,
		RestelHotelCodeRequestDetail: &RestelHotelCodeRequestDetail{
			Province:    "ESBCN",
			Affiliation: "HA",
			HighDate:    "",
			Low:         "0",
		},
	}

	resp, err := m.GetHotelCode(&searchRequest)

	if err != nil {
		fmt.Println(err.Error())
		return nil, err
	}

	value := resp.HotelCodeDetail

	return value, nil
}

func (m *RestelClient) ProcessHotelCode() error {
	provinces, err := m.GetProvinces()
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	for _, province := range provinces {
		base := &BaseRestelRequest{
			ServiceNumber: "27",
			RequestDesc:   "Listado de los códigos de hoteles",
			AgencyName:    "HOTEL Test",
		}
		searchRequest := RestelHotelCodeRequest{
			BaseRestelRequest: base,
			RestelHotelCodeRequestDetail: &RestelHotelCodeRequestDetail{
				Province: province.Id,
			},
		}

		resp, err := m.GetHotelCode(&searchRequest)

		if err != nil {
			fmt.Println(err.Error())
			return err
		}

		value := resp.HotelCodeDetail
		//save into db
		err = m.SaveHotelCodeIntoDB(value)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
		}
	}

	return nil
}

func (m *RestelClient) ProcessHotelInfo() error {
	start := 0
	limit := 1000
	for true {
		hotelCodeList, _ := m.GetHotelCodes(start, limit)
		if len(hotelCodeList) == 0 {
			break
		}
		start += limit
		fmt.Printf("Number of hotelcodes : %d\n", len(hotelCodeList))
		for _, item := range hotelCodeList {
			searchRequest := &RestelHotelInfoRequest{
				ServiceNumber: "15",
				RestelHotelInfoRequestDetail: &RestelHotelInfoRequestDetail{
					HotelCode: item.Id,
					LangCode:  2,
				},
			}
			resp, err := m.GetHotelInfo(searchRequest)
			if err != nil {
				fmt.Println(err.Error())
				return err
			}
			value := resp.HotelInfoDetail
			//fmt.Printf("value=%+v\n", value)
			//save into db
			err = m.SaveHotelInfoIntoDB(value)
			if err != nil {
				fmt.Printf("Error = %s\n", err)
			}
		}
	}

	return nil
}

func (m *RestelClient) ProcessRoomType() error {
	start := 0
	limit := 1000
	for true {
		hotelCodeList, _ := m.GetHotelCodes(start, limit)
		if len(hotelCodeList) == 0 {
			break
		}
		start += limit
		fmt.Printf("Number of hotelcodes : %d\n", len(hotelCodeList))
		for _, item := range hotelCodeList {
			searchRequest := &RestelRoomTypeRequest{
				ServiceNumber: "23",
				RestelRoomTypeRequestDetail: &RestelRoomTypeRequestDetail{
					HotelCode: item.Id,
					LangCode:  2,
				},
			}
			resp, err := m.GetRoomType(searchRequest)
			if err != nil {
				fmt.Println(err.Error())
				return err
			}
			value := resp.RoomTypeDetail
			//fmt.Printf("value=%+v\n", value)
			//save into db
			err = m.SaveRoomTypeIntoDB(item.Id, value)
			if err != nil {
				fmt.Printf("Error = %s\n", err)
			}
		}
	}

	return nil
}

func (m *RestelClient) ProcessCountries() error {

	searchRequest := CountryRequest{
		RequestDetail: &SimpleRequestDetail{
			Language: 2,
		},
	}

	searchRequest.ServiceNumber = "5"

	content, err := m.GetFeed(&searchRequest)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	mxj.XmlCharsetReader = charset.NewReaderLabel
	mv, err := mxj.NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	values, err := mv.ValuesForPath(PATH_COUNTRIES)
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

func (m *RestelClient) ProcessProvinces() error {

	searchRequest := ProvinceRequest{
		RequestDetail: &SimpleRequestDetail{
			Language: 2,
		},
	}

	searchRequest.ServiceNumber = "6"

	content, err := m.GetFeed(&searchRequest)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	mxj.XmlCharsetReader = charset.NewReaderLabel
	mv, err := mxj.NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	values, err := mv.ValuesForPath(PATH_PROVINCES)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	//save into db
	err = m.SaveProvincesIntoDB(values)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}
func (m *RestelClient) ProcessHotels() error {
	provinces, err := m.GetProvinces()
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	fmt.Printf("Total provinces = %d\n", len(provinces))

	m.SendHotelSearchRequests(provinces)

	return nil
}

func (m *RestelClient) ProcessHotel(provinceCode string) error {
	fmt.Printf("Starting province : %s\n", provinceCode)
	searchRequest := HotelDirectoryRequest{
		RequestDetail: &HotelDerectoryRequestDetail{
			ProvinceCode:   provinceCode,
			AgencyUserCode: "LOVI3",
			Affliation:     "HA",
			Category:       0,
			Radius:         9,
			Language:       2,
		},
	}

	searchRequest.ServiceNumber = "7"

	content, err := m.GetFeed(&searchRequest)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	mxj.XmlCharsetReader = charset.NewReaderLabel
	mv, err := mxj.NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	values, err := mv.ValuesForPath(PATH_HOTELDIRECTORY)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	//save into db
	err = m.SaveHotelsIntoDB(values)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	fmt.Printf("End province : %s\n", provinceCode)
	return err
}

func (m *RestelClient) GetFeed(searchRequest interface{}) ([]byte, error) {
	serializer := utils.NewSerializer(true)
	httpClient := utils.NewIntegrationHttp(RESTEL_BASE_URL, m.CreateHttpHeaders())

	requestData, _ := serializer.Serialize(searchRequest)

	//fmt.Printf("requestData = %s\n", requestData)

	bodyParameters := m.CreateHttpBodyParameters()
	bodyParameters["xml"] = string(requestData)

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			//RequestBody:          requestData,
			BodyParameters: bodyParameters,
		})

	requestData = nil

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return nil, nil
	}

	return httpResponse.ResponseBody, nil
}

func (m *RestelClient) SaveCountriesIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of countries : %d\n", len(datas))
	for _, item := range datas {
		//fmt.Printf("Country : %s\n", item)
		content, _ := json.Marshal(item)
		id := item.(map[string]interface{})["codigo_pais"].(string)
		var temp Restel_Country
		m.DB.Where(&Restel_Country{Id: id}).Assign(&Restel_Country{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *RestelClient) SaveProvincesIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of provinces : %d\n", len(datas))
	for _, item := range datas {
		//fmt.Printf("Country : %s\n", item)
		content, _ := json.Marshal(item)
		id := item.(map[string]interface{})["codigo_provincia"].(string)
		var temp Restel_Province
		m.DB.Where(&Restel_Province{Id: id}).Assign(&Restel_Province{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}
func (m *RestelClient) SaveHotelsIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of hotels : %d\n", len(datas))
	for _, item := range datas {
		//fmt.Printf("Country : %s\n", item)
		content, _ := json.Marshal(item)
		id := item.(map[string]interface{})["codigo"].(string)
		var temp Restel_Hotel
		m.DB.Where(&Restel_Hotel{Id: id}).Assign(&Restel_Hotel{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *RestelClient) GetProvinces() ([]*Restel_Province, error) {
	provinces := []*Restel_Province{}
	m.DB.Find(&provinces)

	return provinces, nil
}

func (m *RestelClient) GetHotelCodes(offset int, limit int) ([]*Restel_HotelCode, error) {
	hotelCodes := []*Restel_HotelCode{}
	m.DB.Offset(offset).Limit(limit).Find(&hotelCodes)

	return hotelCodes, nil
}

func (m *RestelClient) SendHotelSearchRequests(provinces []*Restel_Province) error {

	//var requestChannel chan *AvailabilityResponse = make(chan *AvailabilityResponse)
	closableChannel := utils.NewClosableChannel()

	var responses []*ProcessResponse

	var i int = 0
	var maxBatches int = 5 //parallel maximum threads

	for i < maxBatches {
		go m.ProcessHotelRequestChannel(closableChannel, provinces[i].Id, i)
		i++
	}

	for len(responses) < len(provinces) {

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

		if i < len(provinces) {
			go m.ProcessHotelRequestChannel(closableChannel, provinces[i].Id, i)
			i++
		}
	}

	return nil
}

func (m *RestelClient) ProcessHotelRequestChannel(closableChannel *utils.ClosableChannel, provinceCode string, idx int) {
	fmt.Printf("Processing #%d\n", idx)
	err := m.ProcessHotel(provinceCode)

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
