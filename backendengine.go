package main

import (
	"fmt"
	"os"
	"roomres/action"
	"roomres/action/bd"
	"roomres/action/content/unicaapi"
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

	agencyAction                       *action.AgencyAction
	agentAction                        *action.AgentAction
	loyaltyAction                      *loyalty.LoyaltyAction
	transferAction                     *action.TransferAction
	bookingAction                      *action.BookingAction
	bdAction                           *bd.BdAction
	systemReportAction                 *action.SystemReportAction
	derbyAction                        *action.DerbyAction
	itineraryTickerAction              *action.ItineraryTickerAction
	itineraryAction                    *action.ItineraryAction
	itineraryRangeAction               *action.ItineraryRangeAction
	unicaAction                        *unicaapi.UnicaApiContentAction
	hotelCollectionAction              *action.HotelCollectionAction
	fitruumsReconciliationReportAction *action.FitruumsReconciliationReportAction
	eventSchedulerAction               *action.EventSchedulerAction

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

	//systemReportAction.GenerateDotwBookingMismatchReport(time.Now(), 30)
	//systemReportAction.GenerateDotwPromoBookingMismatchReport(time.Now(), 30)

	//systemReportAction.GenerateWebbedsBookingMismatchReport(time.Now(), 30)

	//systemReportAction.GenerateHotelbedsBookingMismatchReport(time.Now(), 30)

	//RefreshLoyaltyStatus()

	//loyaltyAction.AutoExtension()
	//bdAction.UpdateUserStatsBookings(time.Now())

	loyaltyAction.RefreshSegmentHistoryAction()
	loyaltyAction.ApplyLoyaltyTierChanges()
	loyaltyAction.ApplyBehaviouralTierChanges()
	loyaltyAction.ApplyBookingsToNextTierChanges()

	ProcessDeferredPaymentsToCancelPyByDate()

	PerformBdJobs()

	ProcessDeferredPaymentsToCancel()

	//UpgradeTierLevels()
	UpdateBookingSupplierInfo()
	DownloadVerifiedBookings()
	RefreshLoyaltyStatus()
	PopulateSearchInfo()

	//ProcessAgentCancellations()
	UpdateUserBookingStatsAll()
	UpdateAgencyBookings3MonthsCounters()
	UpdateUserQuoteCounters()
	RefreshRanger()
	//ActiveCampaignUpdate()
	GenerateDeferReport()
	GenerateBookingMismatchReport()

	//ProcessDeferredPayments()
	//RefreshLoyaltyStatus()
	// //LoadTransferDestinations()
	// //SetupDerbyHotels()

	//UpdateBookingSupplierInfo()

	gocron.ChangeLoc(utils.GetCompanyLocation())

	gocron.Every(8).Days().At("08:00").Do(func() {

		fmt.Println("RunStripeResetProcess->", time.Now().String())
		RunStripeResetProcess()
		fmt.Println("RunStripeResetProcess<-", time.Now().String())
		//SetupDerbyHotels()
	})

	gocron.Every(14).Days().At("10:00").Do(func() {

		fmt.Println("PopulateSearchInfo->", time.Now().String())
		PopulateSearchInfo()
		fmt.Println("PopulateSearchInfo<-", time.Now().String())
		//SetupDerbyHotels()
	})

	gocron.Every(1).Days().At("06:00").Do(func() {

		fmt.Println("ProcessActiveEvents->", time.Now().String())
		ProcessActiveEvents()
		fmt.Println("ProcessActiveEvents<-", time.Now().String())

		//fmt.Println("UpgradeTierLevels->", time.Now().String())
		//UpgradeTierLevels()
		//fmt.Println("UpgradeTierLevels<-", time.Now().String())

		fmt.Println("loyaltyAction.ApplyLoyaltyTierChanges->", time.Now().String())
		loyaltyAction.ApplyLoyaltyTierChanges()
		fmt.Println("loyaltyAction.ApplyLoyaltyTierChanges<-", time.Now().String())

		fmt.Println("loyaltyAction.ApplyBehaviouralTierChanges->", time.Now().String())
		loyaltyAction.ApplyBehaviouralTierChanges()
		fmt.Println("loyaltyAction.ApplyBehaviouralTierChanges<-", time.Now().String())

		fmt.Println("loyaltyAction.ApplyBookingsToNextTierChanges->", time.Now().String())
		loyaltyAction.ApplyBookingsToNextTierChanges()
		fmt.Println("loyaltyAction.ApplyBookingsToNextTierChanges<-", time.Now().String())

		fmt.Println("loyaltyAction.CalculateManualConfirmedBooking->", time.Now().String())
		loyaltyAction.CalculateManualConfirmedBooking()
		fmt.Println("loyaltyAction.CalculateManualConfirmedBooking<-", time.Now().String())

		fmt.Println("ProcessDeferredPaymentsToCancel->", time.Now().String())
		ProcessDeferredPaymentsToCancel()
		fmt.Println("ProcessDeferredPaymentsToCancel<-", time.Now().String())

		//ProcessDeferredPayments()

		fmt.Println("RefreshLoyaltyStatus->", time.Now().String())
		RefreshLoyaltyStatus()
		fmt.Println("RefreshLoyaltyStatus<-", time.Now().String())

		fmt.Println("PerformBdJobs->", time.Now().String())
		PerformBdJobs()
		fmt.Println("PerformBdJobs<-", time.Now().String())

		fmt.Println("loyaltyAction.RefreshSegmentHistoryAction->", time.Now().String())
		loyaltyAction.RefreshSegmentHistoryAction()
		fmt.Println("loyaltyAction.RefreshSegmentHistoryAction<-", time.Now().String())

		//ActiveCampaignUpdate()
		//ImportProviderStub()
		//LoadTransferDestinations()
	})

	/*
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

	*/

	gocron.Every(1).Days().At("04:00").Do(func() {

		fmt.Println("fitruumsReconciliationReportAction.SentFitruumsReconciliationReport->", time.Now().String())
		fitruumsReconciliationReportAction.SentFitruumsReconciliationReport(time.Now())
		fmt.Println("fitruumsReconciliationReportAction.SentFitruumsReconciliationReport<-", time.Now().String())
	})

	gocron.Every(1).Days().At("03:00").Do(func() {

		fmt.Println("unicaAction.SubmitBookingVerification->", time.Now().String())
		unicaAction.SubmitBookingVerification()
		fmt.Println("unicaAction.SubmitBookingVerification<-", time.Now().String())
	})

	gocron.Every(12).Hours().Do(func() {

		fmt.Println("GenerateDeferReport->", time.Now().String())
		GenerateDeferReport()
		fmt.Println("GenerateDeferReport<-", time.Now().String())

		fmt.Println("GenerateAgodaBookingMismatchReport->", time.Now().String())
		GenerateBookingMismatchReport()
		fmt.Println("GenerateAgodaBookingMismatchReport<-", time.Now().String())
	})

	/*
		gocron.Every(1).Hours().Do(func() {

			fmt.Println("ProcessAgentCancellations->", time.Now().String())
			ProcessAgentCancellations()
			fmt.Println("ProcessAgentCancellations<-", time.Now().String())
		})

	*/

	gocron.Every(24).Hours().Do(func() {

		fmt.Println("UpdateBookingSupplierInfo->", time.Now().String())
		UpdateBookingSupplierInfo()
		fmt.Println("UpdateBookingSupplierInfo<-", time.Now().String())

		fmt.Println("DownloadVerifiedBookings->", time.Now().String())
		DownloadVerifiedBookings()
		fmt.Println("DownloadVerifiedBookings<-", time.Now().String())
	})

	gocron.Every(4).Hours().Do(func() {

		fmt.Println("RefreshRanger->", time.Now().String())
		RefreshRanger()
		fmt.Println("RefreshRanger<-", time.Now().String())
	})

	gocron.Every(4).Hours().Do(func() {

		fmt.Println("ProcessDeferredPaymentsToCancelPyByDate->", time.Now().String())
		ProcessDeferredPaymentsToCancelPyByDate()
		fmt.Println("ProcessDeferredPaymentsToCancelPyByDate<-", time.Now().String())

		fmt.Println("UpdateAgencyBookings3MonthsCounters->", time.Now().String())
		UpdateAgencyBookings3MonthsCounters()
		fmt.Println("UpdateAgencyBookings3MonthsCounters<", time.Now().String())

		fmt.Println("UpdateUserQuoteCounters->", time.Now().String())
		UpdateUserQuoteCounters()
		fmt.Println("UpdateUserQuoteCounters<-", time.Now().String())

		fmt.Println("UpdateUserBookingStatsAll->", time.Now().String())
		UpdateUserBookingStatsAll()
		fmt.Println("UpdateUserBookingStatsAll<-", time.Now().String())
	})

	<-gocron.Start()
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

func DownloadVerifiedBookings() {
	unicaAction.ListVerifiedBookingFilesToDownload()
}

func ProcessAgentCancellations() {

	itineraryTickerAction.ProcessAgentCancellationRequests()
}

func UpgradeTierLevels() {
	//loyaltyAction.UpgradeUserTiers()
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

func ProcessActiveEvents() {
	eventSchedulerAction.ProcessActiveEvents(utils.GetCurrentLocalCompanyTime())
}

func UpdateBookingSupplierInfo() {

	itineraryAction.UpdateBookingInfo([]int{-1, 0})
}

func UpdateUserQuoteCounters() {
	agentAction.UpdateUserQuoteCounters()
}

func UpdateUserBookingStatsAll() {
	agentAction.UpdateUserBookingStatsAll()
}

func UpdateAgencyBookings3MonthsCounters() {
	agencyAction.UpdateAgencyBookings3MonthsCounters()
}

func ProcessDeferredPaymentsToCancelPyByDate() {
	itineraryTickerAction.ProcessDeferredPaymentsToCancelPyByDate()
}

func ProcessDeferredPaymentsToCancel() {

	itineraryTickerAction.ProcessDeferredPaymentsToCancel()
}

func ProcessDeferredPayments() {

	itineraryTickerAction.ProcessDeferredPayments()
}

func PerformBdJobs() {
	bdAction.UpdateUserStats(time.Now())
	bdAction.UpdateUserStatsBookings(time.Now())
}

func PopulateSearchInfo() {

	hotelCollectionAction.PopulateSearchInfo()
}

func GenerateBookingMismatchReport() {
	systemReportAction.GenerateAgodaBookingMismatchReport(time.Now(), 30)
	systemReportAction.GenerateGetARoomBookingMismatchReport(time.Now(), 30)
	systemReportAction.GenerateDidaBookingMismatchReport(time.Now(), 30)
	systemReportAction.GenerateDotwBookingMismatchReport(time.Now(), 30)
	systemReportAction.GenerateDotwPromoBookingMismatchReport(time.Now(), 30)
	systemReportAction.GenerateWebbedsBookingMismatchReport(time.Now(), 30)
	systemReportAction.GenerateHotelbedsBookingMismatchReport(time.Now(), 30)
}

func GenerateDeferReport() {
	systemReportAction.GenerateDeferBookingsReport()
}

func RefreshLoyaltyStatus() {

	loyaltyAction.AutoExtension()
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

	fitruumsReconciliationReportAction = action.NewFitruumsReconciliationReportAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		//Profiles: profiles,
		Profile: profile,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	eventSchedulerAction = action.NewEventSchedulerAction(&rrcontext.Context{
		User:              nil,
		Agency:            nil,
		Profile:           profile,
		Profiles:          profiles,
		Request:           nil,
		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	return
}
