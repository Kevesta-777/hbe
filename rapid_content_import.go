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
	"roomres/utils"
	roomresutils "roomres/utils"
	"strconv"
	"time"

	"github.com/joho/godotenv"
	"github.com/tomnomnom/linkheader"
)

var (
	repositoryFactory   *repository.RepositoryFactory
	productRemarkAction *action.ProductRemarkAction
)

var GetPropertyContentURL = "https://test.ean.com/2.3/properties/content"
var GetRegionsURL = "https://test.ean.com/2.3/regions?language=en-US&include=property_ids"
var idList []string

type PropertyBulk struct {
	PropertyIDs []string `json:"property_ids"`
}

type Region struct {
	Descendants map[string][]string `json:"descendants"`
}
type Property struct {
	PropertyId      string                           `json:"property_id"`
	Name            string                           `json:"name"`
	Phone           string                           `json:"phone"`
	Fax             string                           `json:"fax"`
	Rank            string                           `json:"rank"`
	MultiUnit       bool                             `json:"multi_unit"`
	Policies        *Policies                        `json:"policies"`
	Address         json.RawMessage                  `json:"address"`
	Ratings         json.RawMessage                  `json:"ratings"`
	Location        json.RawMessage                  `json:"location"`
	BusinessModel   json.RawMessage                  `json:"business_model"`
	CheckIn         json.RawMessage                  `json:"checkin"`
	CheckOut        json.RawMessage                  `json:"checkout"`
	Fees            json.RawMessage                  `json:"fees"`
	OnSitePayments  json.RawMessage                  `json:"onsite_payments"`
	Rooms           json.RawMessage                  `json:"rooms"`
	Rates           json.RawMessage                  `json:"rates"`
	Dates           json.RawMessage                  `json:"dates"`
	Descriptions    json.RawMessage                  `json:"descriptions"`
	Airports        json.RawMessage                  `json:"airports"`
	Themes          json.RawMessage                  `json:"themes"`
	Statistics      json.RawMessage                  `json:"statistics"`
	Chain           json.RawMessage                  `json:"chain"`
	Brand           json.RawMessage                  `json:"brand"`
	SpokenLanguages json.RawMessage                  `json:"spoken_languages"`
	Amenities       map[string]*Amenity              `json:"amenities"`
	Attributes      map[string]map[string]*Attribute `json:"attributes"`
}
type Amenity struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}
type Attribute struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}
type Address struct {
	Line1       string `json:"line_1"`
	City        string `json:"city"`
	PostalCode  string `json:"postal_code"`
	CountryCode string `json:"country_code"`
	Obfuscated  bool   `json:"obfuscated"`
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

func getNextPageUrl(rawStr string) string {
	nextUrl := ""
	links := linkheader.Parse(rawStr)
	for _, link := range links {
		// fmt.Printf("URL: %s; Rel: %s\n", link.URL, link.Rel)
		nextUrl = link.URL
	}
	return nextUrl

}
func propertyBulkHandling(propertyBulk map[string]PropertyBulk) {

	// rapidRegionRepo := repositoryFactory.CreateRapidRegionRepository()
	for key, _ := range propertyBulk {
		resRegion := propertyBulk[key]
		if len(resRegion.PropertyIDs) > 0 {
			fmt.Println("\n-----resRegion[k]------\n", resRegion.PropertyIDs)
			SetContents(resRegion.PropertyIDs)
		}

	}
}

func handleAddress(property Property) {
	fmt.Println("property-----", property)
	//rapidPropertyAddressRepo := repositoryFactory.CreateRapidPropertyAddressRepository()
	//rapidPropertyAddressForRead := rapidPropertyAddressRepo.Get(utils.ConvertStringToInt64(property.PropertyId))
	// address := property.Address
	// if rapidPropertyAddressForRead == nil {
	// 	rapidPropertyAddressRepo.Save(&repository.RapidPropertyAddress{
	// 		PropertyId:  utils.ConvertStringToInt64(property.PropertyId),
	// 		Line1:       address.Line1,
	// 		City:        address.City,
	// 		PostalCode:  address.PostalCode,
	// 		CountryCode: address.CountryCode,
	// 		Obfuscated:  address.Obfuscated,
	// 	})
	// } else {
	// 	rapidPropertyAddressForRead.Line1 = address.Line1
	// 	rapidPropertyAddressForRead.City = address.City
	// 	rapidPropertyAddressForRead.PostalCode = address.PostalCode
	// 	rapidPropertyAddressForRead.Obfuscated = address.Obfuscated
	// 	rapidPropertyAddressRepo.Save(rapidPropertyAddressForRead)
	// }
}
func handleAmenities(property Property) {
	fmt.Println("property-----", property)
	rapidPropertyAmenityRepo := repositoryFactory.CreateRapidPropertyAmenityRepository()
	amenities := property.Amenities
	for _, amenity := range amenities {
		rapidPropertyAmenityForRead := rapidPropertyAmenityRepo.Get(int64(amenity.Id))
		if rapidPropertyAmenityForRead == nil {
			rapidPropertyAmenityRepo.Save(&repository.RapidPropertyAmenity{
				PropertyId: utils.ConvertStringToInt64(property.PropertyId),
				AmenityId:  int64(amenity.Id),
				Name:       amenity.Name,
			})
		} else {
			rapidPropertyAmenityForRead.Name = amenity.Name
			rapidPropertyAmenityRepo.Save(rapidPropertyAmenityForRead)
		}
	}

}
func handleAttributes(property Property) {
	fmt.Println("property-----", property)
	rapidPropertyAttributeRepo := repositoryFactory.CreateRapidPropertyAttributeRepository()
	for attributeGroupKey, attributeGroup := range property.Attributes {
		fmt.Println("property====key===", attributeGroupKey)
		for attributeKey, attribute := range attributeGroup {
			fmt.Println("attributeKey====key===", attributeKey)
			rapidPropertyAttributeForRead := rapidPropertyAttributeRepo.Get(int64(attribute.Id))
			if rapidPropertyAttributeForRead == nil {
				rapidPropertyAttributeRepo.Save(&repository.RapidPropertyAttribute{
					PropertyId: utils.ConvertStringToInt64(property.PropertyId),
					Id:         utils.ConvertStringToInt64(attributeKey),
					Name:       attribute.Name,
					Kind:       attributeGroupKey,
				})
			} else {
				rapidPropertyAttributeForRead.Name = attribute.Name
				rapidPropertyAttributeForRead.Kind = attributeGroupKey
				rapidPropertyAttributeRepo.Save(rapidPropertyAttributeForRead)
			}
		}
	}

}
func SetContents(hotelIds []string) {

	rapidPropertyContentRepo := repositoryFactory.CreateRapidPropertyContentRepository()

	for _, hotelId := range hotelIds {
		idVal, _ := strconv.Atoi(hotelId)
		urlParameters := fmt.Sprintf("?language=%s&property_id=%s", "en-US", hotelId)
		httpClient := roomresutils.NewIntegrationHttp(GetPropertyContentURL, CreateHttpHeaders())
		httpResponse := httpClient.SendRequestWithCompression(
			&roomresutils.IntegrationHttpRequest{
				Method:        "GET",
				UrlParameters: urlParameters,
			})
		body := httpResponse.ResponseBody
		p := map[string]Property{}
		error := json.Unmarshal(body, &p)
		if error != nil {

		}
		res, _ := json.Marshal(p[hotelId])
		fmt.Printf("\n\nHotelID ==.%s\n", hotelId)
		fmt.Printf("\nSaving Data....%s\n", res)

		rapidPropertyContentForRead := repositoryFactory.CreateRapidPropertyContentRepository().Get(utils.ConvertStringToInt64(hotelId))
		if rapidPropertyContentForRead == nil {
			fmt.Printf("\n%d : Spec record being created!\n", idVal)
			rapidPropertyContentRepo.Save(&repository.RapidPropertyContent{
				Id:              utils.ConvertStringToInt64(hotelId),
				Name:            p[hotelId].Name,
				Phone:           p[hotelId].Phone,
				Fax:             p[hotelId].Fax,
				Rank:            p[hotelId].Rank,
				MultiUnit:       p[hotelId].MultiUnit,
				Address:         p[hotelId].Address,
				Ratings:         p[hotelId].Ratings,
				Location:        p[hotelId].Location,
				BusinessModel:   p[hotelId].BusinessModel,
				CheckIn:         p[hotelId].CheckIn,
				CheckOut:        p[hotelId].CheckOut,
				Fees:            p[hotelId].Fees,
				OnSitePayments:  p[hotelId].OnSitePayments,
				Rooms:           p[hotelId].Rooms,
				Rates:           p[hotelId].Rates,
				Dates:           p[hotelId].Dates,
				Descriptions:    p[hotelId].Descriptions,
				Airports:        p[hotelId].Airports,
				Themes:          p[hotelId].Themes,
				Statistics:      p[hotelId].Statistics,
				Chain:           p[hotelId].Chain,
				Brand:           p[hotelId].Brand,
				SpokenLanguages: p[hotelId].SpokenLanguages,
			})

		} else {
			fmt.Printf("\n%d : Spec record being updated!\n", idVal)
			rapidPropertyContentForRead.Name = p[hotelId].Name
			rapidPropertyContentForRead.Phone = p[hotelId].Phone
			rapidPropertyContentForRead.Fax = p[hotelId].Fax
			rapidPropertyContentForRead.MultiUnit = p[hotelId].MultiUnit
			rapidPropertyContentForRead.Address = p[hotelId].Address
			rapidPropertyContentForRead.Ratings = p[hotelId].Ratings
			rapidPropertyContentForRead.Location = p[hotelId].Location
			rapidPropertyContentForRead.BusinessModel = p[hotelId].BusinessModel
			rapidPropertyContentForRead.CheckIn = p[hotelId].CheckIn
			rapidPropertyContentForRead.CheckOut = p[hotelId].CheckOut
			rapidPropertyContentForRead.Fees = p[hotelId].Fees
			rapidPropertyContentForRead.OnSitePayments = p[hotelId].OnSitePayments
			rapidPropertyContentForRead.Rooms = p[hotelId].Rooms
			rapidPropertyContentForRead.Rates = p[hotelId].Rates

			rapidPropertyContentForRead.Dates = p[hotelId].Dates
			rapidPropertyContentForRead.Descriptions = p[hotelId].Descriptions
			rapidPropertyContentForRead.Airports = p[hotelId].Airports
			rapidPropertyContentForRead.Themes = p[hotelId].Themes
			rapidPropertyContentForRead.Statistics = p[hotelId].Statistics
			rapidPropertyContentForRead.Chain = p[hotelId].Chain
			rapidPropertyContentForRead.Brand = p[hotelId].Brand
			rapidPropertyContentForRead.SpokenLanguages = p[hotelId].SpokenLanguages

			rapidPropertyContentRepo.Save(rapidPropertyContentForRead)
		}
		handleAmenities(p[hotelId])
		handleAttributes(p[hotelId])
	}

}
func GetPages() {

	nextUrl := GetRegionsURL
	for {
		fmt.Printf("\n\nNext Page is started.......\n\n")
		httpClient := roomresutils.NewIntegrationHttp(nextUrl, CreateHttpHeaders())
		fmt.Printf("\nRequest for property ids==%s\n", GetRegionsURL)
		httpResponse := httpClient.SendRequestWithCompression(
			&roomresutils.IntegrationHttpRequest{
				Method:        "GET",
				UrlParameters: "",
			})
		body := httpResponse.ResponseBody
		propertyBulk := map[string]PropertyBulk{}
		error := json.Unmarshal(body, &propertyBulk)
		if error == nil {
			propertyBulkHandling(propertyBulk)
		} else {
			fmt.Printf("\nRegion Bulk Parsing error=%s\n", error.Error())
		}
		nextUrl = ""
		if httpResponse.Response != nil && httpResponse.Response.Header != nil && httpResponse.Response.Header["Link"] != nil && len(httpResponse.Response.Header["Link"]) > 0 {
			nextUrl = getNextPageUrl(httpResponse.Response.Header["Link"][0])
		}
		if nextUrl == "" {
			break
		}
	}

}

func main() {

	defer Close()
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	Init()
	GetPages()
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
