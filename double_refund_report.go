package main

import (
	"fmt"
	"roomres/action"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"

	"github.com/jinzhu/gorm"
	"github.com/joho/godotenv"

	"log"

	"roomres/api/config"
	//"roomres/api/db"
)

var (
	repositoryFactory *repository.RepositoryFactory

	bookingAction     *action.BookingAction
	agencyAction     *action.AgencyAction

	appDB *gorm.DB
	conf  *config.Config
)

func main() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()

	//gocron.ChangeLoc(utils.GetCompanyLocation())

	//TestBookingReport()
	bookingAction.ListDoubleRefundBookings("2020-07-01", "2020-08-01")
}


func TestBookingReport() {

	booking := bookingAction.BookingRepository.Get(234626)

	result := bookingAction.IsDoubleRefund(booking.BookingDetails.Notes)

	fmt.Println(result)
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

	//profiles := repositoryFactory.CreateProfileRepository().List(true)

	agencyAction = action.NewAgencyAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		//Profiles: profiles,
		//Profile:  profiles[1],

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	bookingAction = action.NewBookingAction(&rrcontext.Context{

		User:   nil,
		Agency: repositoryFactory.CreateAgencyRepository().Get(1),

		Profile: profile,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	return
}
