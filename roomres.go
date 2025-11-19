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

var GetPropertyContentURL = "https://test.ean.com/2.3/properties/content"
var GetPropertyIdsURL = "https://test.ean.com/2.3/regions?language=en-US&include=property_ids"
var idList []string

type Property struct {
	PropertyId string      `json:"property_id"`
	CheckIn    CheckInObj  `json:"checkin"`
	CheckOut   CheckOutObj `json:"checkout"`
	Fees       *Fees       `json:"fees"`
	Policies   *Policies   `json:"policies"`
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
type PropertyBulk struct {
	PropertyIDs []string `json:"property_ids"`
}

func main() {

	var selectedList []string
	selectedList = []string{"19"}

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()
	GetPropertyIds()
	//SetInstructions(idList)
	SetInstructions(selectedList)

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
func GetPropertyIds() {

	httpClient := roomresutils.NewIntegrationHttp(GetPropertyIdsURL, CreateHttpHeaders())
	fmt.Printf("\nRequest for property ids==%s\n", GetPropertyIdsURL)
	httpResponse := httpClient.SendRequestWithCompression(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})
	body := httpResponse.ResponseBody

	propertyBulk := map[string]PropertyBulk{}
	error := json.Unmarshal(body, &propertyBulk)
	if error != nil {
		fmt.Printf("\nProperty Bulk Parsing error=%s\n", error.Error())
	} else {
		for key, _ := range propertyBulk {
			idList = append(idList, propertyBulk[key].PropertyIDs...)
		}

	}
	fmt.Printf("\nGot all property ids[totalnumber:%d]\n", len(idList))

}
func SetInstructions(hotelIds []string) {

	rapidSpecific := repositoryFactory.CreateRapidHotelSpecificRepository()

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
		fmt.Printf("\nSaving Data....%s\n", res)
		checkInInst := generateCheckInInstructionStr(p[hotelId])
		specialInst := generateSpecialInstructionStr(p[hotelId])
		feesText := generateSpecialFeesText(p[hotelId])
		policyText := generatePolicyText(p[hotelId])
		fmt.Printf("\ncheckInInst=====%s\n", checkInInst)
		fmt.Printf("\nspecialInst=====%s\n", specialInst)
		fmt.Printf("\nfeesText=====%s\n", feesText)
		fmt.Printf("\npolicyText=====%s\n", policyText)
		rapidSpecific.Save(&repository.RapidHotelSpecific{
			HotelId:                    int64(idVal),
			CheckInInstructions:        checkInInst,
			SpecialCheckInInstructions: specialInst,
			PoliciesText:               policyText,
			FeesText:                   feesText,
		})

	}

}
func generatePolicyText(property Property) string {

	res := "Know before you go: " + property.Policies.KnowBeforeYouGo + "<br/>"
	return res

}
func generateSpecialFeesText(property Property) string {

	res := ""
	res += "Mandatory: " + property.Fees.Mandatory + "<br/>"
	res += "Optional: " + property.Fees.Optional + "<br/>"
	return res

}
func generateSpecialInstructionStr(property Property) string {

	res := ""

	res += "Mandatory: " + property.Fees.Mandatory + "<br/>"
	res += "Optional: " + property.Fees.Optional + "<br/>"
	res += "Know before you go: " + property.Policies.KnowBeforeYouGo + "<br/>"

	res += property.CheckIn.SpecialInstructions
	return res

}
func generateCheckInInstructionStr(property Property) string {
	res := ""
	if property.CheckIn.Hour24 != "" {
		res = "24-hour check-in <br/>"
	}
	if property.CheckIn.BeginTime != "" && property.CheckIn.EndTime != "" {
		res += "Check In from: " + property.CheckIn.BeginTime + "  Check In till: " + property.CheckIn.EndTime + "<br/>"
	}
	if property.CheckOut.Time != "" {
		res += "Check Out Time: " + property.CheckOut.Time + "<br/>"
	}
	if property.CheckIn.MinAge != "" {
		res += "Minimum Guest age: " + property.CheckIn.MinAge + "<br/>"
	}
	res += property.CheckIn.Instructions
	return res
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
