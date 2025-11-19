package main

import (
	"bytes"
	"compress/gzip"
	"encoding/xml"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"
	"os"
	repository "roomres/repository"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"golang.org/x/net/html/charset"
)

var repositoryFactory *repository.RepositoryFactory

type CarRentalCountryRequest struct {
	XMLName xml.Name `xml:"soap12:Envelope"`
	Xsi     string   `xml:"xmlns:xsi,attr"`
	Xsd     string   `xml:"xmlns:xsd,attr"`
	Soap12  string   `xml:"xmlns:soap12,attr"`

	VehicleCountryRequest *VehicleCountryRequest `xml:"soap12:Body>VehicleCountryRequest"`
}

type CarRentalCountryResponse struct {
	XMLName xml.Name `xml:"Envelope"`

	VehicleCountryResponse *VehicleCountryResponse `xml:"Body>VehicleCountryResponse"`
}

type CarRentalCityRequest struct {
	XMLName xml.Name `xml:"soap12:Envelope"`
	Xsi     string   `xml:"xmlns:xsi,attr"`
	Xsd     string   `xml:"xmlns:xsd,attr"`
	Soap12  string   `xml:"xmlns:soap12,attr"`

	VehicleCityRequest *VehicleCityRequest `xml:"soap12:Body>VehicleCityRequest"`
}

type CarRentalCityResponse struct {
	XMLName xml.Name `xml:"Envelope"`

	VehicleCityResponse *VehicleCityResponse `xml:"Body>VehicleCityResponse"`
}

type CarRentalAirportRequest struct {
	XMLName xml.Name `xml:"soap12:Envelope"`
	Xsi     string   `xml:"xmlns:xsi,attr"`
	Xsd     string   `xml:"xmlns:xsd,attr"`
	Soap12  string   `xml:"xmlns:soap12,attr"`

	VehicleAirportRequest *VehicleAirportRequest `xml:"soap12:Body>VehicleAirportRequest"`
}

type CarRentalAirportResponse struct {
	XMLName xml.Name `xml:"Envelope"`

	VehicleAirportResponse *VehicleAirportResponse `xml:"Body>VehicleAirportResponse"`
}

type VehicleCountryRequest struct {
	Xmlns    string `xml:"xmlns,attr"`
	Language string `xml:"Language"`
}

type VehicleCountryResponse struct {
	Countries *Countries `xml:"Countries"`
}

type VehicleCityRequest struct {
	Xmlns      string `xml:"xmlns,attr"`
	Language   string `xml:"Language"`
	CountryISO string `xml:"CountryISO"`
}

type VehicleCityResponse struct {
	Cities []*City `xml:"Cities>City"`
}

type VehicleAirportRequest struct {
	Xmlns     string `xml:"xmlns,attr"`
	Language  string `xml:"Language"`
	CountryID int    `xml:"CountryID"`
}

type VehicleAirportResponse struct {
	Airports []*Airport `xml:"Airports>Airport"`
}

type Countries struct {
	Country []*Country `xml:"Country"`
}

type Country struct {
	Id   int    `xml:"id,attr"`
	Name string `xml:"Name"`
	ISO  string `xml:"ISO"`
}

type City struct {
	Id        int     `xml:"id,attr"`
	Iata      string  `xml:"iata,attr"`
	Latitude  float64 `xml:"latitude,attr"`
	Longitude float64 `xml:"longitude,attr"`
	Name      string  `xml:"Name"`
	RegionID  int     `xml:"RegionID"`
	StateCode string  `xml:"state-code,attr"`
}

type Airport struct {
	Id        int     `xml:"id,attr"`
	Iata      string  `xml:"iata,attr"`
	Latitude  float64 `xml:"latitude,attr"`
	Longitude float64 `xml:"longitude,attr"`
	StateCode string  `xml:"state-code,attr"`
	Name      string  `xml:"Name"`
	CityID    int     `xml:"CityID"`
}

type IntegrationHttpRequest struct {
	Method               string
	UrlParameters        string
	BodyParameters       map[string]string
	RequestBody          []byte
	RequestBodySpecified bool
	Timeout              time.Duration
}

type IntegrationHttpResponse struct {
	ResponseBody []byte
	Err          error

	Response *http.Response
}

type IntegrationHttp struct {
	EndPoint  string
	Headers   map[string]string
	Transport *http.Transport
}

func NewIntegrationHttp(endPoint string, headers map[string]string) *IntegrationHttp {
	return &IntegrationHttp{EndPoint: endPoint, Headers: headers}
}

func NewIntegrationHttpDetails(endPoint string, headers map[string]string, transport *http.Transport) *IntegrationHttp {
	return &IntegrationHttp{EndPoint: endPoint, Headers: headers, Transport: transport}
}

func (m *IntegrationHttp) CreateClient() *http.Client {

	client := &http.Client{}

	if m.Transport != nil {
		//client.Transport = m.Transport
		return &http.Client{Transport: m.Transport}
	}

	return client
}

func (m *IntegrationHttp) Send(body []byte) ([]byte, error) {

	client := m.CreateClient()

	req, reqErr := http.NewRequest("POST", m.EndPoint, bytes.NewBuffer(body))

	if reqErr != nil {
		return nil, reqErr
	}

	for headerName, headerValue := range m.Headers {
		req.Header.Set(headerName, headerValue)
	}

	resp, err := client.Do(req)

	if err != nil {
		return nil, err
	}

	respData, errResp := ioutil.ReadAll(resp.Body)

	return respData, errResp
}

func GenerateBodyUrl(bodyParams map[string]string) string {

	var bodyUrl bytes.Buffer

	for key, value := range bodyParams {

		if bodyUrl.Len() > 0 {
			bodyUrl.WriteString("&")
		}

		bodyUrl.WriteString(url.QueryEscape(key))
		bodyUrl.WriteString("=")
		bodyUrl.WriteString(url.QueryEscape(value))
	}

	return bodyUrl.String()
}

func (m *IntegrationHttp) SendRequest(request *IntegrationHttpRequest) (response *IntegrationHttpResponse) {
	//fmt.Printf("request.Method, m.EndPOint--------%s,%s", request.Method, m.EndPoint+request.UrlParameters)
	client := m.CreateClient()
	client.Timeout = request.Timeout
	//client := http.Client{Timeout: request.Timeout}

	var req *http.Request
	var reqErr error

	if request.RequestBodySpecified {

		if request.BodyParameters == nil {
			req, reqErr = http.NewRequest(request.Method,
				m.EndPoint+request.UrlParameters, bytes.NewBuffer(request.RequestBody))
		} else {
			req, reqErr = http.NewRequest(request.Method,
				m.EndPoint+request.UrlParameters, bytes.NewBuffer([]byte(GenerateBodyUrl(request.BodyParameters))))
		}

	} else {

		req, reqErr = http.NewRequest(request.Method,
			m.EndPoint+request.UrlParameters, nil)
	}

	if reqErr != nil {
		return &IntegrationHttpResponse{Err: reqErr}
	}

	if m.Headers != nil {
		for headerName, headerValue := range m.Headers {
			req.Header.Set(headerName, headerValue)
		}
	}

	resp, err := client.Do(req)

	if err != nil {
		return &IntegrationHttpResponse{Err: err, Response: resp}
	}

	response = &IntegrationHttpResponse{Response: resp}

	response.ResponseBody, response.Err = ioutil.ReadAll(resp.Body)

	return response

}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	cnnSettings := &repository.RepositoryConnectionSettings{}

	cnnSettings.DatabaseType = os.Getenv("DB_TYPE")
	cnnSettings.Host = os.Getenv("DB_HOST")
	cnnSettings.Port = os.Getenv("DB_PORT")
	cnnSettings.DatabaseName = os.Getenv("DB_DATABASE")
	cnnSettings.UserName = os.Getenv("DB_USERNAME")
	cnnSettings.Password = os.Getenv("DB_PASSWORD")
	if os.Getenv("DB_SSLMODE") != "" {
		cnnSettings.Options = "sslmode=" + os.Getenv("DB_SSLMODE")
	}

	//fmt.Printf("%v", cnnSettings)

	repositoryFactory = repository.NewRepositoryFactory(cnnSettings)
	carrentalLocationRepository := repositoryFactory.CreateCarRentalLocationRepository()

	countries := fetchCountry()
	fmt.Println("countries", len(countries))

	for _, country := range countries {
		/*if strings.ToUpper(country.Name) <= "TV" {
			continue
		}*/
		fmt.Println("country", country.Name)
		cities := fetchCities(country.ISO)
		fmt.Println("cities", country.ISO, len(cities))
		for _, city := range cities {
			carrentalLocationRepository.Save(&repository.CarRentalLocation{
				CountryId:    country.Id,
				CountryCode:  country.ISO,
				CountryName:  country.Name,
				LocationType: "city",
				CityId:       city.Id,
				LocationName: city.Name,
				Latitude:     city.Latitude,
				Longitude:    city.Longitude,
				StateCode:    city.StateCode,
				Iata:         city.Iata,
			})
		}
		airports := fetchAirports(country.Id)
		fmt.Println("airports", country.Id, len(airports))
		for _, airport := range airports {
			carrentalLocationRepository.Save(&repository.CarRentalLocation{
				CountryId:    country.Id,
				CountryCode:  country.ISO,
				CountryName:  country.Name,
				LocationType: "airport",
				CityId:       airport.CityID,
				AirportId:    airport.Id,
				LocationName: airport.Name,
				Latitude:     airport.Latitude,
				Longitude:    airport.Longitude,
				StateCode:    airport.StateCode,
				Iata:         airport.Iata,
			})
		}
	}
}

func fetchCountry() []*Country {

	httpClient := NewIntegrationHttp("https://ota2007a.micronnexus-staging.com/destination.asmx?WSDL", map[string]string{
		"Content-Type":    "text/xml; charset=utf-8",
		"Accept-Encoding": "gzip",
	})

	request := &CarRentalCountryRequest{
		Xsi:    "http://www.w3.org/2001/XMLSchema-instance",
		Xsd:    "http://www.w3.org/2001/XMLSchema",
		Soap12: "http://www.w3.org/2003/05/soap-envelope",
		VehicleCountryRequest: &VehicleCountryRequest{
			Xmlns:    "http://www.opentravel.org/OTA/2003/05",
			Language: "EN",
		},
	}
	xmlStr, _ := xml.Marshal(request)

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          []byte(xmlStr),
		})

	if httpResponse.Err != nil {
		return nil
	}

	var fullResponse *CarRentalCountryResponse

	gzReader, _ := gzip.NewReader(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder := xml.NewDecoder(gzReader)
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&fullResponse)
	if errResponse != nil {
		fmt.Println("error", errResponse)
		return nil
	}

	return fullResponse.VehicleCountryResponse.Countries.Country
}

func fetchCities(countryIso string) []*City {

	httpClient := NewIntegrationHttp("https://ota2007a.micronnexus-staging.com/destination.asmx?WSDL", map[string]string{
		"Content-Type":    "text/xml; charset=utf-8",
		"Accept-Encoding": "gzip",
	})

	request := &CarRentalCityRequest{
		Xsi:    "http://www.w3.org/2001/XMLSchema-instance",
		Xsd:    "http://www.w3.org/2001/XMLSchema",
		Soap12: "http://www.w3.org/2003/05/soap-envelope",
		VehicleCityRequest: &VehicleCityRequest{
			Xmlns:      "http://www.opentravel.org/OTA/2003/05",
			Language:   "EN",
			CountryISO: countryIso,
		},
	}
	xmlStr, _ := xml.Marshal(request)

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          []byte(xmlStr),
		})

	if httpResponse.Err != nil {
		return nil
	}

	var fullResponse *CarRentalCityResponse

	gzReader, _ := gzip.NewReader(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder := xml.NewDecoder(gzReader)
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&fullResponse)
	if errResponse != nil {
		fmt.Println("error", errResponse)
		return nil
	}

	return fullResponse.VehicleCityResponse.Cities
}

func fetchAirports(countryId int) []*Airport {

	httpClient := NewIntegrationHttp("https://ota2007a.micronnexus-staging.com/destination.asmx?WSDL", map[string]string{
		"Content-Type":    "text/xml; charset=utf-8",
		"Accept-Encoding": "gzip",
	})

	request := &CarRentalAirportRequest{
		Xsi:    "http://www.w3.org/2001/XMLSchema-instance",
		Xsd:    "http://www.w3.org/2001/XMLSchema",
		Soap12: "http://www.w3.org/2003/05/soap-envelope",
		VehicleAirportRequest: &VehicleAirportRequest{
			Xmlns:     "http://www.opentravel.org/OTA/2003/05",
			Language:  "EN",
			CountryID: countryId,
		},
	}
	xmlStr, _ := xml.Marshal(request)

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          []byte(xmlStr),
		})

	if httpResponse.Err != nil {
		return nil
	}

	var fullResponse *CarRentalAirportResponse

	gzReader, _ := gzip.NewReader(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder := xml.NewDecoder(gzReader)
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&fullResponse)
	if errResponse != nil {
		fmt.Println("error", errResponse)
		return nil
	}

	return fullResponse.VehicleAirportResponse.Airports
}
