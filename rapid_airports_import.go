package main

import (
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"roomres/action"
	"roomres/repository"
	roomresutils "roomres/utils"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

var (
	repositoryFactory *repository.RepositoryFactory

	productRemarkAction *action.ProductRemarkAction
)

var GetAirportsURL = "https://test.ean.com/2.3/airports?language=en-US&include=details"
var idList []string

type Property struct {
}
type Policies struct {
	KnowBeforeYouGo string `json:"know_before_you_go"`
}
type Fees struct {
	Mandatory string `json:"mandatory"`
	Optional  string `json:"optional"`
}
type CheckInObj struct {
	BeginTime           string `json:"begin_time"`
	EndTime             string `json:"end_time"`
	Hour24              string `json:"24_hour"`
	Instructions        string `json:"instructions"`
	SpecialInstructions string `json:"special_instructions"`
	MinAge              string `json:"min_age"`
}
type CheckOutObj struct {
	Time string `json:"time`
}

type IntegrationHttp struct {
	EndPoint  string
	Headers   map[string]string
	Transport *http.Transport
}
type IntegrationHttpRequest struct {
	Method               string
	UrlParameters        string
	BodyParameters       map[string]string
	RequestBody          []byte
	RequestBodySpecified bool
	Timeout              time.Duration
}
type AirportBulk struct {
}
type Airport struct {
	IataAirportCode  string            `json:"iata_airport_code"`
	Name             string            `json:"name"`
	NameFull         string            `json:"name_full"`
	CountryCode      string            `json:"country_code"`
	Coordinates      *Coordinates      `json:"coordinates"`
	AssociatedRegion *AssociatedRegion `json:"associated_region"`
}
type AssociatedRegion struct {
	Id       string `json:"id"`
	Type     string `json:"city"`
	Name     string `json:"name"`
	NameFull string `json:"name_full"`
}
type Coordinates struct {
	CenterLongitude float64 `json:"center_longitude"`
	CenterLatitude  float64 `json:"center_latitude"`
}

func main() {

	defer Close()
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	Init()

	GetAirports()
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}
}

func Init() {

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

	return
}
func getRegionType(str string) int {
	var types = []string{"continent", "country", "province_state", "high_level_region", "multi_city_vicinity", "city", "neighborhood", "airport", "point_of_interest", "train_station", "metro_station", "airport"}
	result := indexOf(str, types) + 1
	fmt.Printf("\n  get region type===%d===%s== \n", result, str)
	return result

}
func indexOf(word string, data []string) int {
	for k, v := range data {
		if word == v {
			return k
		}
	}
	return -1
}
func GetAirports() {
	rapidRegionRepo := repositoryFactory.CreateRapidRegionRepository()
	httpClient := roomresutils.NewIntegrationHttp(GetAirportsURL, CreateHttpHeaders())
	fmt.Printf("\nRequest for property ids==%s\n", GetAirportsURL)
	httpResponse := httpClient.SendRequestWithCompression(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})
	body := httpResponse.ResponseBody

	airportBulk := map[string]Airport{}
	error := json.Unmarshal(body, &airportBulk)
	if error != nil {
		fmt.Printf("\nProperty Bulk Parsing error=%s\n", error.Error())
	} else {
		for key, _ := range airportBulk {
			fmt.Printf("\nAirport name is = %s \n", airportBulk[key].Name, airportBulk[key])
			fmt.Printf("\nAirport iata code is = %s \n", airportBulk[key].IataAirportCode)
			airport := airportBulk[key]
			type GeoData struct {
				Point string
			}
			temp := GeoData{}
			byteKey, _ := json.Marshal(temp)
			rapidRegionRepo.Save(&repository.RapidRegion{
				//Id:             int64(idVal),
				RegionTypeId:    int32(getRegionType("airport")),
				RegionName:      airport.Name,
				RegionNameFull:  airport.NameFull,
				CountryCode:     airport.CountryCode,
				Descriptor:      "",
				CenterLon:       airport.Coordinates.CenterLongitude,
				CenterLat:       airport.Coordinates.CenterLatitude,
				GeoCoordinates:  json.RawMessage(byteKey),
				IataAirportCode: airport.IataAirportCode,
			})

		}
	}
	fmt.Printf("\nAll property ids[totalnumber:%d]\n", len(idList))

}

func NewIntegrationHttp(endPoint string, headers map[string]string) *IntegrationHttp {
	return &IntegrationHttp{EndPoint: endPoint, Headers: headers}
}

func CreateHttpHeaders() map[string]string {

	Api_Key := "5sd023tt9vgotd64dj6qp18gf"
	Shared_Secret := "e1u00i4g8f3cj"
	timestamp := time.Now().Unix()
	hash := sha512.New()
	io.WriteString(hash, Api_Key+Shared_Secret+strconv.FormatInt(timestamp, 10))
	authHeaderValue := "EAN APIKey=" + Api_Key + ",Signature=" + hex.EncodeToString(hash.Sum(nil)) + ",timestamp=" + strconv.FormatInt(timestamp, 10)

	return map[string]string{
		"Content-Type": "application/json",
		"Accept":       "application/json",
		// "Accept-Encoding":     "gzip",
		"Authorization":       authHeaderValue,
		"Customer-Ip":         "1.1.1.1",
		"Customer-Session-Id": "test",
		"User-Agent":          "test user agent",
	}
}
func check(e error) {
	if e != nil {
		panic(e)
	}
}
