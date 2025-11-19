package main

import (
	"fmt"
	"os"
	"roomres/action"
	"roomres/action/bd"
	"roomres/action/loyalty"
	"roomres/providers/providerimport"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strconv"
	"strings"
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
	loyaltyAction         *loyalty.LoyaltyAction
	transferAction        *action.TransferAction
	bookingAction         *action.BookingAction
	bdAction              *bd.BdAction
	systemReportAction    *action.SystemReportAction
	derbyAction           *action.DerbyAction
	itineraryTickerAction *action.ItineraryTickerAction
	itineraryAction       *action.ItineraryAction
	itineraryRangeAction  *action.ItineraryRangeAction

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

	//RunStripeResetProcess()

	//SetupDerbyHotels()
	//ProcessDeferredPayments()

	//return

	// gocron.Every(8).Days().At("08:00").Do(func() {
	// 	RunStripeResetProcess()
	// 	//SetupDerbyHotels()
	// })

	// RefreshRanger()
	// ProcessAgentCancellations()
	// PerformBdJobs()
	// ActiveCampaignUpdate()
	// GenerateDeferReport()
	// GenerateAgodaBookingMismatchReport()

	// ProcessDeferredPayments()
	// //RefreshLoyaltyStatus()
	fmt.Println("here-1")
	LoadTransferDestinations()
	fmt.Println("here-2")
	// //SetupDerbyHotels()

	// UpdateBookingSupplierInfo()

	// gocron.Every(1).Days().At("06:00").Do(func() {
	// 	ProcessDeferredPayments()
	// 	RefreshLoyaltyStatus()
	// 	PerformBdJobs()
	// 	ActiveCampaignUpdate()
	// 	//ImportProviderStub()
	// 	//LoadTransferDestinations()
	// })

	// gocron.Every(12).Hours().Do(func() {

	// 	GenerateDeferReport()
	// 	GenerateAgodaBookingMismatchReport()
	// })

	// gocron.Every(1).Hours().Do(func() {

	// 	ProcessAgentCancellations()
	// })

	// gocron.Every(24).Hours().Do(func() {

	// 	UpdateBookingSupplierInfo()
	// })

	// gocron.Every(4).Hours().Do(func() {

	// 	RefreshRanger()
	// })

	// <-gocron.Start()
}

func main_single() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()

	gocron.ChangeLoc(utils.GetCompanyLocation())

	//LoadTransferDestinations()
	//SetupDerbyHotels()
	ProcessDeferredPayments()
}

func ProcessAgentCancellations() {

	itineraryTickerAction.ProcessAgentCancellationRequests()
}

func RunStripeResetProcess() {

	resetAgenciesStr := strings.Split(os.Getenv("STRIPE_RESET_AGENCIES"), "|")

	resetAgenciesIds := []int{}

	for _, v := range resetAgenciesStr {

		agencyId, _ := strconv.Atoi(v)

		if agencyId > 0 {
			resetAgenciesIds = append(resetAgenciesIds, agencyId)
		}
	}

	agencyAction.ResetStripeByIds(resetAgenciesIds)
}

func RefreshRanger() {

	itineraryRangeAction.RefreshItineraryRanges()
}

func UpdateBookingSupplierInfo() {

	itineraryAction.UpdateBookingInfo([]int{-1, 0})
}

func ProcessDeferredPayments() {

	itineraryTickerAction.ProcessDeferredPayments()
}

func PerformBdJobs() {
	bdAction.UpdateUserStats(time.Now())
}

func GenerateAgodaBookingMismatchReport() {
	systemReportAction.GenerateAgodaBookingMismatchReport(time.Now(), 30)
}

func GenerateDeferReport() {
	systemReportAction.GenerateDeferBookingsReport()
}

func RefreshLoyaltyStatus() {

	loyaltyAction.RefreshLoyaltyStatus()
}

func LoadTransferDestinations() {

	transferAction.LoadDestinations()
}

func SetupDerbyHotels() {
	fmt.Println("SetupDerbyHotels")
	derbyAction.Setup()
}

func ActiveCampaignUpdate() {

	fmt.Println("Starting update process...")
	//update user with whitelist
	//command.UpdateContacts(appDB, conf, "ALL")
	command.UpdateContacts(repositoryFactory.Db, conf, "ALL")

	fmt.Println("Finished")
}

func ImportProviderStub() {
	//get last month
	today := time.Now()
	toDate := today.Format("2006-01-02")
	fromDate := today.AddDate(0, 0, -30).Format("2006-01-02")

	go providerimport.ImportProvider(14, fromDate, toDate)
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

	return
}
