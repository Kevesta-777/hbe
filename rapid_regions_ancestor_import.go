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
	repositoryFactory *repository.RepositoryFactory

	productRemarkAction *action.ProductRemarkAction
)

var GetRegionsURL = "https://test.ean.com/2.3/regions?language=en-US&include=details"
var idList []string

type Property struct {
	PropertyId string      `json:"property_id"`
	CheckIn    CheckInObj  `json:"checkin"`
	CheckOut   CheckOutObj `json:"checkout"`
	Fees       *Fees       `json:"fees"`
	Policies   *Policies   `json:"policies"`
}
type Region struct {
	RegionId       string              `json:"id"`
	RegionType     string              `json:"type"`
	RegionName     string              `json:"name"`
	RegionNameFull string              `json:"name_full"`
	CountryCode    string              `json:"country_code"`
	Coordinates    *Coordinates        `json:"coordinates"`
	Ancestors      []*Ancestor         `json:"ancestors"`
	Descendants    map[string][]string `json:"descendants"`
}
type Coordinates struct {
	CenterLongitude float64          `json:"center_longitude"`
	CenterLatitude  float64          `json:"center_latitude"`
	BoundingPolygon *BoundingPolygon `json:"bounding_polygon"`
}
type BoundingPolygon struct {
	Type        string      `json:"type"`
	Coordinates interface{} `json:"coordinates"`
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
type RegionBulk struct {
	PropertyIDs []string `json:"property_ids"`
}
type Ancestor struct {
	Id   string `json:"id"`
	Type string `json:"type"`
}
type Descendants struct {
	Id []string `json:"id"`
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
	var types = []string{"continent", "country", "province_state", "high_level_region", "multi_city_vicinity", "city", "neighborhood", "airport", "point_of_interest", "train_station", "metro_station", "airport"}
	result := indexOf(str, types) + 1
	fmt.Printf("\n  get region type===%d===%s== \n", result, str)
	return result
}
func handleAncestors(rapidRegion Region) {
	// fmt.Printf("\nancestor length====%d\n", len(rapidRegion.Ancestors))
	for _, ancestor := range rapidRegion.Ancestors {
		rapidAncestorRepo := repositoryFactory.CreateRapidAncestorRepository()
		fmt.Printf("\nRapid Ancestor %s is being saved....\n", ancestor.Id)

		rapidAncestorRepo.Save(&repository.RapidAncestor{
			RegionId:         utils.ConvertStringToInt64(rapidRegion.RegionId),
			AncestorRegionId: utils.ConvertStringToInt64(ancestor.Id),
			AncestorTypeId:   int32(getRegionType(ancestor.Type)),
		})
	}

}
func handleDescendants(rapidRegion Region) {
	rapidDescendantRepo := repositoryFactory.CreateRapidDescendantRepository()
	for _, descendantIdArray := range rapidRegion.Descendants {
		for _, id := range descendantIdArray {
			fmt.Printf("\nRapid descendant is being created!==%s\n", id)
			rapidDescendantRepo.Save(&repository.RapidDescendant{
				RegionId:           utils.ConvertStringToInt64(rapidRegion.RegionId),
				DescendantRegionId: utils.ConvertStringToInt64(id),
			})
		}
	}
}
func regionBulkHandling(regionBulk map[string]Region) {

	rapidRegionRepo := repositoryFactory.CreateRapidRegionRepository()
	for key, _ := range regionBulk {
		res, _ := json.Marshal(regionBulk[key])
		idVal, _ := strconv.Atoi(key)
		resRegion := regionBulk[key]
		regionType := getRegionType(resRegion.RegionType)
		rapidRegionForRead := repositoryFactory.CreateRapidRegionRepository().Get(utils.ConvertStringToInt64(key))
		handleAncestors(resRegion)
		handleDescendants(resRegion)
		if rapidRegionForRead == nil {
			fmt.Printf("\nRegion record being created!\n")
			resultForItem, _ := json.Marshal(regionBulk[key])
			fmt.Printf("\nresult for item=%s\n", resultForItem)
			coordinatesData := resRegion.Coordinates.BoundingPolygon.Coordinates
			byteKey, _ := json.Marshal(coordinatesData)
			rapidRegionRepo.Save(&repository.RapidRegion{
				Id:             int64(idVal),
				RegionTypeId:   int32(regionType),
				RegionName:     resRegion.RegionName,
				RegionNameFull: resRegion.RegionNameFull,
				CountryCode:    resRegion.CountryCode,
				Descriptor:     "",
				CenterLon:      resRegion.Coordinates.CenterLongitude,
				CenterLat:      resRegion.Coordinates.CenterLatitude,
				GeoCoordinates: json.RawMessage(byteKey),
				//GeoCoordinates: json.RawMessage(resultForItem),
			})

		} else {
			fmt.Printf("\nSpec record being updated!\n")
			rapidRegionForRead.RegionTypeId = int32(regionType)
			rapidRegionForRead.RegionNameFull = resRegion.RegionNameFull
			rapidRegionForRead.RegionName = resRegion.RegionName
			rapidRegionForRead.CountryCode = resRegion.CountryCode
			rapidRegionForRead.CenterLon = resRegion.Coordinates.CenterLongitude
			rapidRegionForRead.CenterLat = resRegion.Coordinates.CenterLatitude

			rapidRegionRepo.Save(rapidRegionForRead)
		}

		fmt.Printf("res on reguion bulk[k]=%s", res)
		fmt.Printf("\nregionid==%s\n", key)
	}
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
func GetRegions(levelList []string) {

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
		regionBulk := map[string]Region{}
		error := json.Unmarshal(body, &regionBulk)
		if error == nil {
			regionBulkHandling(regionBulk)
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
