package main

import (
	"crypto/sha512"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"roomres/action"
	"roomres/repository"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

var (
	repositoryFactory *repository.RepositoryFactory

	productRemarkAction *action.ProductRemarkAction
)

var GetAdvisorContentURL = "https://test.ean.com/2.3/properties/tripadvisor"
var GetPropertyIdsURL = "https://test.ean.com/2.3/regions?language=en-US&include=property_ids"
var idList []string

type Advisor struct {
	PropertyId    string `json:"property_id"`
	TripAdvisorId string `json:"tripadvisor_id"`
	Rating        string `json:"rating"`
	Count         int64  `json:"count"`
	Links         *Links `json:"links"`
}
type Links struct {
	RatingImage *RatingImage `json:"rating_image"`
}
type RatingImage struct {
	Method string `json:"method"`
	HRef   string `json:"href"`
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
type PropertyBulk struct {
	PropertyIDs []string `json:"property_ids"`
}

func main() {

	defer Close()
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	Init()
	//ReadSelectedList([]string{"8611"})
	ReadCsvFile("rapid_hotel_id.csv")

}
func ReadSelectedList(list []string) {
	for _, value := range list {
		if _, err := strconv.Atoi(value); err == nil {
			SetAdvisor(value)
		}
	}

}
func ReadCsvFile(filePath string) {
	// Load a csv file.
	f, _ := os.Open(filePath)

	// Create a new reader.
	r := csv.NewReader(f)
	for {
		record, err := r.Read()
		// Stop at EOF.
		if err == io.EOF {
			break
		}
		if err != nil {
			panic(err)
		}
		if len(record) > 0 {
			hotelId := record[0]
			if _, err := strconv.Atoi(hotelId); err == nil {
				SetAdvisor(hotelId)
			}
		}
		fmt.Println(record)
		fmt.Println(len(record))
		for value := range record {
			fmt.Printf("  %v\n", record[value])
		}
	}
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

func SetAdvisor(hotelId string) {

	/*

		rapidSpecific := repositoryFactory.CreateRapidHotelSpecificRepository()

		httpClient := roomresutils.NewIntegrationHttp(GetAdvisorContentURL, CreateHttpHeaders())
		urlParameters := fmt.Sprintf("?property_id=%s", hotelId)
		httpResponse := httpClient.SendRequestWithCompression(
			&roomresutils.IntegrationHttpRequest{
				Method:        "GET",
				UrlParameters: urlParameters,
			})
		body := httpResponse.ResponseBody
		p := map[string]Advisor{}
		error := json.Unmarshal(body, &p)
		if error != nil {

		}
		fmt.Printf("\nhttp response ===%s \n", httpResponse.ResponseBody)
		res, _ := json.Marshal(p[hotelId])
		fmt.Printf("\nSaving Advisor Data....%s\n", res)
		fmt.Println(hotelId)
		rapidHotelSpecificForRead := repositoryFactory.CreateRapidHotelSpecificRepository().Get(utils.ConvertStringToInt64(hotelId))
		_, ok := p[hotelId]
		if ok {
			if rapidHotelSpecificForRead != nil {

				rapidHotelSpecificForRead.TripadvisorId = int(utils.ConvertStringToInt64(p[hotelId].TripAdvisorId))
				rateFloat := utils.ConvertStringToFloat32(p[hotelId].Rating)
				rapidHotelSpecificForRead.Rating = float32(rateFloat)
				rapidHotelSpecificForRead.Counting = int(p[hotelId].Count)
				if p[hotelId].Links != nil && p[hotelId].Links.RatingImage != nil {
					rapidHotelSpecificForRead.RatingImageUrl = p[hotelId].Links.RatingImage.HRef
				}
				readData, _ := json.Marshal(rapidHotelSpecificForRead)
				fmt.Printf("\nRecord is  updated....%s\n", readData)
				rapidSpecific.Save(rapidHotelSpecificForRead)
			} else {
				imgUrl := ""
				if p[hotelId].Links != nil && p[hotelId].Links.RatingImage != nil {
					imgUrl = p[hotelId].Links.RatingImage.HRef
				}
				rateFloat := utils.ConvertStringToFloat32(p[hotelId].Rating)
				rapidSpecific.Save(&repository.RapidHotelSpecific{
					HotelId:        utils.ConvertStringToInt64(hotelId),
					TripadvisorId:  int(utils.ConvertStringToInt64(p[hotelId].TripAdvisorId)),
					Rating:         float32(rateFloat),
					Counting:       int(p[hotelId].Count),
					RatingImageUrl: imgUrl,
				})
				fmt.Printf("\nAdvisor Record is  created for %s\n", hotelId)
			}
		}

	*/

}
func SetAdvisors(hotelIds []string) {

	/*
		rapidSpecific := repositoryFactory.CreateRapidHotelSpecificRepository()

		for _, hotelId := range hotelIds {

			httpClient := roomresutils.NewIntegrationHttp(GetAdvisorContentURL, CreateHttpHeaders())
			urlParameters := fmt.Sprintf("?property_id=%s", hotelId)
			httpResponse := httpClient.SendRequestWithCompression(
				&roomresutils.IntegrationHttpRequest{
					Method:        "GET",
					UrlParameters: urlParameters,
				})
			body := httpResponse.ResponseBody
			p := map[string]Advisor{}
			error := json.Unmarshal(body, &p)
			if error != nil {

			}
			fmt.Printf("\nhttp response ===%s \n", httpResponse.ResponseBody)
			res, _ := json.Marshal(p[hotelId])
			fmt.Printf("\nSaving Advisor Data....%s\n", res)
			rapidHotelSpecificForRead := repositoryFactory.CreateRapidHotelSpecificRepository().Get(utils.ConvertStringToInt64(hotelId))
			rapidHotelSpecificForRead.TripadvisorId = int(utils.ConvertStringToInt64(p[hotelId].TripAdvisorId))

			rateFloat := utils.ConvertStringToFloat32(p[hotelId].Rating)
			rapidHotelSpecificForRead.Rating = float32(rateFloat)
			rapidHotelSpecificForRead.Counting = int(p[hotelId].Count)
			rapidHotelSpecificForRead.RatingImageUrl = p[hotelId].Links.RatingImage.HRef

			readData, _ := json.Marshal(rapidHotelSpecificForRead)

			fmt.Printf("\nRead Record....%s\n", readData)
			rapidSpecific.Save(rapidHotelSpecificForRead)
		}

	*/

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
