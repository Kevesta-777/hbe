package main

import (
	"log"
	repository "roomres/repository"
	"strconv"
	//"strings"
	//"time"
	"fmt"
	"os"

	//. "github.com/ahmetb/go-linq"
	//"github.com/jinzhu/gorm"
	//_ "github.com/jinzhu/gorm/dialects/sqlite"
	"github.com/joho/godotenv"
)

var (
	repositoryFactory *repository.RepositoryFactory
	batchSize         int
	readOnly          bool = true
)

func main() {

	if len(os.Args) > 1 {
		var err error
		batchSize, err = strconv.Atoi(os.Args[1])
		if err != nil {
			panic(err)
		}
	}

	if len(os.Args) > 2 {
		readOnlyNum, err := strconv.Atoi(os.Args[2])
		if err != nil {
			panic(err)
		}

		readOnly = readOnlyNum == 1
	}

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

	mappingUtilsRepository := repositoryFactory.CreateMappingUtilsRepository()

	hotelsCaseA := mappingUtilsRepository.ListCaseAHotelIds()
	fmt.Printf("Case A %d to process \n", len(hotelsCaseA))
	hotelsCaseB := mappingUtilsRepository.ListCaseBHotelIds()
	fmt.Printf("Case B %d to process \n", len(hotelsCaseB))

	var count int

	for _, hotelId := range hotelsCaseA {

		if count >= batchSize {
			break
		}

		fmt.Printf("Case A Removing hotel %d\n", hotelId.Id)
		if RemoveHotelFromIndex(hotelId.Id) {
			count++
		}
		fmt.Printf("Case A Removing hotel %d - DONE \n", hotelId.Id)
	}

	for _, hotelId := range hotelsCaseB {

		if count >= batchSize {
			break
		}

		fmt.Printf("Case B Removing hotel %d\n", hotelId.Id)
		if RemoveHotelFromIndex(hotelId.Id) {
			count++
		}
		fmt.Printf("Case B Removing hotel %d - DONE \n", hotelId.Id)
	}

	/*
		for i := 100000000; i < 100001228; i++ {
			RemoveHotelFromIndex(i)
		}
	*/
}

func IdentifyHotelToBeRemovedFromIndex() []int {

	// get indexed and without enabled clarifi EAN mapping - REMOVE
	// get indexed and with fake EAN and no enabled NETs   - REMOVE
	// get indexed and with fake EAN ,  enabled NET and with other clarifiid  net used with non-fake EAN - REMOVE
	return []int{}
}

func RemoveHotelFromIndex(eanHotelId int) bool {

	result := false

	autocompleteRepository := repositoryFactory.CreateAutocompleteRepository()

	hotelIdStr := strconv.Itoa(eanHotelId)

	autocompletes := autocompleteRepository.ListByHotelId(hotelIdStr)

	fmt.Printf("ALL : %d\n", len(autocompletes))

	for i, _ := range autocompletes {

		autocomplete := autocompletes[i]

		includedHotelIds := []string{}

		changed := false
		hotelIds := autocomplete.GetHotelIds()
		for _, hotelId := range hotelIds {

			if hotelId != hotelIdStr {

				includedHotelIds = append(includedHotelIds, hotelId)
			} else {

				changed = true
			}
		}

		if changed {

			if !readOnly {
				if len(includedHotelIds) == 0 /*&& autocomplete.Type == "Hotels"*/ {
					autocompleteRepository.Delete(autocomplete.Id)

					fmt.Printf("REMOVED: %d\n", autocomplete.Id)

				} else {

					autocomplete.SetHotelIds(includedHotelIds)
					autocompleteRepository.Save(autocomplete)

					fmt.Printf("UPDATED: %d\n", autocomplete.Id)
				}
			}

			result = true

		} else {
			fmt.Printf("NO CHANGES \n", autocomplete.Id)
		}
	}

	return result
}
