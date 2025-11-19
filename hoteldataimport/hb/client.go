package hb

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/jinzhu/gorm"
	"roomres/hoteldataimport/utils"
)

var HB_URL_HOTELS string = "https://api.hotelbeds.com/hotel-content-api/1.0/hotels"
var HB_URL_COUNTRIES string = "https://api.hotelbeds.com/hotel-content-api/1.0/locations/countries"
var HB_URL_DESTINATIONS string = "https://api.hotelbeds.com/hotel-content-api/1.0/locations/destinations"
var HB_URL_ACCOMMODATIONS string = "https://api.hotelbeds.com/hotel-content-api/1.0//types/accommodations"
var HB_URL_BOARDS string = "https://api.hotelbeds.com/hotel-content-api/1.0//types/boards"
var HB_URL_CATEGORIES string = "https://api.hotelbeds.com/hotel-content-api/1.0//types/categories"
var HB_URL_CHAINS string = "https://api.hotelbeds.com/hotel-content-api/1.0//types/chains"
var HB_URL_CURRENCIES string = "https://api.hotelbeds.com/hotel-content-api/1.0//types/currencies"
var HB_URL_FACILITIES string = "https://api.hotelbeds.com/hotel-content-api/1.0//types/facilities"
var HB_URL_FACILITYGROUPS string = "https://api.hotelbeds.com/hotel-content-api/1.0//types/facilitygroups"
var HB_URL_FACILITYTYPOLOGIES string = "https://api.hotelbeds.com/hotel-content-api/1.0//types/facilitytypologies"
var HB_URL_ISSUES string = "https://api.hotelbeds.com/hotel-content-api/1.0//types/issues"
var HB_URL_LANGUAGES string = "https://api.hotelbeds.com/hotel-content-api/1.0//types/languages"
var HB_URL_PROMOTIONS string = "https://api.hotelbeds.com/hotel-content-api/1.0//types/promotions"
var HB_URL_ROOMS string = "https://api.hotelbeds.com/hotel-content-api/1.0//types/rooms"
var HB_URL_SEGMENTS string = "https://api.hotelbeds.com/hotel-content-api/1.0//types/segments"
var HB_URL_TERMINALS string = "https://api.hotelbeds.com/hotel-content-api/1.0//types/terminals"
var HB_URL_IMAGETYPES string = "https://api.hotelbeds.com/hotel-content-api/1.0//types/imagetypes"
var HB_URL_GROUPCATEGORIES string = "https://api.hotelbeds.com/hotel-content-api/1.0//types/groupcategories"
var HB_URL_RATECOMMENTS string = "https://api.hotelbeds.com/hotel-content-api/1.0//types/ratecomments"
var HB_URL_RATECOMMENTDETAILS string = "https://api.hotelbeds.com/hotel-content-api/1.0//types/ratecommentdetails"

const ProviderID = 3

type HBClient struct {
	DB        *gorm.DB
	ApiKey    string
	SecretKey string
}

func InitClient(db *gorm.DB, apiKey string, secretKey string) *HBClient {
	return &HBClient{
		DB:        db,
		ApiKey:    apiKey,
		SecretKey: secretKey,
	}
}

//Country
func (m *HBClient) GetCountries(from int, to int) (*CountryResponse, error) {
	httpClient := utils.NewIntegrationHttp(HB_URL_COUNTRIES, m.CreateHttpHeaders())

	urlParameters := fmt.Sprintf("?fields=all&language=ENG&from=%d&to=%d",
		from,
		to)

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	var searchResponse *CountryResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &searchResponse)

	if errResponse != nil {
		fmt.Println(errResponse.Error())
		return nil, errResponse
	}

	return searchResponse, nil
}

func (m *HBClient) GetTotalCountryCount() (int, error) {
	httpClient := utils.NewIntegrationHttp(HB_URL_COUNTRIES, m.CreateHttpHeaders())

	urlParameters := fmt.Sprintf("?fields=all&language=ENG&from=%d&to=%d",
		1,
		1)

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	content := httpResponse.ResponseBody
	fmt.Printf("Response: %s\n", content)
	var searchResponse CountryResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &searchResponse)

	if errResponse != nil {
		fmt.Println(errResponse.Error())
		return 0, errResponse
	}

	return searchResponse.Total, nil
}

func (m *HBClient) SaveCountriesIntoDB(data *CountryResponse) error {
	if data == nil {
		return nil
	}

	for _, item := range data.Countries {
		v := item.(map[string]interface{})
		content, _ := json.Marshal(v)
		id := v["code"].(string)
		var temp HB_Country
		m.DB.Where(&HB_Country{Id: id}).Assign(&HB_Country{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

//Hotels
func (m *HBClient) ProcessHotels(searchData *SearchRequest) error {
	fmt.Printf("ProcessHotels Start = %d:%d\n", searchData.From, searchData.To)
	respData, err := m.GetHotels(searchData.From, searchData.To, searchData.LastUpdateTime)

	//fmt.Printf("hotel response  = %v\n", respData)

	if err != nil {
		fmt.Printf("Error = %s\n", err)
		return err
	}
	err = m.SaveHotelsIntoDB(respData)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
		return err
	}
	fmt.Printf("ProcessHotels End = %d:%d\n", searchData.From, searchData.To)

	return nil
}

func (m *HBClient) GetHotels(from int, to int, lastUpdateTime string) (*HotelResponse, error) {
	httpClient := utils.NewIntegrationHttp(HB_URL_HOTELS, m.CreateHttpHeaders())

	urlParameters := fmt.Sprintf("?fields=all&language=ENG&from=%d&to=%d",
		from,
		to)
	if lastUpdateTime != "" {
		urlParameters = urlParameters + "&lastUpdateTime=" + lastUpdateTime
	}

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	var searchResponse *HotelResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &searchResponse)

	if errResponse != nil {
		fmt.Println(errResponse.Error())
		return nil, errResponse
	}

	return searchResponse, nil
}

func (m *HBClient) GetTotalHotelCount(lastUpdateTime string) (int, error) {
	httpClient := utils.NewIntegrationHttp(HB_URL_HOTELS, m.CreateHttpHeaders())

	urlParameters := fmt.Sprintf("?fields=all&language=ENG&from=%d&to=%d",
		1,
		1)

	if lastUpdateTime != "" {
		urlParameters = urlParameters + "&lastUpdateTime=" + lastUpdateTime
	}

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	content := httpResponse.ResponseBody
	fmt.Printf("Response: %s\n", content)
	var searchResponse HotelResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &searchResponse)

	if errResponse != nil {
		fmt.Println(errResponse.Error())
		return 0, errResponse
	}

	return searchResponse.Total, nil
}

func (m *HBClient) SaveHotelsIntoDB(data *HotelResponse) error {
	if data == nil {
		return nil
	}

	for _, item := range data.Hotels {
		v := item.(map[string]interface{})
		content, _ := json.Marshal(v)
		id := v["destinationCode"].(string) + "-" + ConvertIntToString(int(v["code"].(float64)))

		var temp HB_Hotel
		m.DB.Where(&HB_Hotel{Id: id}).Assign(&HB_Hotel{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

//Destinations
func (m *HBClient) GetDestinations(from int, to int) (*DestinationResponse, error) {
	httpClient := utils.NewIntegrationHttp(HB_URL_DESTINATIONS, m.CreateHttpHeaders())

	urlParameters := fmt.Sprintf("?fields=all&language=ENG&from=%d&to=%d",
		from,
		to)

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	//content := httpResponse.ResponseBody
	//fmt.Printf("Response: %s\n", content)

	var searchResponse *DestinationResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &searchResponse)

	if errResponse != nil {
		fmt.Println(errResponse.Error())
		return nil, errResponse
	}

	return searchResponse, nil
}

func (m *HBClient) GetTotalDestinationCount() (int, error) {
	httpClient := utils.NewIntegrationHttp(HB_URL_DESTINATIONS, m.CreateHttpHeaders())

	urlParameters := fmt.Sprintf("?fields=all&language=ENG&from=%d&to=%d",
		1,
		1)

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	var searchResponse DestinationResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &searchResponse)

	if errResponse != nil {
		fmt.Println(errResponse.Error())
		return 0, errResponse
	}

	return searchResponse.Total, nil
}

func (m *HBClient) GetTotalRoomCount() (int, error) {
	httpClient := utils.NewIntegrationHttp(HB_URL_ROOMS, m.CreateHttpHeaders())

	urlParameters := fmt.Sprintf("?fields=all&language=ENG&from=%d&to=%d",
		1,
		1)

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	var searchResponse RoomResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &searchResponse)

	if errResponse != nil {
		fmt.Println(errResponse.Error())
		return 0, errResponse
	}

	return searchResponse.Total, nil
}

//accommodations
func (m *HBClient) GetAccommodations(from int, to int) (*AccommodationResponse, error) {
	httpClient := utils.NewIntegrationHttp(HB_URL_ACCOMMODATIONS, m.CreateHttpHeaders())

	urlParameters := fmt.Sprintf("?fields=all&language=ENG&from=%d&to=%d",
		from,
		to)

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	//content := httpResponse.ResponseBody
	//fmt.Printf("Response: %s\n", content)

	var searchResponse *AccommodationResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &searchResponse)

	if errResponse != nil {
		fmt.Println(errResponse.Error())
		return nil, errResponse
	}

	return searchResponse, nil
}

//facilities
func (m *HBClient) GetFacilities(from int, to int) (*FacilityResponse, error) {
	httpClient := utils.NewIntegrationHttp(HB_URL_FACILITIES, m.CreateHttpHeaders())

	urlParameters := fmt.Sprintf("?fields=all&language=ENG&from=%d&to=%d",
		from,
		to)

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	var searchResponse *FacilityResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &searchResponse)

	if errResponse != nil {
		fmt.Println(errResponse.Error())
		return nil, errResponse
	}

	return searchResponse, nil
}

//facilityGroups
func (m *HBClient) GetFacilityGroups(from int, to int) (*FacilityGroupResponse, error) {
	httpClient := utils.NewIntegrationHttp(HB_URL_FACILITYGROUPS, m.CreateHttpHeaders())

	urlParameters := fmt.Sprintf("?fields=all&language=ENG&from=%d&to=%d",
		from,
		to)

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	var searchResponse *FacilityGroupResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &searchResponse)

	if errResponse != nil {
		fmt.Println(errResponse.Error())
		return nil, errResponse
	}

	return searchResponse, nil
}

//facilityGroups
func (m *HBClient) GetFacilityTypologies(from int, to int) (*FacilityTypologyResponse, error) {
	httpClient := utils.NewIntegrationHttp(HB_URL_FACILITYTYPOLOGIES, m.CreateHttpHeaders())

	urlParameters := fmt.Sprintf("?fields=all&language=ENG&from=%d&to=%d",
		from,
		to)

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	var searchResponse *FacilityTypologyResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &searchResponse)

	if errResponse != nil {
		fmt.Println(errResponse.Error())
		return nil, errResponse
	}

	return searchResponse, nil
}

//imageTypes
func (m *HBClient) GetImageTypes(from int, to int) (*ImageTypeResponse, error) {
	httpClient := utils.NewIntegrationHttp(HB_URL_IMAGETYPES, m.CreateHttpHeaders())

	urlParameters := fmt.Sprintf("?fields=all&language=ENG&from=%d&to=%d",
		from,
		to)

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	var searchResponse *ImageTypeResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &searchResponse)

	if errResponse != nil {
		fmt.Println(errResponse.Error())
		return nil, errResponse
	}

	return searchResponse, nil
}

//category
func (m *HBClient) GetCategories(from int, to int) (*CategoryResponse, error) {
	httpClient := utils.NewIntegrationHttp(HB_URL_CATEGORIES, m.CreateHttpHeaders())

	urlParameters := fmt.Sprintf("?fields=all&language=ENG&from=%d&to=%d",
		from,
		to)

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	var searchResponse *CategoryResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &searchResponse)

	if errResponse != nil {
		fmt.Println(errResponse.Error())
		return nil, errResponse
	}

	return searchResponse, nil
}

//rooms
func (m *HBClient) GetRooms(from int, to int) (*RoomResponse, error) {
	httpClient := utils.NewIntegrationHttp(HB_URL_ROOMS, m.CreateHttpHeaders())

	urlParameters := fmt.Sprintf("?fields=all&language=ENG&from=%d&to=%d",
		from,
		to)

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	var searchResponse *RoomResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &searchResponse)

	if errResponse != nil {
		fmt.Println(errResponse.Error())
		return nil, errResponse
	}

	return searchResponse, nil
}

func (m *HBClient) SaveDestinationsIntoDB(data *DestinationResponse) error {
	if data == nil {
		return nil
	}

	fmt.Printf("len of destinations", len(data.Destinations))

	for _, item := range data.Destinations {
		v := item.(map[string]interface{})
		content, _ := json.Marshal(v)
		id := v["code"].(string)
		var temp HB_Destination
		m.DB.Where(&HB_Destination{Id: id}).Assign(&HB_Destination{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HBClient) SaveAccommodationsIntoDB(data *AccommodationResponse) error {
	if data == nil {
		return nil
	}

	fmt.Printf("len of accommodations - %d\n", len(data.Accommodations))

	for _, item := range data.Accommodations {
		v := item.(map[string]interface{})
		content, _ := json.Marshal(v)
		id := v["code"].(string)
		var temp HB_Accommodation
		m.DB.Where(&HB_Accommodation{Id: id}).Assign(&HB_Accommodation{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HBClient) SaveBoardsIntoDB(data *BoardResponse) error {
	if data == nil {
		return nil
	}

	fmt.Printf("len of boards - %d\n", len(data.Boards))

	for _, item := range data.Boards {
		v := item.(map[string]interface{})
		content, _ := json.Marshal(v)
		id := v["code"].(string)

		var temp HB_Board
		m.DB.Where(&HB_Board{Id: id}).Assign(&HB_Board{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HBClient) SaveCategoriesIntoDB(data *CategoryResponse) error {
	if data == nil {
		return nil
	}

	fmt.Printf("len of categories - %d\n", len(data.Categories))

	for _, item := range data.Categories {
		v := item.(map[string]interface{})
		content, _ := json.Marshal(v)
		id := v["code"].(string)
		var temp HB_Category
		m.DB.Where(&HB_Category{Id: id}).Assign(&HB_Category{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HBClient) SaveChainsIntoDB(data *ChainResponse) error {
	if data == nil {
		return nil
	}

	fmt.Printf("len of chains - %d\n", len(data.Chains))

	for _, item := range data.Chains {
		v := item.(map[string]interface{})
		content, _ := json.Marshal(v)
		id := v["code"].(string)
		var temp HB_Chain
		m.DB.Where(&HB_Chain{Id: id}).Assign(&HB_Chain{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HBClient) SaveCurrenciesIntoDB(data *CurrencyResponse) error {
	if data == nil {
		return nil
	}

	fmt.Printf("len of currencies - %d\n", len(data.Currencies))

	for _, item := range data.Currencies {
		v := item.(map[string]interface{})
		content, _ := json.Marshal(v)
		id := v["code"].(string)
		var temp HB_Currency
		m.DB.Where(&HB_Currency{Id: id}).Assign(&HB_Currency{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HBClient) SaveFacilitiesIntoDB(data *FacilityResponse) error {
	if data == nil {
		return nil
	}

	fmt.Printf("len of facilities - %d\n", len(data.Facilities))

	for _, item := range data.Facilities {
		v := item.(map[string]interface{})
		content, _ := json.Marshal(v)
		id := fmt.Sprintf("%.0f", v["code"])
		var temp HB_Facility
		m.DB.Where(&HB_Facility{Id: id}).Assign(&HB_Facility{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HBClient) SaveFacilityGroupsIntoDB(data *FacilityGroupResponse) error {
	if data == nil {
		return nil
	}

	fmt.Printf("len of facilityGroups - %d\n", len(data.FacilityGroups))

	for _, item := range data.FacilityGroups {
		v := item.(map[string]interface{})
		content, _ := json.Marshal(v)
		id := fmt.Sprintf("%.0f", v["code"])
		var temp HB_FacilityGroup
		m.DB.Where(&HB_FacilityGroup{Id: id}).Assign(&HB_FacilityGroup{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HBClient) SaveFacilityTypologiesIntoDB(data *FacilityTypologyResponse) error {
	if data == nil {
		return nil
	}

	fmt.Printf("len of FacilityTypologies - %d\n", len(data.FacilityTypologies))

	for _, item := range data.FacilityTypologies {
		v := item.(map[string]interface{})
		content, _ := json.Marshal(v)
		id := fmt.Sprintf("%.0f", v["code"])
		var temp HB_FacilityTypology
		m.DB.Where(&HB_FacilityTypology{Id: id}).Assign(&HB_FacilityTypology{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HBClient) SaveIssuesIntoDB(data *IssueResponse) error {
	if data == nil {
		return nil
	}

	fmt.Printf("len of issues - %d\n", len(data.Issues))

	for _, item := range data.Issues {
		v := item.(map[string]interface{})
		content, _ := json.Marshal(v)
		id := v["code"].(string)
		var temp HB_Issue
		m.DB.Where(&HB_Issue{Id: id}).Assign(&HB_Issue{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HBClient) SaveLanguagesIntoDB(data *LanguageResponse) error {
	if data == nil {
		return nil
	}

	fmt.Printf("len of languages - %d\n", len(data.Languages))

	for _, item := range data.Languages {
		v := item.(map[string]interface{})
		content, _ := json.Marshal(v)
		id := v["code"].(string)
		var temp HB_Language
		m.DB.Where(&HB_Language{Id: id}).Assign(&HB_Language{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HBClient) SavePromotionsIntoDB(data *PromotionResponse) error {
	if data == nil {
		return nil
	}

	fmt.Printf("len of Promotions - %d\n", len(data.Promotions))

	for _, item := range data.Promotions {
		v := item.(map[string]interface{})
		content, _ := json.Marshal(v)
		id := v["code"].(string)
		var temp HB_Promotion
		m.DB.Where(&HB_Promotion{Id: id}).Assign(&HB_Promotion{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HBClient) SaveRoomsIntoDB(data *RoomResponse) error {
	if data == nil {
		return nil
	}

	fmt.Printf("len of rooms - %d\n", len(data.Rooms))

	for _, item := range data.Rooms {
		v := item.(map[string]interface{})
		content, _ := json.Marshal(v)
		id := v["code"].(string)

		var hbRoom HB_Room
		m.DB.Where(&HB_Room{Id: id}).Assign(&HB_Room{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&hbRoom)
	}

	return nil
}

func (m *HBClient) SaveImageTypesIntoDB(data *ImageTypeResponse) error {
	if data == nil {
		return nil
	}

	fmt.Printf("len of ImageTypes - %d\n", len(data.ImageTypes))

	for _, item := range data.ImageTypes {
		v := item.(map[string]interface{})
		content, _ := json.Marshal(v)
		id := v["code"].(string)
		var temp HB_ImageType
		m.DB.Where(&HB_ImageType{Id: id}).Assign(&HB_ImageType{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HBClient) SaveSegmentsIntoDB(data *SegmentResponse) error {
	if data == nil {
		return nil
	}

	fmt.Printf("len of segments - %d\n", len(data.Segments))

	for _, item := range data.Segments {
		v := item.(map[string]interface{})
		content, _ := json.Marshal(v)
		id := v["code"].(string)
		var temp HB_Segment
		m.DB.Where(&HB_Segment{Id: id}).Assign(&HB_Segment{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HBClient) SaveTerminalsIntoDB(data *TerminalResponse) error {
	if data == nil {
		return nil
	}

	fmt.Printf("len of Terminals - %d\n", len(data.Terminals))

	for _, item := range data.Terminals {
		v := item.(map[string]interface{})
		content, _ := json.Marshal(v)
		id := v["code"].(string)
		var temp HB_Terminal
		m.DB.Where(&HB_Terminal{Id: id}).Assign(&HB_Terminal{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HBClient) SaveGroupCategoriesIntoDB(data *GroupCategoryResponse) error {
	if data == nil {
		return nil
	}

	fmt.Printf("len of segments - %d\n", len(data.GroupCategories))

	for _, item := range data.GroupCategories {
		v := item.(map[string]interface{})
		content, _ := json.Marshal(v)
		id := v["code"].(string)
		var temp HB_GroupCategory
		m.DB.Where(&HB_GroupCategory{Id: id}).Assign(&HB_GroupCategory{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HBClient) SaveRateCommentsIntoDB(data *RateCommentResponse) error {
	if data == nil {
		return nil
	}

	fmt.Printf("len of RateComments - %d\n", len(data.RateComments))

	for _, item := range data.RateComments {
		v := item.(map[string]interface{})
		content, _ := json.Marshal(v)
		id := v["code"].(string)
		var temp HB_RateComment
		m.DB.Where(&HB_RateComment{Id: id}).Assign(&HB_RateComment{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HBClient) SaveRateCommentDetailsIntoDB(data *RateCommentDetailResponse) error {
	if data == nil {
		return nil
	}

	fmt.Printf("len of RateCommentDetails - %d\n", len(data.RateCommentDetails))

	for _, item := range data.RateCommentDetails {
		v := item.(map[string]interface{})
		content, _ := json.Marshal(v)
		id := v["code"].(string)
		var temp HB_RateCommentDetail
		m.DB.Where(&HB_RateCommentDetail{Id: id}).Assign(&HB_RateCommentDetail{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

// some utils
func (m *HBClient) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "application/json",
		"Accept":       "application/json",
		"Api-Key":      m.ApiKey,
		"X-Signature":  GenerateSignature(m.ApiKey, m.SecretKey),
	}
}
func GenerateSignature(apiKey, secretKey string) string {

	return utils.GetSHA256Hash(fmt.Sprintf("%s%s%d", apiKey, secretKey, time.Now().Unix()))
}
func ConvertFloat64ToString(s float64) string {
	return fmt.Sprintf("%f", s)
}
func ConvertIntToString(s int) string {
	return strconv.Itoa(s)
}
