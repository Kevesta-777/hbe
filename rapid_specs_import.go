package main

import (
	"crypto/sha512"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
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

//var GetPropertyContentURL = "https://test.ean.com/2.3/properties/content"
//var GetPropertyIdsURL = "https://test.ean.com/2.3/regions?language=en-US&include=property_ids"

//var GetPropertyContentURL = "https://api.ean.com/2.3/properties/content"
//var GetPropertyIdsURL = "https://api.ean.com/2.3/regions?language=en-US&include=property_ids"

var GetPropertyContentURL = "https://api.ean.com/v3/properties/content"
var GetPropertyIdsURL = "https://api.ean.com/v3/regions?language=en-US&include=property_ids"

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
	MinAge              int    `json:"min_age"`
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

	defer Close()
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	Init()
	//GetPropertyIds()
	//SetInstructions(idList)
	//SetInstructions([]string{"45379112"})

	ReadCsvFile("rapid_hotel_id.csv")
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
				SetInstructions([]string{hotelId})
			}
		}
		fmt.Println(record)
		fmt.Println(len(record))
		for value := range record {
			fmt.Printf("  %v\n", record[value])
		}
	}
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

	/*

		rapidSpecific := repositoryFactory.CreateRapidHotelSpecificRepository()

		for _, hotelId := range hotelIds {
			idVal, _ := strconv.Atoi(hotelId)
			urlParameters := fmt.Sprintf("?language=%s&property_id=%s&supply_source=expedia", "en-US", hotelId)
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
				fmt.Printf("\n\nError ==.%s\n", error)
				continue
			}
			res, _ := json.Marshal(p[hotelId])
			fmt.Printf("\n\nHotelID ==.%s\n", hotelId)
			fmt.Printf("\nSaving Data....%s\n", res)
			checkInInst := generateCheckInInstructionStr(p[hotelId])
			specialInst := generateSpecialInstructionStr(p[hotelId])
			feesText := generateSpecialFeesText(p[hotelId])
			policyText := generatePolicyText(p[hotelId])
			fmt.Printf("\ncheckInInst=====%s\n", checkInInst)
			fmt.Printf("\nspecialInst=====%s\n", specialInst)
			fmt.Printf("\nfeesText=====%s\n", feesText)
			fmt.Printf("\npolicyText=====%s\n", policyText)
			rapidHotelSpecificForRead := repositoryFactory.CreateRapidHotelSpecificRepository().Get(utils.ConvertStringToInt64(hotelId))
			if rapidHotelSpecificForRead == nil {
				fmt.Printf("\nSpec record being created!\n")
				rapidSpecific.Save(&repository.RapidHotelSpecific{
					HotelId:                    int64(idVal),
					CheckInInstructions:        checkInInst,
					SpecialCheckInInstructions: specialInst,
					PoliciesText:               policyText,
					FeesText:                   feesText,
				})
			} else {
				fmt.Printf("\nSpec record being updated!\n")
				rapidHotelSpecificForRead.HotelId = int64(idVal)
				rapidHotelSpecificForRead.CheckInInstructions = checkInInst
				rapidHotelSpecificForRead.SpecialCheckInInstructions = specialInst
				rapidHotelSpecificForRead.PoliciesText = policyText
				rapidHotelSpecificForRead.FeesText = feesText
				rapidSpecific.Save(rapidHotelSpecificForRead)
			}

		}

	*/

}
func generatePolicyText(property Property) string {

	res := ""
	if property.Policies != nil && property.Policies.KnowBeforeYouGo != "" {
		res = "Know before you go: " + property.Policies.KnowBeforeYouGo + "<br/>"
	}

	return res

}
func generateSpecialFeesText(property Property) string {

	res := ""
	if property.Fees != nil {
		res += "Mandatory: " + property.Fees.Mandatory + "<br/>"
		res += "Optional: " + property.Fees.Optional + "<br/>"
	}
	return res

}
func generateSpecialInstructionStr(property Property) string {

	res := ""
	if property.Fees != nil {
		res += "Mandatory: " + property.Fees.Mandatory + "<br/>"
		res += "Optional: " + property.Fees.Optional + "<br/>"
		if property.Policies != nil && property.Policies.KnowBeforeYouGo != "" {
			res += "Know before you go: " + property.Policies.KnowBeforeYouGo + "<br/>"
		}
		res += property.CheckIn.SpecialInstructions
	}
	return res

}
func generateCheckInInstructionStr(property Property) string {
	res := ""

	if property.CheckIn.Hour24 != "" {
		res = "24-hour check-in <br/>"
	}
	if property.CheckIn.BeginTime != "" && property.CheckIn.EndTime != "" {
		res += "Check In from: " + property.CheckIn.BeginTime + "  Check In till: " + property.CheckIn.EndTime + "<br/><br/>"
	}
	if property.CheckOut.Time != "" {
		res += "Check Out Time: " + property.CheckOut.Time + "<br/><br/>"
	}
	if property.CheckIn.MinAge > 0 {
		res += "Minimum Guest age: " + strconv.Itoa(property.CheckIn.MinAge) + "<br/><br/>"
	}
	// res += "Extra-person charges may apply and vary <br/>"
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
