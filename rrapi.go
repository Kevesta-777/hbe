package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	autocomplete "roomres/autocomplete"
	httperrors "roomres/errors"
	repository "roomres/repository"
	roomresutils "roomres/utils"

	"github.com/joho/godotenv"
)

var (
	repositoryFactory   *repository.RepositoryFactory
	autocompleteManager *autocomplete.AutocompleteManager
)

func main() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	if len(os.Args) == 0 {
		return
	}

	port := os.Args[1]

	Init()

	fmt.Printf("Starting on %s\n", port)

	http.HandleFunc("/api/v2/autocomplete", HandleAutocomplete)
	http.HandleFunc("/api/v2/autocompletehotels", HandleAutocompleteHotels)

	fmt.Printf("Started on %s\n", port)

	http.ListenAndServe(":"+port, nil)

}

func Init() {

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

	countriesRepository := repositoryFactory.CreateCountryRepository()
	countries := countriesRepository.List()

	autocompleteManager = autocomplete.NewAutocompletes(countries, repositoryFactory)

	var counter int = 0

	callback := func(autocomplete *repository.AutocompleteRegion) {

		if counter%10000 == 0 {
			fmt.Printf("%d \n", counter)
			fmt.Printf("%s \n", autocomplete.FreeTextIndexEnglish)
		}

		if autocomplete.EanHotelCount > 0 {
			//autocompleteManager.AddAutocomplete(autocomplete)
			autocompleteManager.AddAutocompleteRegion(autocomplete)
		}

		counter++
	}

	autocompleteManager.StartLoading()

	autocompleteRepository := repositoryFactory.CreateAutocompleteRepository()
	//autocompleteRepository.ListAllCallback(callback)
	//autocompleteRepository.ListAllCallbackTest(callback)
	autocompleteRepository.ListAllWithRegionsCallback(callback)
	//autocompleteRepository.ListAllWithRegionsCallbackTest(callback)

	autocompleteManager.PostLoading()
	autocompleteManager.FinishLoading()
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}
}

func HandleAutocomplete(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		autocompleteRequest := request.(*autocomplete.AutocompleteRequest)

		response = autocompleteManager.ListAutocompletes(autocompleteRequest.Keyword, nil)

		return response, nil
	}

	roomresutils.HandleRequest(w, r, "", &autocomplete.AutocompleteRequest{}, "AutocompleteHotelsRequest", action)
}

func HandleAutocompleteHotels(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		autocompleteRequest := request.(*autocomplete.AutocompleteHotelsRequest)

		response = autocompleteManager.ListHotelAutocompletes(autocompleteRequest.AutocompleteId, autocompleteRequest.Keyword, 10)

		return response, nil
	}

	roomresutils.HandleRequest(w, r, "", &autocomplete.AutocompleteHotelsRequest{}, "AutocompleteHotelsRequest", action)
}
