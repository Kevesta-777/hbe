package main

import (
	"fmt"
	"os"
	"roomres/action"
	"roomres/action/attraction"
	"roomres/action/bd"
	"roomres/action/content/unicaapi"
	"roomres/action/email"
	"roomres/action/hotelprovidercontent"
	"roomres/action/loyalty"
	"roomres/action/margin"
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
	agentAction           *action.AgentAction
	loyaltyAction         *loyalty.LoyaltyAction
	transferAction        *action.TransferAction
	bookingAction         *action.BookingAction
	bdAction              *bd.BdAction
	systemReportAction    *action.SystemReportAction
	derbyAction           *action.DerbyAction
	itineraryTickerAction *action.ItineraryTickerAction
	itineraryAction       *action.ItineraryAction
	attractionAction      *attraction.AttractionAction
	paymentAction         *action.PaymentAction
	marginAction          *margin.MarginAction

	emailAction *email.EmailAction

	hotelFacilityAction   *action.HotelFacilityAction
	hotelCollectionAction *action.HotelCollectionAction

	hotelProviderContentAction *hotelprovidercontent.HotelProviderContentAction

	eventUpsellProcessorAction *action.EventUpsellProcessorAction

	unicaAction *unicaapi.UnicaApiContentAction

	troovoAction *action.TroovoAction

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

	/*
		marginOutput := marginAction.CalculateMargins(&margin.MarginInput{
			ProfileId:          2,
			ProviderId:         3,
			AffiliateProfileId: 18,
			AgencyId:           2394,
			UserId:             93942,
			ProviderCost:       661.30, //527.80,
			GrossProfitOnline:  661.30,
		})

		fmt.Println(marginOutput)

		return

	*/

	/*
		q := eventUpsellProcessorAction.EventScheduleRepository.Get(17)

		fmt.Println(q)

		eventUpsellProcessorAction.ProcessEvent(q)

		return

	*/

	//systemReportAction.GenerateAgodaBookingMismatchReport(time.Now(), 30)

	//SendTroovo()

	// emailAction.SendEmailToArrivia(654700)
	// emailAction.SendEmailToArrivia(654685)
	//emailAction.SendEmailToArrivia(741528)
	//return

	//emailAction.AdminItineraryHoldFailed(4585)
	//update bookings set agency_id = 5128 where user_id = 41542 and agency_id = 5138;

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

	/*
		itinerary := itineraryAction.GetItinerary(4565)

		itinerary = itineraryAction.RecalculateItinerary(itinerary)
		fmt.Println("itinerary_PayByDate====", itinerary.PayByDate)
		return

	*/

	/*
		id
		654700
		654685


				654565

				id
				654443
				654294
				654270
				654237
				654181
				654138
				653965


					id
					651645
					651651
					651914
					652962
					652987
					653362


						652435
						652673
						651454
						651521

	*/

	//unicaAction.ListVerifiedBookingFilesToDownload()

	//SendTroovo()

	// emailAction.SendAgentDeferConfirmation(77921, 280)
	// emailAction.SendAgentAttractionBookingDeferConfirmation(77929, 280)
	// emailAction.SendAgentMultiTourBookingDeferConfirmation(77841, 280, 0)
	// emailAction.SendAgentMultiTourConfirmation(77841, 280, 0)

	// emailAction.AdminItineraryHoldFailed(4585)
	// emailAction.AdminBookingHoldFailed(4575, 78002)
	// emailAction.SendAdminConfirmation(78002, 280, "test", "tester")

	//VerifyWebContentUpdate()

	//loyaltyAction.UpgradeUserTiers()

	// emailAction.SendAgentAttractionConfirmation(77933, 280, 0)
	// emailAction.SendAgentConfirmation(77945, 280, 0)

	//systemReportAction.GenerateGetARoomBookingMismatchReport(time.Now(), 30)

	//hotelCollectionAction.PopulateSearchInfo()

	//paymentAction.StripeOrEnettRefundExecute(228, 10)

	//hotelFacilityAction.ImportDictionaryFromFile("/Users/dmitrymarenkin/Downloads/rapid_dictionary.json")

	//bdAction.CreateDates(3, 2019)
	//bdAction.CreateDates(3, 2020)
	//bdAction.UpdateSupplierHotelPerformance(time.Now().UTC())

	//UpdateAttractionVoucherData()

	//AgencyLogoUpdate()

	//UpdateBookingSupplierInfo()

	//ProcessAgenctCancellations()

	//GenerateDeferReport()

	//RunStripeResetProcess()

	//SetupDerbyHotels()
	//ProcessDeferredPayments()

	//return

	/*
		gocron.Every(8).Days().At("08:00").Do(func() {
			RunStripeResetProcess()
			//SetupDerbyHotels()
		})

		PerformBdJobs()
		//ActiveCampaignUpdate()
		GenerateAgodaBookingMismatchReport()

		ProcessDeferredPayments()
		RefreshLoyaltyStatus()
		// //LoadTransferDestinations()
		// //SetupDerbyHotels()

		gocron.Every(1).Days().At("06:00").Do(func() {
			ProcessDeferredPayments()
			RefreshLoyaltyStatus()
			PerformBdJobs()
			ActiveCampaignUpdate()
			//ImportProviderStub()
			//LoadTransferDestinations()
		})

		gocron.Every(2).Hours().Do(func() {

			GenerateAgodaBookingMismatchReport()
		})

		<-gocron.Start()

	*/

}

func SendTroovo() {

	itinerary := itineraryAction.LoadConfirmedItinerary(397936)

	fmt.Println(len(itinerary.Bookings))

	troovoAction.SendItinerary(itinerary)

}

func VerifyWebContentUpdate() {

	//var hotelContent = hotelProviderContentAction.GetWebsiteContent(18, fmt.Sprintf("rap_%s", "15859810"))
	var hotelContent = hotelProviderContentAction.GetWebsiteContent(18, fmt.Sprintf("rap_%s", "1161237"))

	hotelProviderContentAction.UpdateHotelRecord(18, hotelContent)

	fmt.Println(hotelContent)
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

func GenerateDeferReport() {
	systemReportAction.GenerateDeferBookingsReport()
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

func ProcessDeferredPayments() {

	itineraryTickerAction.ProcessDeferredPayments()
}

func UpdateBookingSupplierInfo() {

	//itineraryAction.UpdateBookingInfoByBookingId(74090)
	//itineraryAction.UpdateBookingInfoByBookingId(74089)
	//itineraryAction.UpdateBookingInfoByBookingId(74088)

	//itineraryAction.UpdateBookingInfoByBookingId(241142)
	//itineraryAction.UpdateBookingInfoByBookingId(230233)

	itineraryAction.UpdateBookingInfoByBookingId(236027)
	itineraryAction.UpdateBookingInfoByBookingId(150734)

	//itineraryAction.UpdateBookingInfoByBookingId(221231)
	//itineraryAction.UpdateBookingInfoByBookingId(226673)
	//itineraryAction.UpdateBookingInfoByBookingId(225151)
	//itineraryAction.UpdateBookingInfoByBookingId(242231)

	//221231, 226673, 225151, 242231

	itineraryAction.UpdateBookingInfo([]int{-1, 0})
}

func ProcessAgenctCancellations() {

	itineraryTickerAction.ProcessAgentCancellationRequests()
}

func PerformBdJobs() {
	bdAction.UpdateUserStats(time.Now())
}

func GenerateAgodaBookingMismatchReport() {
	systemReportAction.GenerateAgodaBookingMismatchReport(time.Now(), 30)
}

func RefreshLoyaltyStatus() {

	loyaltyAction.RefreshLoyaltyStatus()
}

func LoadTransferDestinations() {

	transferAction.LoadDestinations()
}

func AgencyLogoUpdate() {

	agencyRepository := repositoryFactory.CreateAgencyRepository()

	agencySettings := agencyRepository.GetSettings(1)

	agencySettings.AgencyLogo.Url = "https://content-room-res.s3-ap-southeast-2.amazonaws.com/TMA_Logo_landscape_CMYK.jpg"

	agencySettings = agencyRepository.UpdateSettings(agencySettings, agencySettings.AgencyLogo)

	fmt.Println(agencySettings.SettingsJson)

	agencyRepository.UpdateAgencySettings(1, agencySettings)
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
	//repositoryFactoryLog := repository.NewRepositoryFactoryByName("LOG")
	profileRepository := repositoryFactory.CreateProfileRepository()
	profile := profileRepository.Get(1, true)
	profiles := profileRepository.Map(true)

	//profiles := repositoryFactory.CreateProfileRepository().List(true)

	marginAction = margin.NewMarginAction(&rrcontext.Context{

		User:   nil,
		Agency: repositoryFactory.CreateAgencyRepository().Get(1),

		//Profiles: profiles,
		Profile: profile,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	},
	)

	eventUpsellProcessorAction = action.NewEventUpsellProcessorAction(
		&rrcontext.Context{

			User:   nil,
			Agency: repositoryFactory.CreateAgencyRepository().Get(1),

			//Profiles: profiles,
			Profile: profile,

			Request: nil,

			RepositoryFactory: repositoryFactory,
			Log:               utils.CreateRootLogScope(),
		},
	)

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
		Profile: profile,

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

	attractionAction = attraction.NewAttractionAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		Profile: profile,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	hotelFacilityAction = action.NewHotelFacilityAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		Profile: profile,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	paymentAction = action.NewPaymentAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		Profile: profile,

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

	hotelProviderContentAction = hotelprovidercontent.NewHotelProviderContentAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		Profile: profile,

		Request: nil,

		RepositoryFactory: repositoryFactory,
	})

	troovoAction = action.NewTroovoAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		Profile: profile,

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

	emailAction = email.NewEmailAction(
		&rrcontext.Context{

			User:   nil,
			Agency: repositoryFactory.CreateAgencyRepository().Get(1),

			//Profiles: profiles,
			Profile: profile,

			Request: nil,

			RepositoryFactory: repositoryFactory,
			Log:               utils.CreateRootLogScope(),
		},
	)

	return
}

func UpdateAttractionVoucherData() {

	attractionAction.UpdateNotesAndResetCommentsByActivityCodes(
		[]string{"E-E10-A0CSNO0711"},
		`
<b><u>Day 1 - Saturday</u></b><br/>
<br/>
<b>Activity:</b> Walter Peak Gourmet BBQ Dining Highlights<br/>
<b>Duration:</b> 4 hours<br/>
<b>Start/Opening time:</b> 12.00pm (Midday)<br/> 
<b>Meeting point:</b> Real Journeys Visitor Centre. Steamer Wharf, 88 Beach Street. Queenstown<br/> 
<b>Endpoint:</b> Same as the departure point<br/>
<b>Meeting point instructions:</b> Please confirm the final departure time with Real Journeys 24 hours prior<br/>
<b>Phone:</b> +64 3 249 6000. Freephone: NZ: 0800 65 65 01 /Australia: 1800 65 65 01.<br/>
<b>Email:</b> contact@realjourneys.co.nz<br/>
<b>Inclusions:</b> Freshly made gourmet buffet BBQ lunch at Colonel's Homestead. Farm demonstration. Cruise on board the vintage steamship TSSEarnslaw<br/> 
<b>Exclusions:</b> Drinks; gratuities<br/>
<b>Mandatory instructions:</b> Please contact Real Journeys to confirm times and pick up location<br/> 
<b>Supplier name:</b> Real Journeys<br/>
<b>Supplier emergency phone:</b> +64 32498630 / +64 0800346767 (7:30 am - 8pm)<br/> 
<b>Voucher type:</b> Printed Voucher. Print and bring the voucher to enjoy the activity Recommendations: If you are prone to motion sickness, please take any necessary precautions. Consult a medical professional before taking anymedication. You should wear warm clothing and comfortable walking shoes. Infants 0 - 4 years carried free of charge but MUST be added to your booking<br/> 
<br/>
<b>Description</b>
Enjoy the freshly made gourmet buffet BBQ lunch at Colonel's HomesteadWatch the farm demonstration or explore the beautiful gardensIncludes return cruise on board the vintage steamship TSS Earnslaw to/from Walter Peak High Country FarmFor a dining experience like no other, cruise across Lake Wakatipu on the iconic TSS Earnslaw and discover Queenstown’s incomparable fine dining destination.Cruise aboard the historic TSS Earnslaw across to Walter Peak High Country Farm. Once at the lakeside Colonel’s Homestead Restaurant savor the delicious aromas as our chef has the best of local produce sizzling away on the grill.Overlooking Lake Wakatipu and Queenstown's alpine scenery, the Colonel’s Homestead at Walter Peak High Country Farm is the perfect place to spend a few hours. Its colonial architecture and sweeping grounds evoke the elegance of a bygone era.Our lunch menu has been refreshed with the introduction of our new executive chef. They’ve enhanced the seasonal menu with new salads,vegetables and a variety of succulent meats cooked on the wood-fired BBQ. We do not offer fish for lunch, but vegetarian options are available and there are delectable desserts to make room for too .An entertaining farm demonstration is also included or you can explore the beautiful lakeside gardens
<br/>
<br/>
<b><u>Day 2 - Sunday</u></b><br/>
<br/>
<b>Activity:</b> Doubtful Sound Wilderness CruiseHighlights<br/>
<b>Duration:</b> 13 hours<br/>
<b>Start/Opening time:</b>  730am, although opening times may vary please ensure you reconfirm 24hours prior.<br/>
<b>Meeting point:</b> Real Journeys Visitor Centre. Steamer Wharf, 88 Beach Street. Queenstown<br/>
<b>Endpoint:</b> Same as the departure point<br/>
<b>Meeting point instructions:</b> Please confirm the final departure time with Real Journeys 24 hours prior<br/>
<b>Phone:</b> +64 3 249 6000. Freephone: NZ: 0800 65 65 01 /Australia: 1800 65 65 01.<br/>
<b>Email:</b> contact@realjourneys.co.nz<br/>
<b>Inclusions:</b> Coffee, Tea, Guide, boat ride<br/>
<b>Exclusions:</b>  Gratuities<br/>
<b>Mandatory instructions:</b> Please contact Real Journeys to confirm times and pick up location<br/>
<b>Supplier name:</b> Real Journeys<br/>
<b>Supplier emergency phone:</b> +64 32498630 / +64 0800346767 (7:30 am - 8pm)<br/>
<b>Voucher type:</b> Printed Voucher. Print and bring the voucher to enjoy the activity<br/>
<b>Recommendations:</b> If you are prone to motion sickness, please take any necessary precautions. Consult a medical professional before taking any medication. You should wear warm clothing and comfortable walking shoes. Infants 0 - 4 years carried free of charge but MUST be added to your booking<br/>
<br/>
<b>Description</b><br/>
Coach trip through Fiordland’s rainforest and over Wilmot PassOur dedicated nature guide will let you know all about the region's flora and fauna. Snacks are available on board (cash only). Complimentary tea and coffee is available. Licensed bar on board (extra cost, cash only). Doubtful Sound is a beautiful fiord; three times longer than Milford Sound, with twisting arms, it has a surface area ten times larger. With its rugged peaks, verdant rainforest and twisting, hidden inlets, Doubtful Sound will take your breath away. There’s no direct road access, so the only way you can to get to Doubtful Sound is a cruise across the picturesque Lake Manapouri, followed by a bus trip over Wilmot Pass - New Zealand's most expensive (and majestic) road. We’ll pause along the way to experience the dense Fiordland rainforest and view Doubtful Sound glistening below. This isolation makes this fiord a very special place, only those in the know get to see. Once you arrive, you will board the Fiordland Navigator for a 3 hour (approximately) cruise on Doubtful Sound - a spectacular pristine fiord. During the cruise, our knowledgeable and friendly nature guides will share with you their passion for the region. They’re always ready to answer questions, point out landmarks and provide all the information about the varied wildlife you may see, including dolphins, fur seals and the rare Fiordland crested penguin.
`)

}
