package main

import (
	"fmt"
	"log"
	ean "roomres/providers/ean"
	"roomres/repository"
	"roomres/utils"

	"github.com/joho/godotenv"

	. "github.com/ahmetb/go-linq"
)

var repositoryFactory *repository.RepositoryFactory
var profiles []*repository.Profile
var eanClient *ean.EanClient
var logScope utils.ILog

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()

	logScope = utils.CreateRootLogScopeUsingDefaults()

	eanClient = ean.CreateEanHotelBookingProviderUsingDefault(0, profiles[0], logScope, repositoryFactory)

	AirportHotels()
}

func Init() {
	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

	profileRepository := repositoryFactory.CreateProfileRepository()
	profiles = profileRepository.List(true)
}

func AirportHotels() {

	autocompleteRepository := repositoryFactory.CreateAutocompleteRepository()
	autocompletes := autocompleteRepository.ListByType("Airports")

	var autocompletesSorted []*repository.Autocomplete

	From(autocompletes).OrderBy(func(autocomplete interface{}) interface{} {
		return autocomplete.(*repository.Autocomplete).TimeStamp.Nanosecond()
	}).ToSlice(&autocompletesSorted)

	for _, autocomplete := range autocompletesSorted {

		request := eanClient.NewHotelListByGeoCodesRequest()
		request.CustomerIpAddress = "172.17.0.7"
		request.CustomerUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_12_5) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/58.0.3029.110 Safari/537.36"

		request.MinorRev = "30"
		request.CurrencyCode = "AUD"
		request.ApiExperience = "172.17.0.7"

		request.Lat = autocomplete.Latitude
		request.Lon = autocomplete.Longitude
		request.SearchRadius = 5

		response := func() *ean.SearchResponse {

			defer func() {
				if err := recover(); err != nil {

					fmt.Print("Error Call \n")

					return
				}
			}()

			return eanClient.GetListOfHotels(request)
		}()

		if response == nil || response.HotelList == nil {

			fmt.Print("Not Found   \n")

			continue
		}

		hotelIds := []string{}

		for _, hotelItem := range response.HotelList.HotelSummary {

			//fmt.Printf("%d \n", hotelItem.HotelId)

			hotelIds = append(hotelIds, fmt.Sprintf("%d", hotelItem.HotelId))
		}

		/*
			for _, hotelId := range autocomplete.GetHotelIds() {

				//fmt.Printf("ALLL Ids:  %s \n", hotelId)

				if id, err := strconv.ParseInt(hotelId, 10, 64); err == nil && id >= 100000000 {

					hotelIds = append(hotelIds, hotelId)
				}
			}
		*/

		fmt.Printf("%v", hotelIds)

		fmt.Print("\n")

		autocomplete.SetHotelIds(hotelIds)

		autocompleteRepository.Save(autocomplete)
	}

}
