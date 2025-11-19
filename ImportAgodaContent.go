package main

import (
	repository "roomres/repository"
	"sort"
	"strconv"

	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"

	"net/http"
	//"strconv"
	"encoding/xml"
	"io/ioutil"
	"strings"
	"time"
)

const (
	countriesUrl         string = "http://affiliatefeed.agoda.com/datafeeds/feed/getfeed?feed_id=2&apikey=%s"
	citiesUrl            string = "http://affiliatefeed.agoda.com/datafeeds/feed/getfeed?feed_id=3&apikey=%s&ocountry_id=%d"
	hotelsUrl            string = "http://affiliatefeed.agoda.com/datafeeds/feed/getfeed?feed_id=5&apikey=%s&mCity_id=%d&olanguage_id=1"
	hotelByIdUrl         string = "http://affiliatefeed.agoda.com/datafeeds/feed/getfeed?feed_id=5&apikey=%[1]s&olanguage_id=1&ohotel_id=%[2]s"
	roomTypesUrl         string = "http://affiliatefeed.agoda.com/datafeeds/feed/getfeed?feed_id=6&apikey=%[1]s&mHotel_id=%[2]s"
	incrementalUpdateUrl string = "http://affiliatefeed.agoda.com/datafeeds/feed/getfeed?feed_id=11&apikey=%[1]s&mSinceDate=%[2]s"

	requestsPerHour int = 10000

	/*

	      http://affiliatefeed.agoda.com/datafeeds/feed/getfeed??feed_id=2&apikey=775e9e66-c237-4593-9a6c-4f659839f553


	      http://affiliatefeed.agoda.com/datafeeds/feed/getfeed?apikey=775e9e66-c237-4593-9a6c-4f659839f553&feed_id=2


	      http://affiliatefeed.agoda.com/datafeeds/PublishFeed?feed_id=2&apikey=775E9E66-C237-4593-9A6C-4F659839F553

	   Data File URL:                    http://xml.agoda.com/hoteldatafiles/775E9E66-C237-4593-9A6C-4F659839F553_EN.zip
	   Data Feed URL:                 http://xml.agoda.com/datafeeds/PublishFeed.aspx?apikey=775E9E66-C237-4593-9A6C-4F659839F553
	*/

)

func PauseRequest() {

	var delay time.Duration = time.Duration(int64(float64(time.Hour) / float64(requestsPerHour)))

	time.Sleep(delay)
}

var repositoryFactory *repository.RepositoryFactory

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	startCountryId := 0

	if len(os.Args) > 1 {

		startCountryId, _ = strconv.Atoi(os.Args[1])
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

	apiKey := os.Getenv("AGODA_APIKEY")

	//fmt.Printf("%v", cnnSettings)

	repositoryFactory = repository.NewRepositoryFactory(cnnSettings)
	providerHotelContentRepository := repositoryFactory.CreateProviderHotelContentRepository()

	contentItems := providerHotelContentRepository.GetHotelContentByProviderLanguageHotels(6, "en-au", []string{"59157", "146173", "159171"})

	fmt.Printf("%v", contentItems)

	ImportHotelContentById(apiKey, "1161645")

	ImportHotelContent(apiKey, startCountryId)

}

func ImportHotelContent(apiKey string, startCountryId int) {

	countries := ReadCountries(apiKey)

	sort.Slice(countries, func(i, j int) bool {
		return countries[i].CountryId < countries[j].CountryId
	})

	for i, country := range countries {

		fmt.Printf("country, %[3]d/%[4]d : %[1]d - %s\n", country.CountryId, country.CountryName, i+1, len(countries))

		if country.CountryId < startCountryId {
			continue
		}

		cities := ReadCities(apiKey, country.CountryId)

		for j, city := range cities {

			fmt.Printf("city, \t%[3]d/%[4]d : %[1]d - %s\n", city.CityId, city.CityName, j+1, len(cities))

			hotels := ReadHotels(apiKey, city.CityId)

			for k, hotel := range hotels {

				fmt.Printf("hotel, \t\t%[2]d/%[3]d : %[1]s\n", hotel.HotelId, k+1, len(hotels))

				ImportHotel(apiKey, hotel)
			}
		}
	}

}

func ImportHotelContentById(apiKey string, hotelId string) {

	hotels := ReadHotelById(apiKey, hotelId)

	if len(hotels) > 0 {

		fmt.Printf("\t\t%[2]d/%[3]d : %[1]s\n", hotels[0].HotelId, 0, len(hotels))

		ImportHotel(apiKey, hotels[0])
	}
}

func ImportHotel(apiKey string, hotelContent *repository.HotelContent) {

	roomTypes := ReadRoomTypes(apiKey, hotelContent.HotelId)

	providerHotelContentRepository := repositoryFactory.CreateProviderHotelContentRepository()

	providerHotelContent := providerHotelContentRepository.GetHotelContentByProviderHotelLanguage(
		6,
		hotelContent.HotelId,
		"en-au",
	)

	if providerHotelContent == nil {
		providerHotelContent = &repository.ProviderHotelContent{
			ProviderId:      6,
			ProviderHotelId: hotelContent.HotelId,
			LanguageCode:    "en-au",
		}
	}

	CleaningHotelContentData(hotelContent)

	for _, roomType := range roomTypes {
		ClearningRoomType(roomType)
	}

	providerHotelContent.HotelRemark = hotelContent.Remark
	providerHotelContent.HotelContentObject = hotelContent
	providerHotelContent.HotelRoomTypesObject = roomTypes

	providerHotelContentRepository.Save(providerHotelContent)
}

func CleaningHotelContentData(hotelContent *repository.HotelContent) *repository.HotelContent {

	remark := strings.Trim(hotelContent.Remark, "\n ")

	if remark == "" {
		hotelContent.Remark = remark
	}

	if hotelContent.ChildAndExtraBeddingPolicy.InfantAge == "" {
		hotelContent.ChildAndExtraBeddingPolicy.InfantAge = "0"
	}

	if hotelContent.ChildAndExtraBeddingPolicy.ChildrenAgeFrom == "" {
		hotelContent.ChildAndExtraBeddingPolicy.ChildrenAgeFrom = "0"
	}

	if hotelContent.ChildAndExtraBeddingPolicy.ChildrenAgeTo == "" {
		hotelContent.ChildAndExtraBeddingPolicy.ChildrenAgeTo = "0"
	}

	if !CheckBool(hotelContent.ChildAndExtraBeddingPolicy.ChildrenStayFree) {
		hotelContent.ChildAndExtraBeddingPolicy.ChildrenAgeTo = "False"
	}

	if hotelContent.ChildAndExtraBeddingPolicy.MinGuestAge == "" {
		hotelContent.ChildAndExtraBeddingPolicy.ChildrenAgeTo = "0"
	}

	return hotelContent
}

func ClearningRoomType(roomType *repository.HotelRoomType) *repository.HotelRoomType {

	if roomType.MaxPax == "" {
		roomType.MaxPax = "0"
	}

	if roomType.NoOfRooms == "" {
		roomType.NoOfRooms = "0"
	}

	if roomType.SizeOfRooms == "" {
		roomType.SizeOfRooms = "0"
	}

	if roomType.ExtraBeds == "" {
		roomType.ExtraBeds = "0"
	}

	if roomType.MaxInfants == "" {
		roomType.MaxInfants = "0"
	}

	if roomType.MaxChildren == "" {
		roomType.MaxChildren = "0"
	}

	return roomType
}

func CheckBool(boolValue string) bool {
	return strings.ToUpper(boolValue) == "TRUE" || strings.ToUpper(boolValue) == "FALSE"
}

func ReadRoomTypes(apiKey string, hotelId string) (roomTypes []*repository.HotelRoomType) {

	defer func() {
		if err := recover(); err != nil {

			log.Print("%v", err)
		}
	}()

	roomTypes = []*repository.HotelRoomType{}

	queryUrl := fmt.Sprintf(roomTypesUrl, apiKey, hotelId)

	responseData, err := SendRequest(queryUrl)

	if err != nil {
		log.Print(err)

		return
	}

	var hotelRoomTypeFeed *repository.HotelRoomTypeFeed

	errResponse := xml.Unmarshal(responseData, &hotelRoomTypeFeed)

	if errResponse != nil {
		log.Print(errResponse)

		return
	}

	roomTypes = hotelRoomTypeFeed.RoomTypes

	return
}

func ReadCountries(apiKey string) []*Country {

	queryUrl := fmt.Sprintf(countriesUrl, apiKey)

	responseData, err := SendRequest(queryUrl)

	if err != nil {
		log.Fatal(err)
	}

	var countryFeed *CountryFeed

	errResponse := xml.Unmarshal(responseData, &countryFeed)

	if errResponse != nil {
		log.Fatal(errResponse)
	}

	return countryFeed.Countries
}

type CountryFeed struct {
	XMLName xml.Name `xml:"Country_feed"`

	Countries []*Country `xml:"countries>country"`
}

type Country struct {
	CountryId   int    `xml:"country_id"`
	ContinentId int    `xml:"continent_id"`
	CountryName string `xml:"country_name"`
}

func ReadCities(apiKey string, countryId int) (cities []*City) {

	defer func() {
		if err := recover(); err != nil {

			log.Print("%v", err)
		}
	}()

	cities = []*City{}

	queryUrl := fmt.Sprintf(citiesUrl, apiKey, countryId)

	responseData, err := SendRequest(queryUrl)

	if err != nil {
		log.Print(err)
		return
	}

	var cityFeed *CityFeed

	errResponse := xml.Unmarshal(responseData, &cityFeed)

	if errResponse != nil {

		log.Print(queryUrl, string(responseData), errResponse)
		return
	}

	cities = cityFeed.Cities

	return
}

type CityFeed struct {
	XMLName xml.Name `xml:"City_feed"`

	Cities []*City `xml:"cities>city"`
}

type City struct {
	CityId    int    `xml:"city_id"`
	CountryId int    `xml:"country_id"`
	CityName  string `xml:"city_name"`
}

func ReadHotels(apiKey string, cityId int) (hotels []*repository.HotelContent) {

	defer func() {
		if err := recover(); err != nil {

			log.Print("%v", err)
		}
	}()

	hotels = []*repository.HotelContent{}

	queryUrl := fmt.Sprintf(hotelsUrl, apiKey, cityId)

	responseData, err := SendRequest(queryUrl)

	if err != nil {
		log.Print(err)
		return
	}

	var hotelFeed *repository.HotelFeed

	errResponse := xml.Unmarshal(responseData, &hotelFeed)

	if errResponse != nil {

		log.Print(queryUrl, string(responseData), errResponse)
		return
	}

	hotels = hotelFeed.HotelContentItems

	return

}

func ReadHotelById(apiKey string, hotelId string) (hotels []*repository.HotelContent) {

	defer func() {
		if err := recover(); err != nil {

			log.Print("%v", err)
		}
	}()

	hotels = []*repository.HotelContent{}

	queryUrl := fmt.Sprintf(hotelByIdUrl, apiKey, hotelId)

	responseData, err := SendRequest(queryUrl)

	if err != nil {
		log.Print(err)
		return
	}

	var hotelFeed *repository.HotelFeed

	errResponse := xml.Unmarshal(responseData, &hotelFeed)

	if errResponse != nil {

		log.Print(queryUrl, string(responseData), errResponse)
		return
	}

	hotels = hotelFeed.HotelContentItems

	return

}

func SendRequest(requestedUrl string) (responseData []byte, err error) {

	PauseRequest()

	client := http.Client{}

	req, reqErr := http.NewRequest("GET", requestedUrl, nil)

	if reqErr != nil {
		log.Fatal(reqErr)
	}

	resp, err := client.Do(req)

	if err != nil {
		log.Fatal(err)
	}

	respData, errResp := ioutil.ReadAll(resp.Body)

	if errResp != nil {
		log.Fatal(errResp)
	}

	return respData, errResp
}

/*
func SendRequst(hbeBookingRequest *hbecommon.BookingRequest) *hbecommon.BookingResponse {

	bookingRequest := m.NewBookingRequest()

	mapping_hbe_to_bookingrequest(hbeBookingRequest, bookingRequest)

	fmt.Printf("Booking Request %v\n", bookingRequest)

	serializer := roomresutils.NewSerializer(true)
	httpClient := roomresutils.NewIntegrationHttp("https://sandbox-affiliateapisecure.agoda.com/xmlpartner/xmlbookservice/book_v3", m.CreateHttpHeaders())

	requestData, err := serializer.Serialize(bookingRequest)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Request: %s\n", string(requestData))

	responseData, errResponse := httpClient.Send(requestData)

	if errResponse != nil {
		log.Fatal(errResponse)
	}

	fmt.Printf("Response: %s\n", string(responseData))

	var bookingResponse *BookingResponse

	errResponse = xml.Unmarshal(responseData, &bookingResponse)

	if errResponse != nil {
		log.Fatal(errResponse)
	}

	hbeBookingResponse := &hbecommon.BookingResponse{}

	mapping_bookingresponse_to_hbe(bookingResponse, hbeBookingResponse)

	return hbeBookingResponse
}
*/
