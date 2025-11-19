package main

import (
	"fmt"
	"roomres/action"
	"roomres/action/content/unicaapi"
	"roomres/action/loyalty"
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

	agencyAction          *action.AgencyAction
	loyaltyAction         *loyalty.LoyaltyAction
	transferAction        *action.TransferAction
	bookingAction         *action.BookingAction
	systemReportAction    *action.SystemReportAction
	derbyAction           *action.DerbyAction
	itineraryTickerAction *action.ItineraryTickerAction
	unicaAction           *unicaapi.UnicaApiContentAction
	agentAction           *action.AgentAction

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

	//err1 := agentAction.MoveAgentToAnotherAgency(107, 165, 1)
	//err1 := agentAction.MoveAgentToAnotherAgency(41542, 5138, 5128)
	//err1 := agentAction.MoveAgentToAnotherAgency(125078, 5130, 5132)
	//err1 := agentAction.MoveAgentToAnotherAgency(59289, 5131, 3911)
	//err1 := agentAction.MoveAgentToAnotherAgency(13442, 3911, 5132)
	//err1 := agentAction.MoveAgentToAnotherAgency(41543, 5138, 3911)
	//err1 := agentAction.MoveAgentToAnotherAgency(75855, 7882, 5135)
	//err1 := agentAction.MoveAgentToAnotherAgency(126756, 3911, 7882)
	//err1 := agentAction.MoveAgentToAnotherAgency(126754, 3911, 7882)

	//err1 := agentAction.MoveAgentToAnotherAgency(145029, 14605, 13904)
	//err1 := agentAction.MoveAgentToAnotherAgency(145027, 14603, 13904)
	//err1 := agentAction.MoveAgentToAnotherAgency(68737, 9414, 15011)
	//err1 := agentAction.MoveAgentToAnotherAgency(122304, 12772, 595)
	//err1 := agentAction.MoveAgentToAnotherAgency(93886, 11054, 6241)
	//err1 := agentAction.MoveAgentToAnotherAgency(45090, 7730, 15417)

	err1 := agentAction.MoveAgentToAnotherAgency(106723, 11788, 1230)

	fmt.Println(err1)

	return
}

func Init() {

	conf = config.LoadConfiguration("./config/config.json")
	fmt.Println("Config Load completed")

	fmt.Println("Connecting DB...")
	//appDB = db.New(conf)

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()
	profileRepository := repositoryFactory.CreateProfileRepository()
	profiles := profileRepository.Map(true)
	profile := profileRepository.Get(1, true)

	//profiles := repositoryFactory.CreateProfileRepository().List(true)

	agentAction = action.NewAgentAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		//Profiles: profiles,
		Profile: profile,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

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

	unicaAction = unicaapi.NewUnicaApiContentAction(&rrcontext.Context{

		User:   nil,
		Agency: repositoryFactory.CreateAgencyRepository().Get(1),

		Profiles: profiles,
		Profile:  profile,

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

	return
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}

	//appDB.Close()
}
