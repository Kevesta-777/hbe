package main

import (
	"fmt"
	"log"
	"os"
	"roomres/action"
	repository "roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

var (
	repositoryFactory *repository.RepositoryFactory
	rContext          *rrcontext.Context

	hbeSearchAction *action.HbeSearchAction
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

	providerId, err1 := strconv.Atoi(os.Args[1])
	if err1 != nil {
		panic(err1)
	}

	Init()

	pricings := hbeSearchAction.GeneratePricingInformation(1, providerId, 7296, time.Date(2018, 9, 10, 0, 0, 0, 0, time.UTC), time.Date(2018, 9, 11, 0, 0, 0, 0, time.UTC))

	fmt.Printf("HotelId\tHotelName\tOnlineRate\tNetRate\tMinimumSellingRate \n")

	for _, pricing := range pricings {

		fmt.Printf("%d\t%s\t%.2f\t%.2f\t%.2f\t%.2f \n", pricing.HotelId, pricing.HotelName, pricing.OnlineRate, pricing.NetRate, pricing.MinimumSellingRate, pricing.Commission)
		//fmt.Printf("%v \n", *pricing.OnlineRoom.Rate)
	}
}

//func GeneratePricing

func Init() {

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

	rContext = &rrcontext.Context{

		User:   nil,
		Agency: nil,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	}

	hbeSearchAction = action.NewHbeSearchAction(rContext)
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}
}
