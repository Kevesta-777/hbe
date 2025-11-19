package main

import (
	"fmt"
	"github.com/jinzhu/gorm"
	"github.com/joho/godotenv"
	"roomres/action"
	"roomres/action/content/unicaapi"
	"roomres/action/loyalty"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"

	"log"

	"roomres/api/config"
	//"roomres/api/db"
)

var (
	repositoryFactory *repository.RepositoryFactory

	agencyAction          *action.AgencyAction
	loyaltyAction         *loyalty.LoyaltyAction
	transferAction        *action.TransferAction
	bookingAction         *action.BookingAction
	systemReportAction    *action.SystemReportAction
	derbyAction           *action.DerbyAction
	itineraryTickerAction *action.ItineraryTickerAction
	unicaAction           *unicaapi.UnicaApiContentAction
	reportSystemAction    *action.ReportSystemAction
	loyaltyReportAction   *action.LoyaltyReportAction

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

	/*
		from, _ := time.Parse("2006-01-02", "2016-01-03")
		to, _ := time.Parse("2006-01-02", "2022-05-03")
		for d := from; d.Before(to); d = d.AddDate(0, 1, 0) {
			reportSystemAction.GenerateReport(1, d.Format("2006-01-02"))
			reportSystemAction.GenerateReport(2, d.Format("2006-01-02"))
			reportSystemAction.GenerateReport(3, d.Format("2006-01-02"))
			reportSystemAction.GenerateReport(4, d.Format("2006-01-02"))
		}

	*/

	loyaltyReportAction.GenerateReport(33)

	return

	reportSystemAction.GenerateReport(1, "2024-11-02")
	//reportSystemAction.GenerateReport(2, "2022-05-03")
	reportSystemAction.GenerateReport(3, "2024-11-02")
	//reportSystemAction.GenerateReport(4, "2022-05-03")

	return

}

func Init() {

	conf = config.LoadConfiguration("./config/config.json")
	fmt.Println("Config Load completed")

	fmt.Println("Connecting DB...")
	//appDB = db.New(conf)

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()
	// profileRepository := repositoryFactory.CreateProfileRepository()

	reportSystemAction = action.NewReportSystemAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		//Profiles: profiles,
		//Profile:  profiles[1],

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	loyaltyReportAction = action.NewLoyaltyReportAction(&rrcontext.Context{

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

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}

	//appDB.Close()
}
