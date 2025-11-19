package main

import (
	"fmt"
	"roomres/action"
	"roomres/action/email"
	"roomres/action/loyalty"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"

	"github.com/jasonlvhit/gocron"
	"github.com/jinzhu/gorm"
	"github.com/joho/godotenv"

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

	emailAction *email.EmailAction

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

	gocron.ChangeLoc(utils.GetCompanyLocation())

	emailAction.SendAgentConfirmation(458770, 0, 0)

	return

	//RunStripeResetProcess()

	//SetupDerbyHotels()
	//ProcessDeferredPayments()

	//return

	//ddl := repositoryFactory.CreateCommonRepository().GenerateTableDDL("zoho_agencies")
	//ddl := repositoryFactory.CreateCommonRepository().GenerateTableDDL("zoho_agents")
	//ddl := repositoryFactory.CreateCommonRepository().GenerateTableDDL("zoho_booking_au")
	ddl := repositoryFactory.CreateCommonRepository().GenerateTableDDL("zoho_booking_us")

	fmt.Println(ddl)

	return

	GenerateDeferReport()

	// ProcessDeferredPayments()
	// RefreshLoyaltyStatus()
	// ActiveCampaignUpdate()
	// // //LoadTransferDestinations()
	// // //SetupDerbyHotels()

	// gocron.Every(1).Days().At("06:00").Do(func() {
	// 	ProcessDeferredPayments()
	// 	RefreshLoyaltyStatus()
	// 	ActiveCampaignUpdate()
	// 	//ImportProviderStub()
	// 	//LoadTransferDestinations()
	// })

	// gocron.Every(2).Hours().Do(func() {

	// 	GenerateAgodaBookingMismatchReport()
	// })

	// <-gocron.Start()
}

func GenerateDeferReport() {
	systemReportAction.GenerateDeferBookingsReport()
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

	transferAction = action.NewTransferAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		//Profiles: profiles,
		Profile: profile,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	bookingAction = action.NewBookingAction(&rrcontext.Context{

		User:   nil,
		Agency: repositoryFactory.CreateAgencyRepository().Get(1),

		//Profiles: profiles,
		Profile: profile,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	systemReportAction = action.NewSystemReportAction(&rrcontext.Context{

		User:   nil,
		Agency: repositoryFactory.CreateAgencyRepository().Get(1),

		//Profiles: profiles,
		Profile: profile,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	derbyAction = action.NewDerbyAction(&rrcontext.Context{
		User:              nil,
		Agency:            nil,
		Request:           nil,
		Profile:           profile,
		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	loyaltyAction = loyalty.NewLoyaltyAction(&rrcontext.Context{

		User:   nil,
		Agency: repositoryFactory.CreateAgencyRepository().Get(1),

		//Profiles: profiles,
		//Profile:  profiles[1],

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	itineraryTickerAction = action.NewItineraryTickerAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		Profile: profile,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	emailAction = email.NewEmailAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		Profile: profile,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	return
}
