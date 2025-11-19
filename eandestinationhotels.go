package main

import (
	"fmt"
	"log"
	ean "roomres/providers/ean"
	"roomres/repository"
	"roomres/utils"
	"time"

	"github.com/joho/godotenv"
	//. "github.com/ahmetb/go-linq"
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

	GenerateMappings("Point of Interest", "City")
}

func Init() {
	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

	profileRepository := repositoryFactory.CreateProfileRepository()
	profiles = profileRepository.List(true)
}

func GenerateMappings(regionType, parentRegionType string) {

	parentRegionRepository := repositoryFactory.CreateParentregionRepository()
	regionsWithoutHotels := parentRegionRepository.ListParentregionWithoutHotels([]string{regionType}, []string{parentRegionType})

	for i, parentRegion := range regionsWithoutHotels {

		request := eanClient.NewHotelListByGeoCodesRequest()
		request.CustomerIpAddress = "172.17.0.7"
		request.CustomerUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_12_5) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/58.0.3029.110 Safari/537.36"

		request.MinorRev = "30"
		request.CurrencyCode = "AUD"
		request.ApiExperience = "172.17.0.7"

		request.DestinationString = fmt.Sprintf("%s, %s, %s, %s", parentRegion.RegionName, parentRegion.ParentRegionName, parentRegion.State, parentRegion.Country)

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

		fmt.Printf("Processed #%d \n", i)

		GenerateRegionMappings(parentRegion, response)
	}
}

func GenerateRegionMappings(parentRegion *repository.Parentregion, response *ean.SearchResponse) {

	hotelIds := []string{}

	for _, hotelItem := range response.HotelList.HotelSummary {

		//fmt.Printf("%d \n", hotelItem.HotelId)

		hotelIds = append(hotelIds, fmt.Sprintf("%d", hotelItem.HotelId))
	}

	autocompleteRepository := repositoryFactory.CreateAutocompleteRepository()

	autocompletes := autocompleteRepository.ListByRegionId(parentRegion.RegionId)

	if len(autocompletes) > 0 {

		for _, autocomplete := range autocompletes {

			autocomplete.SetHotelIds(hotelIds)

			autocompleteRepository.Save(autocomplete)

			fmt.Printf("found %v \n", autocomplete)
		}
	} else {

		autocomplete := &repository.Autocomplete{

			RegionId:  parentRegion.RegionId,
			Country:   parentRegion.Country,
			State:     parentRegion.State,
			Type:      "POI",
			TimeStamp: time.Now(),
		}

		autocomplete.Destination = fmt.Sprintf("%s, %s", parentRegion.RegionName, parentRegion.ParentRegionName)

		autocomplete.SetHotelIds(hotelIds)
		fmt.Printf("new %v \n", autocomplete)

		autocompleteRepository.Save(autocomplete)
	}
}
