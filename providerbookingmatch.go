package main

import (
	"fmt"
	"os"
	"roomres/action"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strconv"

	"github.com/jinzhu/gorm"
	"github.com/joho/godotenv"

	"log"

	"roomres/api/config"
	//"roomres/api/db"
)

const PROVIDER_EAN int = 1
const PROVIDER_GTA int = 2
const PROVIDER_HOTELBEDS int = 3
const PROVIDER_MIKINET int = 4
const PROVIDER_EANPACKAGE int = 5
const PROVIDER_AGODA int = 6
const PROVIDER_JAC int = 7
const PROVIDER_CTRIP int = 8
const PROVIDER_DOTW int = 9
const PROVIDER_TA int = 10
const PROVIDER_RESTEL int = 11
const PROVIDER_HOTELDO int = 12
const PROVIDER_WEBBEDS int = 14
const PROVIDER_DERBY int = 15
const PROVIDER_HOLIDAYTAXIS int = 16
const PROVIDER_BOOKINGS int = 17
const PROVIDER_DOTWPROMO int = 25

var (
	repositoryFactory *repository.RepositoryFactory

	bookingMatchAction *action.BookingMatchAction

	appDB *gorm.DB
	conf  *config.Config
)

func main() {

	defer Close()

	supplierId := "ALL"
	if len(os.Args) > 1 {
		supplierId = os.Args[1]
	}

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()
	RunBookingMatch(supplierId)
	// gocron.Every(1).Hour().Do(func() {
	// 	RunBookingMatch()
	// 	//SetupDerbyHotels()
	// })

	// <-gocron.Start()
}

func RunBookingMatch(supplierId string) {
	if supplierId == "ALL" || supplierId == "all" {
		providers := []int{PROVIDER_EAN, PROVIDER_EANPACKAGE, PROVIDER_HOTELBEDS, PROVIDER_AGODA, PROVIDER_DOTW, PROVIDER_TA, PROVIDER_RESTEL, PROVIDER_HOTELDO, PROVIDER_WEBBEDS, PROVIDER_DERBY, PROVIDER_DOTWPROMO}

		for _, providerId := range providers {
			bookingMatchAction.SupplierBookingMatching(providerId)
		}
	} else {
		id, err := strconv.Atoi(supplierId)
		if err != nil {
			fmt.Printf("Supplier id is not an integer = %s, Error = %s\n\n", supplierId, err.Error())
			return
		}
		bookingMatchAction.SupplierBookingMatching(id)
	}
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}

	//appDB.Close()
}

func Init() {

	conf = config.LoadConfiguration("./config/config.json")
	fmt.Println("Config Load completed")

	fmt.Println("Connecting DB...")
	//appDB = db.New(conf)

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()
	profileRepository := repositoryFactory.CreateProfileRepository()
	profile := profileRepository.Get(1, true)

	bookingMatchAction = action.NewBookingMatchAction(&rrcontext.Context{
		User:              nil,
		Agency:            nil,
		Profile:           profile,
		Request:           nil,
		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	return
}
