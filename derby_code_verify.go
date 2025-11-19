package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	derby "roomres/providers/derby"
	"roomres/repository"
	roomresutils "roomres/utils"
	"time"

	"github.com/go-errors/errors"
	"github.com/joho/godotenv"
)

var (
	repositoryFactory *repository.RepositoryFactory

	profile     *repository.Profile
	derbyClient *derby.DerbyClient
)

type OUT_DATA struct {
	HotelCode string
	PassCodes []bool
}

func main() {
	if len(os.Args) < 3 {
		return
	}

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()

	derbyHotelCodes := ImportFile(os.Args[1])

	results := []*OUT_DATA{}
	for _, hotelCode := range derbyHotelCodes {
		passCodes := []bool{false, false, false, false, false}
		checkValidCode(hotelCode, passCodes)
		results = append(results, &OUT_DATA{
			HotelCode: hotelCode,
			PassCodes: passCodes,
		})
	}

	fmt.Println("results", results)

	makeOutputFile(os.Args[2], results)
}

func checkValidCode(code string, passCodes []bool) {
	fmt.Printf("checkValidCode, Hotel Code = %s\n", code)
	//setup code
	err := setup(code)
	if err != nil {
		fmt.Printf("Setup, error = %s\n", err.Error())
		return
	}
	//search1
	err = searchByStart(code, 15)
	if err != nil {
		fmt.Printf("Search1, error = %s\n", err.Error())
		if err.Error() == "HotelNotFound" {
			passCodes[0] = true
			return
		}
	} else {
		fmt.Println("Search1 Passed")
		passCodes[1] = true
		return
	}

	//search2
	err = searchByStart(code, 25)
	if err != nil {
		fmt.Printf("Search2, error = %s\n", err.Error())
		if err.Error() == "HotelNotFound" {
			passCodes[0] = true
			return
		}
	} else {
		fmt.Println("Search2 Passed")
		passCodes[2] = true
		return
	}

	//search3
	err = searchByStart(code, 35)
	if err != nil {
		fmt.Printf("Search3, error = %s\n", err.Error())
		if err.Error() == "HotelNotFound" {
			passCodes[0] = true
			return
		}
	} else {
		fmt.Println("Search3 Passed")
		passCodes[3] = true
		return
	}

	//search4
	err = searchByStart(code, 45)
	if err != nil {
		fmt.Printf("Search4, error = %s\n", err.Error())
		if err.Error() == "HotelNotFound" {
			passCodes[0] = true
			return
		}
	} else {
		fmt.Println("Search4 Passed")
		passCodes[4] = true
		return
	}

	fmt.Printf("checkValidCode, Done\n")
	return
}

func setup(code string) error {
	return derbyClient.SetupHotel([]string{code})
}

func searchByStart(code string, startDate int) error {
	checkIn := time.Now().AddDate(0, 0, startDate).Format(roomresutils.LayoutYYYYMMDD)
	checkOut := time.Now().AddDate(0, 0, startDate+1).Format(roomresutils.LayoutYYYYMMDD)
	return search(code, checkIn, checkOut)
}

// func search2(code string) error {
// 	checkIn := time.Now().AddDate(0, 0, 15).Format(roomresutils.LayoutYYYYMMDD)
// 	checkOut := time.Now().AddDate(0, 0, 16).Format(roomresutils.LayoutYYYYMMDD)
// 	return search(code, checkIn, checkOut)
// }

// func search3(code string) error {
// 	checkIn := time.Now().AddDate(0, 0, 45).Format(roomresutils.LayoutYYYYMMDD)
// 	checkOut := time.Now().AddDate(0, 0, 46).Format(roomresutils.LayoutYYYYMMDD)
// 	return search(code, checkIn, checkOut)
// }

func search(code, checkIn, checkOut string) error {
	request := &derby.SearchRequest{}
	request.Header = &derby.Header{
		DistributorId: derbyClient.Settings.DistributorId,
		SupplierId:    derbyClient.Settings.SupplierId,
		Version:       derbyClient.Settings.Version,
		Token:         derbyClient.Settings.Token,
	}
	request.HotelId = code
	request.StayRange = &derby.StayRange{
		CheckIn:  checkIn,
		CheckOut: checkOut,
	}
	request.Iata = "string"
	request.RoomCriteria = &derby.RoomCriteria{
		RoomCount:  1,
		AdultCount: 1,
		ChildCount: 0,
		ChildAges:  []int{},
	}

	searchResponse, err := derbyClient.SendSearchRequest(request)
	if err != nil {
		return err
	}

	if searchResponse.ErrorCode != "" {
		if searchResponse.ErrorCode == "HotelNotFound" {
			return errors.New(searchResponse.ErrorCode)
		}
	}

	if len(searchResponse.RoomRates) == 0 {
		return errors.New("No result")
	}
	return nil
}

func makeOutputFile(outfile string, results []*OUT_DATA) error {
	var buffer bytes.Buffer
	buffer.WriteString(fmt.Sprintf("%s,%s,%s,%s,%s,%s\n", "Hotel_Code", "NF(not found check)", "15", "25", "35", "100"))
	for _, result := range results {
		buffer.WriteString(fmt.Sprintf("%s,%t,%t,%t,%t,%t\n", result.HotelCode, result.PassCodes[0], result.PassCodes[1], result.PassCodes[2], result.PassCodes[3], result.PassCodes[4]))
	}
	err := ioutil.WriteFile(outfile, buffer.Bytes(), 0644)
	check(err)
	return nil
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}
}

func Init() {

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()
	profileRepository := repositoryFactory.CreateProfileRepository()
	profile = profileRepository.Get(1, true)
	derbyProfile := profile.GetVariableValueOrEmpty(repository.DerbySettingsEnum)

	logScope := roomresutils.CreateRootLogScope()

	derbyClient = derby.NewHotelBookingProviderByDbProfile(derbyProfile, logScope)
	return
}

func ImportFile(fileName string) []string {
	fmt.Printf("fileName = %s\n", fileName)
	file, err := os.Open(fileName)
	check(err)

	defer file.Close()

	hotelCodes := []string{}

	reader := csv.NewReader(file)
	reader.Comma = ','

	tableReader := roomresutils.NewTableReader(0, reader)

	for tableReader.Read() {
		hotelCode := tableReader.GetValue("Hotel Code")
		hotelCodes = append(hotelCodes, hotelCode)
	}

	return hotelCodes
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}
