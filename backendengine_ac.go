package main

import (
	"fmt"
	"roomres/action"
	"roomres/action/bd"
	"roomres/action/content/unicaapi"
	"roomres/action/loyalty"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"time"

	"github.com/jasonlvhit/gocron"
	"github.com/jinzhu/gorm"
	"github.com/joho/godotenv"

	"log"

	"roomres/api/command"
	"roomres/api/config"
	//"roomres/api/db"
)

var (
	repositoryFactory    *repository.RepositoryFactory
	repositoryFactoryLog *repository.RepositoryFactory

	agencyAction          *action.AgencyAction
	agentAction           *action.AgentAction
	loyaltyAction         *loyalty.LoyaltyAction
	transferAction        *action.TransferAction
	bookingAction         *action.BookingAction
	bdAction              *bd.BdAction
	systemReportAction    *action.SystemReportAction
	derbyAction           *action.DerbyAction
	itineraryTickerAction *action.ItineraryTickerAction
	itineraryAction       *action.ItineraryAction
	itineraryRangeAction  *action.ItineraryRangeAction
	unicaAction           *unicaapi.UnicaApiContentAction
	hotelCollectionAction *action.HotelCollectionAction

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

	//RunStripeResetProcess()

	//SetupDerbyHotels()
	//ProcessDeferredPayments()

	//return

	ActiveCampaignUpdate()

	gocron.ChangeLoc(utils.GetCompanyLocation())

	gocron.Every(1).Days().At("05:00").Do(func() {
		//ProcessDeferredPaymentsToCancel()
		//ProcessDeferredPayments()
		//RefreshLoyaltyStatus()
		//PerformBdJobs()
		fmt.Println("ActiveCampaignUpdate->", time.Now().String())
		ActiveCampaignUpdate()
		fmt.Println("ActiveCampaignUpdate<-", time.Now().String())
		//ImportProviderStub()
		//LoadTransferDestinations()
	})

	<-gocron.Start()
}

func ActiveCampaignUpdate() {

	fmt.Println("Starting update process...")
	//update user with whitelist
	//command.UpdateContacts(appDB, conf, "ALL")
	command.UpdateContacts(repositoryFactory.Db, conf, "ALL")

	fmt.Println("Finished")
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
	repositoryFactoryLog := repository.NewRepositoryFactoryByName("LOG")
	profileRepository := repositoryFactory.CreateProfileRepository()
	profile := profileRepository.Get(1, true)

	profiles := repositoryFactory.CreateProfileRepository().Map(true)

	agencyAction = action.NewAgencyAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		//Profiles: profiles,
		//Profile:  profiles[1],

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	agentAction = action.NewAgentAction(&rrcontext.Context{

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

	bdAction = bd.NewBdAction(&rrcontext.Context{

		User:   nil,
		Agency: repositoryFactory.CreateAgencyRepository().Get(1),

		//Profiles: profiles,
		Profile: profile,

		Request: nil,

		RepositoryFactory:    repositoryFactory,
		RepositoryFactoryLog: repositoryFactoryLog,
		Log:                  utils.CreateRootLogScope(),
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

	itineraryAction = action.NewItineraryAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		Profile: profile,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	itineraryRangeAction = action.NewItineraryRangeAction(&rrcontext.Context{
		User:              repositoryFactory.CreateUserRepository().Get(503),
		Agency:            repositoryFactory.CreateAgencyRepository().Get(1),
		Profile:           profile,
		Profiles:          profiles,
		Request:           nil,
		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	unicaAction = unicaapi.NewUnicaApiContentAction(&rrcontext.Context{

		User:   nil,
		Agency: repositoryFactory.CreateAgencyRepository().Get(1),

		Profiles: profiles,
		Profile:  profile,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	hotelCollectionAction = action.NewHotelCollectionAction(
		&rrcontext.Context{

			User:   nil,
			Agency: nil,

			Profile: profile,

			Request: nil,

			RepositoryFactory: repositoryFactory,
			Log:               utils.CreateRootLogScope(),
		})

	return
}
