package main

import (
	"fmt"
	"log"
	repository "roomres/repository"
	"strings"

	"github.com/joho/godotenv"
)

var (
	repositoryFactory *repository.RepositoryFactory
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

	RecoverAirportName()
}

func RecoverAirportName() {

	autocompleteRepository := repositoryFactory.CreateAutocompleteRepository()
	airportRepository := repositoryFactory.CreateAirportRepository()

	indexedAirport := func() map[string]*repository.Airport {

		airports := airportRepository.ListAll()
		indexedAirports := map[string]*repository.Airport{}

		for _, airport := range airports {
			indexedAirports[strings.ToUpper(airport.AirportCode)] = airport
		}

		return indexedAirports
	}()

	autocompletes := autocompleteRepository.ListByType("Airports")

	for _, autocomplete := range autocompletes {

		fmt.Printf("%s \n", autocomplete.AirportCode)

		if airport, ok := indexedAirport[strings.ToUpper(autocomplete.AirportCode)]; ok {

			autocomplete.AirportName = airport.RetreiveAirportName()
			//autocomplete.AirportName = "qqq"

			fmt.Printf(">>%s<<\n", autocomplete.AirportName)

			fmt.Printf(" %v \n", *autocomplete)

			autocompleteRepository.Save(autocomplete)

		}
	}
}
