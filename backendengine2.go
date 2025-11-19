package main

import (
	"fmt"
	"os"
	"roomres/action"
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
	repositoryFactory *repository.RepositoryFactory

	agencyAction          *action.AgencyAction
	loyaltyAction         *loyalty.LoyaltyAction
	transferAction        *action.TransferAction
	bookingAction         *action.BookingAction
	systemReportAction    *action.SystemReportAction
	derbyAction           *action.DerbyAction
	itineraryTickerAction *action.ItineraryTickerAction
	unicaAction           *unicaapi.UnicaApiContentAction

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

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/08/19/2021/roomres_mappings_11de9875-9e66-4b28-93c6-bdee247dd5d0.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/08/26/2021/roomres_mappings_d9c3011c-ccc5-45fa-b7e4-382dcaf731fe.csv")
	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/09/02/2021/roomres_mappings_6e8ddb0f-1818-4098-89c3-815ec43010cf.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/09/16/2021/roomres_mappings_e13233ff-965e-4aaa-b045-2ea58702d49c.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/09/30/2021/roomres_mappings_5a17c295-3c65-4af1-8b4b-f199e3a6dc37.csv")
	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/10/07/2021/roomres_mappings_804bec0d-d13a-47fc-9f5c-abedddcba96e.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/10/28/2021/roomres_mappings_d482640e-2abe-43fb-80e2-bb672a019a97.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/11/15/2021/roomres_mappings_55b8be96-ed60-4c93-ac04-4677a7037281.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/12/06/2021/roomres_mappings_30460a40-918e-4cc1-b61d-9639fe38b085.csv")
	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/12/20/2021/roomres_mappings_39ca494a-4930-4546-9c31-c6f9e2239eef.csv")
	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/01/12/2022/roomres_mappings_f4625db5-63af-403c-bf68-d03455f6360b.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/03/10/2022/roomres_mappings_3caae7dd-f239-4bbf-be73-edeb3493c779.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/05/02/2022/roomres_mappings_a503160e-a393-47b4-aa57-d0170b3706a8.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/05/09/2022/roomres_mappings_47515f2f-f4f4-484d-be63-d2915e4e3a75.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/05/23/2022/roomres_mappings_75eb9505-4b50-475c-b7e3-43f505f68dea.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/05/30/2022/roomres_mappings_bcd98eb7-fa5c-404a-84e0-b14cf1859a5c.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/06/06/2022/roomres_mappings_3b9ddd86-965d-4868-b01c-c5d5f349d396.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/06/14/2022/roomres_mappings_d00cfd13-6cfc-4798-8bea-5ea44f8c2562.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/06/20/2022/roomres_mappings_2363d672-6b76-47d5-a18e-660d219ed946.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/06/27/2022/roomres_mappings_2725b9e1-f494-4221-b7a3-15d5d742186f.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/07/04/2022/roomres_mappings_c7066fb6-e010-4652-9b5c-12bc09476c70.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/07/19/2022/roomres_mappings_b77fb755-6753-4a19-8f69-6813d18c3969.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/07/25/2022/roomres_mappings_8d19c676-7a69-42b2-a963-474183cad6bc.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/08/01/2022/roomres_mappings_f7d4a81a-fad4-45c0-8a28-aa1b13c29add.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/08/08/2022/roomres_mappings_cfdfb38e-13db-4449-8325-ea9faf47da46.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/08/15/2022/roomres_mappings_85f70eb4-3110-48cf-aae7-2a7bde2bfa59.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/08/22/2022/roomres_mappings_d675d62f-b28d-488a-a717-cb31e6ef2c90.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/09/26/2022/roomres_mappings_65780fe0-ed64-4b0e-80a1-068fa334a5f6.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/10/03/2022/roomres_mappings_8ad52adc-e249-4207-903e-0bfeffad0f56.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/10/10/2022/roomres_mappings_68733dcf-6afb-4aee-8a2e-517d785c5ca7.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/10/17/2022/roomres_mappings_847e0101-eb30-4a57-8be0-4081f095af3b.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/10/24/2022/roomres_mappings_cf62cc88-b4af-431e-9af5-34f6c3f14dc1.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/11/01/2022/roomres_mappings_98dd196b-fcaf-43bb-a31c-7c6db6ee641a.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/12/26/2022/roomres_mappings_0980813e-ad52-4baa-8661-5c5c5f317301.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/01/30/2023/roomres_mappings_fa6226ec-525d-4ad7-ab3c-e648527ff81c.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/03/13/2023/roomres_mappings_f81e75f3-a39a-47ef-98d2-463c63f70010.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/06/05/2023/roomres_mappings_a98f1c5b-3525-496a-a828-17c817f16acb.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/08/21/2023/roomres_mappings_c5e48b76-2985-4d8d-b80b-3328232d339b.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/09/11/2023/roomres_mappings_5c6e00d9-00ef-4254-8580-ed00af0cf4e7.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/10/23/2023/roomres_mappings_95075475-e884-46df-91e8-c0c32820585e.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/10/30/2023/roomres_mappings_58761058-4116-4840-9156-4d352f412197.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/01/29/2024/roomres_mappings_a798b5e8-20a8-4ebf-aca3-423edbebbcda.csv")

	//unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/05/02/2024/roomres_mappings_222b80f8-0ecd-4739-bb1a-0476fdeadcfb.csv")

	//CUBA !!!!
	unicaAction.MappingFileRefresh("/ftp/HotelContentExporter_FTPUpload/output/08/02/2024/roomres_mappings_bd5b8e4f-f9a4-4bdb-b6d9-3efb02dda40a.csv")

	// /ftp/HotelContentExporter_FTPUpload/output/08/02/2024

	//  /ftp/HotelContentExporter_FTPUpload/output/05/02/2024

	// /ftp/HotelContentExporter_FTPUpload/output/01/29/2024

	//  /ftp/HotelContentExporter_FTPUpload/output/10/30/2023

	//  /ftp/HotelContentExporter_FTPUpload/output/10/23/2023

	// /ftp/HotelContentExporter_FTPUpload/output/09/11/2023

	// /ftp/HotelContentExporter_FTPUpload/output/08/21/2023

	//  /ftp/HotelContentExporter_FTPUpload/output/06/05/2023

	// /ftp/HotelContentExporter_FTPUpload/output/03/13/2023

	//  /ftp/HotelContentExporter_FTPUpload/output/01/30/2023/roomres_mappings_fa6226ec-525d-4ad7-ab3c-e648527ff81c.csv

	// /ftp/HotelContentExporter_FTPUpload/output/12/26/2022

	// /ftp/HotelContentExporter_FTPUpload/output/11/01

	// /ftp/HotelContentExporter_FTPUpload/output/10/24/2022

	// /ftp/HotelContentExporter_FTPUpload/output/10/17/2022

	// /ftp/HotelContentExporter_FTPUpload/output/10/10/2022

	//  /ftp/HotelContentExporter_FTPUpload/output/10/03/2022

	//  /ftp/HotelContentExporter_FTPUpload/output/09/26/2022

	//  /ftp/HotelContentExporter_FTPUpload/output/08/22/2022

	//  /ftp/HotelContentExporter_FTPUpload/output/08/15/2022

	// /ftp/HotelContentExporter_FTPUpload/output/08/08/2022

	// /ftp/HotelContentExporter_FTPUpload/output/08/01/2022

	// /ftp/HotelContentExporter_FTPUpload/output/07/25/2022

	// /ftp/HotelContentExporter_FTPUpload/output/07/19/2022/roomres_mappings_b77fb755-6753-4a19-8f69-6813d18c3969.csv

	//  /ftp/HotelContentExporter_FTPUpload/output/06/27/2022/roomres_mappings_2725b9e1-f494-4221-b7a3-15d5d742186f.csv

	// /ftp/HotelContentExporter_FTPUpload/output/06/20/2022/roomres_mappings_2363d672-6b76-47d5-a18e-660d219ed946.csv

	// /ftp/HotelContentExporter_FTPUpload/output/06/14/2022

	//  /ftp/HotelContentExporter_FTPUpload/output/06/06/2022/roomres_mappings_3b9ddd86-965d-4868-b01c-c5d5f349d396.csv

	//  /ftp/HotelContentExporter_FTPUpload/output/05/30/2022/roomres_mappings_bcd98eb7-fa5c-404a-84e0-b14cf1859a5c.csv

	// /ftp/HotelContentExporter_FTPUpload/output/05/23/2022/roomres_mappings_75eb9505-4b50-475c-b7e3-43f505f68dea.csv

	// /ftp/HotelContentExporter_FTPUpload/output/05/09/2022

	//  /ftp/HotelContentExporter_FTPUpload/output/05/02/2022/roomres_mappings_a503160e-a393-47b4-aa57-d0170b3706a8.csv

	//  /ftp/HotelContentExporter_FTPUpload/output/03/10/2022/roomres_mappings_3caae7dd-f239-4bbf-be73-edeb3493c779.csv

	// /ftp/HotelContentExporter_FTPUpload/output/01/12/2022/roomres_mappings_f4625db5-63af-403c-bf68-d03455f6360b.csv

	// /ftp/HotelContentExporter_FTPUpload/output/12/20/2021/roomres_mappings_39ca494a-4930-4546-9c31-c6f9e2239eef.csv

	///ftp/HotelContentExporter_FTPUpload/output/12/06/2021/roomres_mappings_30460a40-918e-4cc1-b61d-9639fe38b085.csv

	///ftp/HotelContentExporter_FTPUpload/output/11/15/2021/roomres_mappings_55b8be96-ed60-4c93-ac04-4677a7037281.csv

	//ftp/HotelContentExporter_FTPUpload/output/09/30/2021/roomres_mappings_5a17c295-3c65-4af1-8b4b-f199e3a6dc37.csv

	//roomres_mappings_d9c3011c-ccc5-45fa-b7e4-382dcaf731fe.csv
	//unicaAction.SubmitBookingVerification()
	//unicaAction.SendBookingVerificationFileNotification("VeriifyMappings/072021/18072021.csv")
	//return
	//unicaAction.DownloadMappingFile("/ftp/HotelContentExporter_FTPUpload/output/07/12/2021/mappings.csv")
	//unicaAction.DownloadMappingFile("/ftp/HotelContentExporter_FTPUpload/output/07/29/2021/mappings.csv")
	return

	//RunStripeResetProcess()

	//SetupDerbyHotels()
	//ProcessDeferredPayments()

	//return

	gocron.Every(8).Days().At("08:00").Do(func() {
		RunStripeResetProcess()
		//SetupDerbyHotels()
	})

	GenerateAgodaBookingMismatchReport()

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

func GenerateAgodaBookingMismatchReport() {
	systemReportAction.GenerateAgodaBookingMismatchReport(time.Now(), 60)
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
	profileRepository := repositoryFactory.CreateProfileRepository()
	profiles := profileRepository.Map(true)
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
