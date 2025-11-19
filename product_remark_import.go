package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"roomres/action"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"

	"github.com/joho/godotenv"
)

var (
	repositoryFactory *repository.RepositoryFactory

	productRemarkAction *action.ProductRemarkAction
)

func main() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()

	ImportFile("/Users/dmitrymarenkin/Downloads/ROOMRES.report.csv")
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}
}

func Init() {

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

	productRemarkAction = action.NewProductRemarkAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		//Profiles: profiles,
		//Profile:  profiles[1],

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	return
}

func ImportFile(fileName string) {

	file, err := os.Open(fileName)
	check(err)

	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = ','

	tableReader := utils.NewTableReader(0, reader)

	for tableReader.Read() {

		var (
			productId     int
			hotelCode     string
			rateCode      string
			productRemark string
			err           error
		)

		productId = 15 //"FLIGHTCENTRESUPPLIER" in derby
		hotelCode = tableReader.GetValue("Hotel Code")
		check(err)
		rateCode = tableReader.GetValue("Rate Plan Code")
		check(err)
		productRemark = tableReader.GetValue("Product Remark")
		check(err)

		productRemarkData := &repository.ProductRemark{
			ProviderId:    productId,
			HotelCode:     "drb_" + hotelCode,
			RateCode:      rateCode,
			ProductRemark: productRemark,
		}

		fmt.Printf("productRemark %v \n", *productRemarkData)

		productRemarkAction.Save(productRemarkData)
	}
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}
