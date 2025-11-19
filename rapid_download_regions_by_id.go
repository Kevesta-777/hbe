package main

import (
	"crypto/sha512"
	"database/sql"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/joho/godotenv"
	"io"
	"log"
	"os"
	"roomres/model/rapid"
	"roomres/repository"
	roomresutils "roomres/utils"
	"strconv"
	"time"
)

const (
	GetRegionsURL = "https://api.ean.com/2.4/regions/<regionid>?language=en-US&include=details"
)

var (
	repositoryFactory *repository.RepositoryFactory
	fileName string
)

func main() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}


	if len(os.Args) < 2 {
		fmt.Printf("file it missing")
	}

	fileName = os.Args[1]

	Init()

	UpdateRegions()

}

func Init() {

	fmt.Println("Connecting DB...")
	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}
}

func UpdateRegions() {

	rapidRegionRepository := repositoryFactory.CreateRapidRegionRepository()

	regionsToUpdate := ReadAutoCompleteRegions()

	for _, regionToUpdate := range regionsToUpdate {

		var region, regionRaw = DownloadRegionById(fmt.Sprintf("%d", regionToUpdate.RegionId))

		if region != nil {

			regionId, err := strconv.ParseInt(region.Id, 10, 64)

			if err != nil {
				//log.Fatal(err)

				fmt.Printf("region %d not found \n", regionToUpdate.RegionId)
				continue
			}

			regionTypeId, ok := repository.RapidRegionNameMappings[region.Type]

			if !ok {
				log.Fatal("Unknown region type " + region.Type)
			}

			rapidRegionRepository.Save(&repository.RapidRegion{
				Id:              regionId,
				RegionTypeId:    regionTypeId,
				RegionName:      region.Name,
				RegionNameFull:  region.NameFull,
				IataAirportCode: sql.NullString{Valid: false},
				CountryCode:     region.CountryCode,
				Descriptor:      sql.NullString{Valid: false},
				CenterLon:       region.Coordinates.CenterLongitude,
				CenterLat:       region.Coordinates.CenterLatitude,
				Details:         regionRaw,
			})

			fmt.Printf("region %d updated \n", regionId)
		}
	}

}

type AutocompleteRegion struct {
	AutocompleteId int
	RegionId       int64
}

func ReadAutoCompleteRegions() []*AutocompleteRegion {

	results := []*AutocompleteRegion{}

	file, err := os.Open(fileName) //os.Open("/Users/dmitrymarenkin/Downloads/rapid_regions.csv")

	defer file.Close()

	if err != nil {
		fmt.Print("error opening destination file")
	}

	r := csv.NewReader(file)

	counter := 0

	for {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}

		//fmt.Println(record)

		if counter > 0 {

			autocompleteId, err := strconv.Atoi(record[0])

			if err != nil {
				log.Fatal(err)
			}

			regionId, err1 := strconv.ParseInt(record[1], 10, 64)

			if err1 != nil {
				log.Fatal(err)
			}

			results = append(results, &AutocompleteRegion{
				AutocompleteId: autocompleteId,
				RegionId:       regionId,
			})
		}

		counter++
	}

	return results
}

func DownloadRegionById(regionId string) (*rapid.Region, string) {

	actualUrl := roomresutils.MultiReplace(GetRegionsURL, "<regionid>", regionId)

	httpClient := roomresutils.NewIntegrationHttp(actualUrl, CreateHttpHeaders())

	httpResponse := httpClient.SendRequestWithCompression(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})

	if httpResponse.Err != nil {
		log.Fatal(httpResponse.Err)
	}

	body := httpResponse.ResponseBody

	//fmt.Printf("response %s /  %s \n", actualUrl, body)

	var region *rapid.Region

	err := json.Unmarshal(body, &region)

	if err != nil {
		log.Fatal(err)
	}

	return region, string(body)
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
