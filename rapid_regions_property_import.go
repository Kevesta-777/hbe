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
)

var (
	repositoryFactory *repository.RepositoryFactory

	productRemarkAction *action.ProductRemarkAction
)

var GetRegionsURL = "https://test.ean.com/2.3/regions?language=en-US&include=property_ids&include=property_ids_expanded"
var idList []string

type RegionBulk struct {
	PropertyIDs         []string `json:"property_ids"`
	PropertyIDsExpanded []string `json:"property_ids_expanded"`
}
type IntegrationHttp struct {
	EndPoint  string
	Headers   map[string]string
	Transport *http.Transport
}

func main() {

	defer Close()
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	Init()
	//ancestor(level) id

	levelList := []string{"10", "11"}

	GetRegions(levelList)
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
func passInterface(v interface{}) {
	b, ok := v.(*[]byte)
	fmt.Println(ok)
	fmt.Println(b)
}
func indexOf(word string, data []string) int {
	for k, v := range data {
		if word == v {
			return k
		}
	}
	return -1
}
func getRegionType(str string) int {
	var types = []string{"continent", "country", "province_state", "high_level_region", "multi_city_vicinity", "city", "neighborhood", "airport", "point_of_interest", "train_station", "metro_station"}
	result := indexOf(str, types) + 1
	fmt.Printf("\n  get region type===%d===%s== \n", result, str)
	return result
}

func GetRegions(levelList []string) {

	rapidPropertyRepo := repositoryFactory.CreateRapidPropertyRepository()
	httpClient := roomresutils.NewIntegrationHttp(GetRegionsURL, CreateHttpHeaders())
	fmt.Printf("\nRequest for property ids==%s\n", GetRegionsURL)
	httpResponse := httpClient.SendRequestWithCompression(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})
	body := httpResponse.ResponseBody

	regionBulk := map[string]RegionBulk{}
	error := json.Unmarshal(body, &regionBulk)

	if error != nil {
		fmt.Printf("\nRegion Bulk Parsing error=%s\n", error.Error())
	} else {
		for key, _ := range regionBulk {
			resRegion := regionBulk[key]
			if len(resRegion.PropertyIDs) > 0 {
				// fmt.Printf("\nRegionId===%s PropertyIDs length===== %d\n", key, len(resRegion.PropertyIDs))
				for _, propertyId := range resRegion.PropertyIDs {
					fmt.Printf("\nProperty ID %s, RegionID %s is being saved\n", propertyId, key)
					rapidPropertyRepo.Save(&repository.RapidProperty{
						RegionId:      utils.ConvertStringToInt64(key),
						MappingTypeId: 1,
						PropertyId:    utils.ConvertStringToInt64(propertyId),
					})
				}
			}
			fmt.Printf("\nlength===%d==\n", len(resRegion.PropertyIDsExpanded))
			if len(resRegion.PropertyIDsExpanded) > 0 {
				for _, propertyIdExpanded := range resRegion.PropertyIDsExpanded {
					fmt.Printf("\nExpanded Property ID %s, RegionID %s is being saved\n", propertyIdExpanded, key)
					rapidPropertyRepo.Save(&repository.RapidProperty{
						RegionId:      utils.ConvertStringToInt64(key),
						MappingTypeId: 2,
						PropertyId:    utils.ConvertStringToInt64(propertyIdExpanded),
					})
				}
			}
		}
	}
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
