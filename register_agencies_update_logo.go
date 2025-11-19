package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"roomres/repository"
	"roomres/utils"
	"strconv"

	"github.com/joho/godotenv"
)

var (
	factory *repository.RepositoryFactory
)

func main() {

	/*
		arr1 := []string{"w1111", "w5555", "w6666"}
		arr2 := []string{"w11113", "w55552", "w6666"}

		From(arr1).Union(From(arr2)).ToSlice(&arr1)

		fmt.Printf("union %v\n", arr1)
	*/

	/*
		agencies := ReadAgencies("file name")

		for _, agency := range agencies {

		}
	*/

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	factory = repository.NewRepositoryFactoryWithDefaults()

	agencies := ReadAgencies("/Users/dmitrymarenkin/Downloads/ta_agencies_20210119.csv")

	ProcessAgencies(agencies)
}

type Agency struct {
	AgencyId int

	LogoUrl string
}

func ProcessAgencies(agencies []*Agency) {

	agencyRepository := factory.CreateAgencyRepository()

	for _, agency := range agencies {

		agencySettings := agencyRepository.GetSettings(agency.AgencyId)

		fmt.Println(agency)
		fmt.Println(agencySettings)

		if agencySettings.AgencyLogo == nil {
			agencySettings.AgencyLogo = &repository.AgencyLogo{}
		}

		agencySettings.AgencyLogo.Url = agency.LogoUrl

		agencySettings = agencyRepository.UpdateSettings(agencySettings, agencySettings.AgencyLogo)

		fmt.Println(agencySettings.SettingsJson)

		agencyRepository.UpdateAgencySettings(agency.AgencyId, agencySettings)

		//break
	}
}

func ReadAgencies(fileName string) []*Agency {

	agencies := []*Agency{}

	file, err := os.Open(fileName)

	if err != nil {
		fmt.Println(err)
		return nil
	}

	reader := csv.NewReader(file)
	reader.Comma = '\t'

	tableReader := utils.NewTableReader(0, reader)

	for tableReader.Read() {

		id, err := strconv.Atoi(tableReader.GetValue("agency_id"))

		if err != nil {
			continue
		}

		agency := &Agency{
			AgencyId: id,
			LogoUrl:  "https://content-room-res.s3-ap-southeast-2.amazonaws.com/TMA_Logo_landscape_CMYK.jpg",
		}

		agencies = append(agencies, agency)

		fmt.Printf("%v \n", agency)
	}

	return agencies
}
