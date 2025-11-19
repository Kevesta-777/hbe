package main

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"os"
	"roomres/action"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"roomres/zoho_lib/doc"
	"strconv"
	"strings"
	"time"

	"github.com/go-errors/errors"
	"github.com/joho/godotenv"

	"github.com/jasonlvhit/gocron"
)

var (
	repositoryFactory *repository.RepositoryFactory

	tickers       []*time.Ticker
	tickerActions []func()
)

var docUploader *doc.DocUploader = nil

func main() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()

	if len(os.Args) > 1 {
		GenerateByCommand(os.Args[1])

		return
	}

	/*

		GenerateAndPublishReportZohoDoc("zoho-agencies-all", "Agencies", GenerateFileName("AgencyData{{CURRENTDATE}}-ALL.csv"))
		GenerateAndPublishReportZohoDoc("zoho-agents-all", "Agents", GenerateFileName("AgentsData{{CURRENTDATE}}-ALL.csv"))
		GenerateAndPublishReportZohoDoc("zoho-bookings-au-all", "Bookings", GenerateFileName("AUSBookingsData{{CURRENTDATE}}-ALL.csv"))
		GenerateAndPublishReportZohoDoc("zoho-bookings-us-all", "Bookings", GenerateFileName("USABookingsData{{CURRENTDATE}}-ALL.csv"))

	*/

	/*

		GenerateAndPublishReportZohoDoc("rr-agencies", "RoomResReports", GenerateFileName("AgencyData{{CURRENTDATE}}.csv"))
		GenerateAndPublishReportZohoDoc("rr-agents", "RoomResReports", GenerateFileName("AgentsData{{CURRENTDATE}}.csv"))
		GenerateAndPublishReportZohoDoc("rr-bookings-au", "RoomResReports", GenerateFileName("AUSBookingsData{{CURRENTDATE}}.csv"))
		GenerateAndPublishReportZohoDoc("rr-bookings-us", "RoomResReports", GenerateFileName("USABookingsData{{CURRENTDATE}}.csv"))
	*/

	/*

		GenerateAndPublishReportZohoDoc("zoho-agencies", "Agencies", GenerateFileName("AgencyData{{CURRENTDATE}}_test1.csv"))
		GenerateAndPublishReportZohoDoc("zoho-agents", "Agents", GenerateFileName("AgentsData{{CURRENTDATE}}_test1.csv"))
		GenerateAndPublishReportZohoDoc("zoho-bookings-au", "Bookings", GenerateFileName("AUSBookingsData{{CURRENTDATE}}_test1.csv"))
		GenerateAndPublishReportZohoDoc("zoho-bookings-us", "Bookings", GenerateFileName("USABookingsData{{CURRENTDATE}}_test1.csv"))

	*/

	/*
		GenerateAndPublishReport("zoho-bookings-au", "room-res-test", "bookings-au-bcf520dfbbd5ec773ab784368ae532ba")
		GenerateAndPublishReport("zoho-bookings-us", "room-res-test", "bookings-us-724ae27325b0106b6c1c01cb8037826a")
		GenerateAndPublishReport("zoho-agents", "room-res-test", "agents-2a6742e425bf8eec9413be44b4ca2081")
		GenerateAndPublishReport("zoho-agencies", "room-res-test", "agencies-ff7e5699cb8db4765ddc469acdb2e1c0")
	*/

	/*
		GenerateAndPublishReport("zoho-bookings-au", "room-res-test", "bookings-au-bcf520dfbbd5ec773ab784368ae532ba_test")
		GenerateAndPublishReport("zoho-bookings-us", "room-res-test", "bookings-us-724ae27325b0106b6c1c01cb8037826a_test")
		GenerateAndPublishReport("zoho-agents", "room-res-test", "agents-2a6742e425bf8eec9413be44b4ca2081_test")
		GenerateAndPublishReport("zoho-agencies", "room-res-test", "agencies-ff7e5699cb8db4765ddc469acdb2e1c0_test")
	*/

	gocron.ChangeLoc(utils.GetCompanyLocation())

	gocron.Every(1).Day().At("10:50").Do(func() {

		fmt.Printf("test event 10:50 \n")
	})

	gocron.Every(1).Day().At("10:55").Do(func() {

		fmt.Printf("test event 10:55 \n")
	})

	gocron.Every(1).Day().At("11:00").Do(func() {

		fmt.Printf("test event 11:00 \n")
	})

	gocron.Every(1).Day().At("00:30").Do(func() {

		fmt.Println("ZOHO real event 00:30", time.Now().UTC())

		//GenerateZoho()
		//GenerateZohoFull()
	})

	gocron.Every(1).Day().At("04:30").Do(func() {

		fmt.Println("RR real event 04:30", time.Now().UTC())

		GenerateRoomRes()
	})

	//failed-cancellations

	/*gocron.Every(1).Second().Do(func() {

		fmt.Print("Test Test")
	})*/

	<-gocron.Start()

	//time.Sleep(1000000 * time.Hour)
}

func GenerateByCommand(commandText string) {

	switch strings.ToUpper(commandText) {

	case "ZOHO":
		GenerateZoho()
	case "ZOHOTEST":
		GenerateZohoTest()
	case "ZOHOFULL":
		GenerateZohoFull()
	case "ROOMRES":

		if len(os.Args) > 3 {

			fmt.Println(os.Args[2], os.Args[3])

			GenericReport(os.Args[2], os.Args[3])

		} else {
			GenerateRoomRes()
		}
	case "ROOMRESLOCAL":

		if len(os.Args) > 3 {

			fmt.Println(os.Args[2], os.Args[3])

			GenerateAndPublishReportLocalFile(os.Args[2], os.Args[3])
		}
	}

}

func GenerateZoho() {
	docUploader = doc.NewDocUploaderProvider(os.Getenv("ZOHO_CLIENT_ID"), os.Getenv("ZOHO_CLIENT_SECRET"), os.Getenv("ZOHO_REFRESH_TOKEN"), os.Getenv("ZOHO_ROOT_FOLDER_ID"))
	err := docUploader.RefreshAuthToken()
	if err != nil {
		fmt.Printf("RefreshAuthToken : %+v\n", err)
	}

	GenerateAndPublishReportZohoDoc("zoho-agencies", "Agencies", GenerateFileName("AgencyData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("zoho-agents", "Agents", GenerateFileName("AgentsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("zoho-bookings-au", "Bookings", GenerateFileName("AUSBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("zoho-bookings-us", "Bookings", GenerateFileName("USABookingsData{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("zoho-bookings-au-dest", "Bookings", GenerateFileName("AUSBookingsData{{CURRENTDATE}}-dest.csv"))
	GenerateAndPublishReportZohoDoc("zoho-bookings-us-dest", "Bookings", GenerateFileName("USABookingsData{{CURRENTDATE}}-dest.csv"))
}

func GenerateZohoTest() {
	docUploader = doc.NewDocUploaderProvider(os.Getenv("ZOHO_CLIENT_ID"), os.Getenv("ZOHO_CLIENT_SECRET"), os.Getenv("ZOHO_REFRESH_TOKEN"), os.Getenv("ZOHO_ROOT_FOLDER_ID"))
	err := docUploader.RefreshAuthToken()
	if err != nil {
		fmt.Printf("RefreshAuthToken : %+v\n", err)
	}

	GenerateAndPublishReportZohoDoc("zoho-agencies", "RoomResReports", GenerateFileName("TEST_AgencyData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("zoho-agents", "RoomResReports", GenerateFileName("TEST_AgentsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("zoho-bookings-au", "RoomResReports", GenerateFileName("TEST_AUSBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("zoho-bookings-us", "RoomResReports", GenerateFileName("TEST_USABookingsData{{CURRENTDATE}}.csv"))
}

func GenerateZohoFull() {
	docUploader = doc.NewDocUploaderProvider(os.Getenv("ZOHO_CLIENT_ID"), os.Getenv("ZOHO_CLIENT_SECRET"), os.Getenv("ZOHO_REFRESH_TOKEN"), os.Getenv("ZOHO_ROOT_FOLDER_ID"))
	err := docUploader.RefreshAuthToken()
	if err != nil {
		fmt.Printf("RefreshAuthToken : %+v\n", err)
	}

	GenerateAndPublishReportZohoDoc("zoho-agencies-all", "Agencies", GenerateFileName("AgencyData{{CURRENTDATE}}-full.csv"))
	GenerateAndPublishReportZohoDoc("zoho-agents-all", "Agents", GenerateFileName("AgentsData{{CURRENTDATE}}-full.csv"))
	//GenerateAndPublishReportZohoDoc("zoho-bookings-au-all", "Bookings", GenerateFileName("AUSBookingsData{{CURRENTDATE}}-full.csv"))
	//GenerateAndPublishReportZohoDoc("zoho-bookings-us-all", "Bookings", GenerateFileName("USABookingsData{{CURRENTDATE}}-full.csv"))

	GenerateAndPublishReportZohoDoc("zoho-bookings-au-dest-all", "Bookings", GenerateFileName("AUSBookingsData{{CURRENTDATE}}-full.csv"))
	GenerateAndPublishReportZohoDoc("zoho-bookings-us-dest-all", "Bookings", GenerateFileName("USABookingsData{{CURRENTDATE}}-full.csv"))
}

func GenericReport(reportName, fileName string) {
	docUploader = doc.NewDocUploaderProvider(os.Getenv("ZOHO_CLIENT_ID"), os.Getenv("ZOHO_CLIENT_SECRET"), os.Getenv("ZOHO_REFRESH_TOKEN"), os.Getenv("ZOHO_ROOT_FOLDER_ID"))
	err := docUploader.RefreshAuthToken()
	if err != nil {
		fmt.Printf("RefreshAuthToken : %+v\n", err)
	}

	GenerateAndPublishReportZohoDoc(reportName, "RoomResReportsNew", fileName)
}

func GenerateRoomRes() {
	docUploader = doc.NewDocUploaderProvider(os.Getenv("ZOHO_CLIENT_ID"), os.Getenv("ZOHO_CLIENT_SECRET"), os.Getenv("ZOHO_REFRESH_TOKEN"), os.Getenv("ZOHO_ROOT_FOLDER_ID"))
	err := docUploader.RefreshAuthToken()
	if err != nil {
		fmt.Printf("RefreshAuthToken : %+v\n", err)
	}

	//GenerateAndPublishReportZohoDoc("zoho-bookings-au-test", "RoomResReports", GenerateFileName("ZOHO_TEST_AUSBookingsData{{CURRENTDATE}}.csv"))
	//GenerateAndPublishReportZohoDoc("zoho-bookings-us-test", "RoomResReports", GenerateFileName("ZOHO_TEST_USABookingsData{{CURRENTDATE}}.csv"))

	//rr-bookings-fraud-au
	//rr-loyalty-booking-marketing-spending
	//rr-bookings
	//rr-future-bookings

	//rr-poa-bookings

	//rr-carhire

	GenerateAndPublishReportZohoDoc("rr-carhire", "RoomResReportsNew", GenerateFileName("JAMES_CarhireData{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-poa-bookings", "RoomResReportsNew", GenerateFileName("JAMES_POABookings{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-future-bookings", "RoomResReportsNew", GenerateFileName("JAMES_FutureBookings{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-bookings", "RoomResReportsNew", GenerateFileName("JAMES_Bookings{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-loyalty-booking-marketing-spending", "RoomResReportsNew", GenerateFileName("JAMES_LoyaltyBookingMarketingSpending{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-bookings-fraud-au", "RoomResReportsNew", GenerateFileName("JAMES_AUBookingsFraud{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-bookings-fraud-us", "RoomResReportsNew", GenerateFileName("JAMES_USBookingsFraud{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-refund_log", "RoomResReportsNew", GenerateFileName("JAMES_RefundLog{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-bookings-cancel-held-au", "RoomResReportsNew", GenerateFileName("JAMES_AUBookingsCancelHeld{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-bookings-cancel-held-us", "RoomResReportsNew", GenerateFileName("JAMES_USBookingsCancelHeld{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-agencies", "RoomResReportsNew", GenerateFileName("JAMES_AgencyData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-agents", "RoomResReportsNew", GenerateFileName("JAMES_AgentsData{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-agents-all", "RoomResReportsNew", GenerateFileName("JAMES_AgentsAllData{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-bookings-au", "RoomResReportsNew", GenerateFileName("JAMES_AUSBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-bookings-us", "RoomResReportsNew", GenerateFileName("JAMES_USABookingsData{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("report-rr-bookings-xmas-au", "RoomResReportsNew", GenerateFileName("JAMES_AUSXMASBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("report-rr-bookings-xmas-us", "RoomResReportsNew", GenerateFileName("JAMES_USAXMASBookingsData{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("failed-cancellations", "RoomResReportsNew", GenerateFileName("JAMES_FailedCancellations{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-bookings-held-au", "RoomResReportsNew", GenerateFileName("JAMES_AUBookingsHeld{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-bookings-held-us", "RoomResReportsNew", GenerateFileName("JAMES_USBookingsHeld{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-bookings-defer-au", "RoomResReportsNew", GenerateFileName("JAMES_AUBookingsDefer{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-bookings-defer-us", "RoomResReportsNew", GenerateFileName("JAMES_USBookingsDefer{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-bookings-cancel-au", "RoomResReportsNew", GenerateFileName("JAMES_AUBookingsCancel{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-bookings-cancel-us", "RoomResReportsNew", GenerateFileName("JAMES_USBookingsCancel{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-loyalty-earning", "RoomResReportsNew", GenerateFileName("JAMES_LoyaltyEarningData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-loyalty-spending", "RoomResReportsNew", GenerateFileName("JAMES_LoyaltySpendingData{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-transfers", "RoomResReportsNew", GenerateFileName("JAMES_TransfersData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-transfers-held", "RoomResReportsNew", GenerateFileName("JAMES_TransfersHeld{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-transfers-cancelled-held", "RoomResReportsNew", GenerateFileName("JAMES_TransfersCancelHeld{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-transfers-cancelled", "RoomResReportsNew", GenerateFileName("JAMES_TransfersCancel{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-tripadeal-hotel-bookings", "RoomResReportsNew", GenerateFileName("JAMES_TripaDealHotelBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-tripadeal-transfer-bookings", "RoomResReportsNew", GenerateFileName("JAMES_TripaDealTransferBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-tripadeal-all-bookings", "RoomResReportsNew", GenerateFileName("JAMES_TripaDealAllBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-tripadeal-itineraries", "RoomResReportsNew", GenerateFileName("JAMES_TripaDealItinerariesData{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-etg-hotel-bookings", "RoomResReportsNew", GenerateFileName("JAMES_ETGHotelBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-etg-transfer-bookings", "RoomResReportsNew", GenerateFileName("JAMES_ETGTransferBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-etg-all-bookings", "RoomResReportsNew", GenerateFileName("JAMES_ETGAllBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-etg-itineraries", "RoomResReportsNew", GenerateFileName("JAMES_ETGItinerariesData{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-orbit-hotel-bookings", "RoomResReportsNew", GenerateFileName("JAMES_OrbitHotelBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-orbit-transfer-bookings", "RoomResReportsNew", GenerateFileName("JAMES_OrbitTransferBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-orbit-all-bookings", "RoomResReportsNew", GenerateFileName("JAMES_OrbitAllBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-orbit-itineraries", "RoomResReportsNew", GenerateFileName("JAMES_OrbitItinerariesData{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-ovc-hotel-bookings", "RoomResReportsNew", GenerateFileName("JAMES_OVCHotelBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-ovc-transfer-bookings", "RoomResReportsNew", GenerateFileName("JAMES_OVCTransferBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-ovc-all-bookings", "RoomResReportsNew", GenerateFileName("JAMES_OVCAllBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-ovc-itineraries", "RoomResReportsNew", GenerateFileName("JAMES_OVCItinerariesData{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-westa-hotel-bookings", "RoomResReportsNew", GenerateFileName("JAMES_WESTAHotelBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-westa-transfer-bookings", "RoomResReportsNew", GenerateFileName("JAMES_WESTATransferBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-westa-all-bookings", "RoomResReportsNew", GenerateFileName("JAMES_WESTAAllBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-westa-itineraries", "RoomResReportsNew", GenerateFileName("JAMES_WESTAItinerariesData{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-travelmanager-hotel-bookings", "RoomResReportsNew", GenerateFileName("JAMES_TRAVELMANAGERHotelBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-travelmanager-transfer-bookings", "RoomResReportsNew", GenerateFileName("JAMES_TRAVELMANAGERTransferBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-travelmanager-all-bookings", "RoomResReportsNew", GenerateFileName("JAMES_TRAVELMANAGERAllBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-travelmanager-itineraries", "RoomResReportsNew", GenerateFileName("JAMES_TRAVELMANAGERItinerariesData{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-mast-hotel-bookings", "RoomResReportsNew", GenerateFileName("JAMES_MASTHotelBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-mast-transfer-bookings", "RoomResReportsNew", GenerateFileName("JAMES_MASTTransferBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-mast-all-bookings", "RoomResReportsNew", GenerateFileName("JAMES_MASTAllBookingsData{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-mast-itineraries", "RoomResReportsNew", GenerateFileName("JAMES_MASTItinerariesData{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-supplierstatement-bookings", "RoomResReportsNew", GenerateFileName("JAMES_SupplierStatementBookings{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-supplierstatement-bookings-no-comments", "RoomResReportsNew", GenerateFileName("JAMES_SupplierStatementBookingsNoComments{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-supplierstatement-unmatchedbookingstatements", "RoomResReportsNew", GenerateFileName("JAMES_SupplierStatementUnmatchedBookingStatements{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-agent-requested-cancellation", "RoomResReportsNew", GenerateFileName("JAMES_AgentRequestedCancellation{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-refund-requests", "RoomResReportsNew", GenerateFileName("JAMES_RefundRequests{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-transfers-agent-cancelled", "RoomResReportsNew", GenerateFileName("JAMES_TransfersAgentCancelled{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-refund-approval-queue", "RoomResReportsNew", GenerateFileName("JAMES_RefundApprovalQueue{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-refund_completed", "RoomResReportsNew", GenerateFileName("JAMES_RefundCompleted{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-agent_requested_cancellation_itineraries_free", "RoomResReportsNew", GenerateFileName("JAMES_AgentRequestedCancellationItinerariesFree{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-report_agent_requested_cancellation_non_itineraries_free", "RoomResReportsNew", GenerateFileName("JAMES_ReportAgentRequestedCancellationNonItinerariesFree{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-report_dashboard_statuses", "RoomResReportsNew", GenerateFileName("JAMES_ReportDashboardStatuses{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-report_attractions", "RoomResReportsNew", GenerateFileName("JAMES_AttractionsData{{CURRENTDATE}}.csv"))

	GenerateAndPublishReportZohoDoc("rr-report_quote_agency_all", "RoomResReportsNew", GenerateFileName("JAMES_AgencyQuotes_all{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-report_quote_agency_24h", "RoomResReportsNew", GenerateFileName("JAMES_AgencyQuotes_24h{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-report_quote_agency_7d", "RoomResReportsNew", GenerateFileName("JAMES_AgencyQuotes_7d{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-report_quote_shared_templates", "RoomResReportsNew", GenerateFileName("JAMES_SharedTemplates{{CURRENTDATE}}.csv"))
	GenerateAndPublishReportZohoDoc("rr-report_quote_shared_templates_agency_level", "RoomResReportsNew", GenerateFileName("JAMES_SharedTemplatesAgencyLevel{{CURRENTDATE}}.csv"))
}

func GenerateFileName(templateName string) string {

	// add teo hours to make seure it is a next day
	now := utils.GetLocalCompanyTime(time.Now().UTC()).Add(time.Hour * 2)

	return utils.ReplaceRepeat(templateName, "{{CURRENTDATE}}", now.Format("20060201"))
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func GenerateAndPublishReportZohoDoc(reportName, folder, fileName string) {

	reportGenerator := action.NewReportGeneratorAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		//Profiles: profiles,
		//Profile:  profiles[1],

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	var buf bytes.Buffer
	//var err error

	reportGenerator.GenerateReport(reportName, model.NewStringReportProcessor(), model.NewCsvReportWriter(&buf))

	{
		//err := ioutil.WriteFile("/Users/dmitrymarenkin/"+reportName, buf.Bytes(), 0644)
		//check(err)
	}

	{
		fmt.Println("Report Name:", reportName, ", Folder Name:", folder, ", File Name:", fileName, "time UTC:", time.Now().UTC())

		err := docUploader.UploadDocument(folder, fileName, buf.Bytes())
		if err != nil {
			fmt.Printf("%+v\n", err)
		}

		fmt.Printf("Done %s %s %s \n", reportName, folder, fileName)
	}
}

func GenerateAndPublishReportLocalFile(reportName, fileName string) {

	reportGenerator := action.NewReportGeneratorAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		//Profiles: profiles,
		//Profile:  profiles[1],

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	var buf bytes.Buffer
	//var err error

	reportGenerator.GenerateReport(reportName, model.NewStringReportProcessor(), model.NewCsvReportWriter(&buf))

	{
		err := os.WriteFile(fileName, buf.Bytes(), 0644)
		check(err)
	}
}

func GenerateAndPublishReport(reportName, folder, fileName string) {

	key := []byte("Zoho Key wufhwiehf787834hr3h4r7h")

	reportGenerator := action.NewReportGeneratorAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		//Profiles: profiles,
		//Profile:  profiles[1],

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	var buf bytes.Buffer
	var err error

	reportGenerator.GenerateReport(reportName, model.NewStringReportProcessor(), model.NewCsvReportWriter(&buf))

	//fileData := utils.ValueCompress(buf.Bytes())

	{
		err := ioutil.WriteFile("/Users/dmitrymarenkin/"+reportName, buf.Bytes(), 0644)
		check(err)
	}

	fileData := ZipData(reportName, buf.Bytes())

	fileData, err = utils.Encrypt(key, fileData)

	if err != nil {
		log.Fatal(err)
	}

	publisher := utils.NewS3Publisher(&utils.PublisherSettings{Region: "ap-southeast-2", ConfigFileName: "", ConfigProfile: "roomres-s3"})

	publisher.PublishItemData(folder, fileName, []byte(fileData))

}

func ZipData(fileName string, data []byte) []byte {

	tmpfileName := CreateTempFile(fileName, data)

	newZipFile, err := ioutil.TempFile(os.TempDir(), "zoho-zipped-"+fileName)
	if err != nil {
		log.Fatal("Cannot create temporary file", err)
	}

	zippedName := newZipFile.Name()

	//ZipFiles(newZipFile, []string{tmpfileName})
	Zipfile(newZipFile, tmpfileName)

	//newZipFile.Close()

	content, err := ioutil.ReadFile(zippedName)
	if err != nil {
		log.Fatal(err)
	}

	os.Remove(tmpfileName)
	os.Remove(zippedName)

	return content
}

func CreateTempFile(fileName string, data []byte) string {

	tmpFileName := "zoho-" + fileName

	tmpFile, err := ioutil.TempFile(os.TempDir(), tmpFileName)
	if err != nil {
		log.Fatal("Cannot create temporary file", err)
	}

	fullFileName := tmpFile.Name()

	fmt.Println("Created File: " + tmpFile.Name())

	if _, err = tmpFile.Write(data); err != nil {
		log.Fatal("Failed to write to temporary file", err)
	}

	// Close the file
	if err := tmpFile.Close(); err != nil {
		log.Fatal(err)
	}

	return fullFileName
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}
}

func Init() {

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

	return

	tickerMinutes, err := strconv.Atoi(os.Getenv("TICKER_MINUTES"))

	if err != nil {
		tickerMinutes = 60
	}

	tickers = append(tickers, time.NewTicker(time.Duration(tickerMinutes)*time.Minute))
	tickerActions = append(tickerActions, func() {

		logScope := utils.CreateRootLogScope()

		defer func(logScope utils.ILog) {
			if err := recover(); err != nil {

				logScope.LogEvent(utils.EventTypeError,
					"itineraryTickerAction ",
					fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
				)

				return
			}
		}(logScope)

		/*

			GenerateAndPublishReport("zoho-bookings-au", "room-res-test", "bookings-au-bcf520dfbbd5ec773ab784368ae532ba_test")
			GenerateAndPublishReport("zoho-bookings-us", "room-res-test", "bookings-us-724ae27325b0106b6c1c01cb8037826a_test")
			GenerateAndPublishReport("zoho-agents", "room-res-test", "agents-2a6742e425bf8eec9413be44b4ca2081_test")
			GenerateAndPublishReport("zoho-agencies", "room-res-test", "agencies-ff7e5699cb8db4765ddc469acdb2e1c0_test")
		*/

		/*itineraryTickerAction := action.NewItineraryTickerAction(&rrcontext.Context{

			User:   nil,
			Agency: nil,

			//Profiles: profiles,
			//Profile:  profiles[1],

			Request: nil,

			RepositoryFactory: repositoryFactory,
			Log:               utils.CreateRootLogScope(),
		})*/

		//itineraryTickerAction.ProcessItineraries()

		//itineraryTickerAction.ProcessHeldItineraries()
	})

	for i, ticker := range tickers {

		go func() {

			for t := range ticker.C {

				fmt.Println("Tick at", t)

				tickerActions[i]()

				if err := recover(); err != nil {

					fmt.Printf("Ticker Error %s", fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()))
				}
			}
		}()
	}

}

func Zipfile(newZipFile *os.File, filename string) error {

	newfile := newZipFile

	zipit := zip.NewWriter(newfile)

	zipit.RegisterCompressor(zip.Deflate, func(out io.Writer) (io.WriteCloser, error) {
		return flate.NewWriter(out, flate.BestCompression)
	})

	defer zipit.Close()

	zipfile, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer zipfile.Close()

	// get the file information
	info, err := zipfile.Stat()
	if err != nil {
		return err
	}

	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}

	// default is Store 0(no compression!)
	// forking important !!
	// change to deflate
	// see http://golang.org/pkg/archive/zip/#pkg-constants

	header.Method = zip.Deflate

	writer, err := zipit.CreateHeader(header)
	if err != nil {
		return err
	}
	_, err = io.Copy(writer, zipfile)
	return err

}

func ZipFiles(newZipFile *os.File, files []string) error {

	zipWriter := zip.NewWriter(newZipFile)
	defer zipWriter.Close()

	// Add files to zip
	for _, file := range files {

		zipfile, err := os.Open(file)
		if err != nil {
			return err
		}
		defer zipfile.Close()

		// Get the file information
		info, err := zipfile.Stat()
		if err != nil {
			return err
		}

		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}

		// Using FileInfoHeader() above only uses the basename of the file. If we want
		// to preserve the folder structure we can overwrite this with the full path.
		header.Name = file

		// Change to deflate to gain better compression
		// see http://golang.org/pkg/archive/zip/#pkg-constants
		header.Method = zip.Deflate

		writer, err := zipWriter.CreateHeader(header)
		if err != nil {
			return err
		}
		if _, err = io.Copy(writer, zipfile); err != nil {
			return err
		}
	}
	return nil
}
