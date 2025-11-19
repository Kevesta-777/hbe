package main

import (
	"fmt"
	"github.com/jinzhu/gorm"
	"github.com/joho/godotenv"
	"log"
	"roomres/action"
	"roomres/api/config"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	//"roomres/api/db"
)

var (
	repositoryFactory         *repository.RepositoryFactory
	repositoryFactoryLog      *repository.RepositoryFactory
	payableInvoiceGroupAction *action.PayableInvoiceGroupAction
	appDB                     *gorm.DB
	conf                      *config.Config

	// agencyAction              *action.AgencyAction
	// loyaltyAction             *loyalty.LoyaltyAction
	// transferAction            *action.TransferAction
	// bookingAction             *action.BookingAction
	// bdAction                  *bd.BdAction
	// systemReportAction        *action.SystemReportAction
	// derbyAction               *action.DerbyAction
	// itineraryTickerAction     *action.ItineraryTickerAction
	// itineraryAction           *action.ItineraryAction
	// attractionAction          *attraction.AttractionAction
	// paymentAction         	  *action.PaymentAction
)

func main() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()

	payableInvoiceGroupAction.GeneratePOAInvoices(utils.ConvertISOStringToDateYYYMMDD("2023-08-14"))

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
	// repositoryFactoryLog := repository.NewRepositoryFactoryByName("LOG")
	// profileRepository := repositoryFactory.CreateProfileRepository()
	// profile := profileRepository.Get(1, true)

	payableInvoiceGroupAction = action.NewPayableInvoiceGroupAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		//Profiles: profiles,
		// Profile: profile,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})
	return
}
