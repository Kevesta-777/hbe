package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"roomres/action"
	"roomres/action/zoho"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"time"

	"github.com/jasonlvhit/gocron"
	"github.com/joho/godotenv"
)

var (
	repositoryFactory     *repository.RepositoryFactory
	repositoryFactoryZoho *repository.RepositoryFactory

	zohoAction *zoho.ZohoAction
)

func main() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	Init()

	//GenerateAndPublishReportZohoAnalyticsTask()

	gocron.ChangeLoc(utils.GetCompanyLocation())

	GenerateAndPublishReportZohoAnalyticsTask_Agents()
	GenerateAndPublishReportZohoAnalyticsTask()

	//GenerateAndPublishReportZohoAnalyticsUsingFile("zoho-deferred", "zoho_deferred")

	//return
	//

	// gocron.Every(1).Day().At("20:00").Do(func() {

	// 	fmt.Println("ZOHO Analytics real event 20:00", time.Now().UTC())
	/*
		gocron.Every(1).Day().At("20:00").Do(func() {

			fmt.Println("ZOHO Analytics real event 20:00", time.Now().UTC())

			GenerateAndPublishReportZohoAnalyticsTask()
		})
	*/

	zohoAction.ApplyAllZohoPromoViews()

	//return

	gocron.Every(12).Hours().Do(func() {

		fmt.Println("ZOHO Analytics real event every 12 hours", time.Now().UTC())

		GenerateAndPublishReportZohoAnalyticsTask()
	})

	gocron.Every(3).Hours().Do(func() {

		fmt.Println("ZOHO Analytics Agents real event every 4 hours", time.Now().UTC())

		GenerateAndPublishReportZohoAnalyticsTask_Agents()
	})

	gocron.Every(4).Hours().Do(func() {

		fmt.Println("START - ApplyAllZohoPromoViews real event every 14 hours", time.Now().UTC())

		zohoAction.ApplyAllZohoPromoViews()

		fmt.Println("FINISHED - SaveFlatAmountZohoPromoToRRDB real event every 14 hours", time.Now().UTC())
	})

	<-gocron.Start()
}

func GenerateAndPublishReportZohoAnalyticsTask_Agents() {
	GenerateAndPublishReportZohoAnalyticsUsingFile("zoho-analytics-agents-all-extend-moddate", "zoho_agents_test")
}

func GenerateAndPublishReportZohoAnalyticsTask() {

	GenerateAndPublishReportZohoAnalyticsUsingFile("zoho-analytics-agencies-all", "zoho_agencies")
	GenerateAndPublishReportZohoAnalyticsUsingFile("zoho-analytics-agents-all-extend", "zoho_agents")
	//GenerateAndPublishReportZohoAnalyticsUsingFile("zoho-analytics-agents-all-extend-moddate", "zoho_agents_test")
	////GenerateAndPublishReportZohoAnalyticsUsingFile("zoho-analytics-bookings-au-dest-all", "zoho_booking_au")
	////GenerateAndPublishReportZohoAnalyticsUsingFile("zoho-analytics-bookings-us-dest-all", "zoho_booking_us")
	GenerateAndPublishReportZohoAnalyticsUsingFile("zoho-held", "zoho_held")
	GenerateAndPublishReportZohoAnalyticsUsingFile("zoho-deferred", "zoho_deferred")

	GenerateAndPublishReportZohoAnalyticsUsingFile("zoho-analytics-bookings-au-dest-all-product", "zoho_booking_au_test")
	GenerateAndPublishReportZohoAnalyticsUsingFile("zoho-analytics-bookings-us-dest-all-product", "zoho_booking_us_test")

	// ///GenerateAndPublishReportZohoAnalyticsUsingFile("zoho-analytics-agents-all", "zoho_agents")
}

func Init() {

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()
	repositoryFactoryZoho = repository.NewRepositoryFactoryByName("ZOHO")

	zohoAction = zoho.NewZohoAction(&rrcontext.Context{
		RepositoryFactory: repositoryFactory,
	})

	return
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}
}

func GenerateAndPublishReportZohoAnalyticsUsingFile(reportName, tableName string) {

	fmt.Println("START", reportName, tableName, time.Now())

	reportGenerator := action.NewReportGeneratorAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		//Profiles: profiles,
		//Profile:  profiles[1],

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	//var buf bytes.Buffer
	//var err error

	file, err := os.Create(tableName)

	if err != nil {
		fmt.Println("file creation error:", tableName, err)
	}

	//reportGenerator.GenerateReport(reportName, model.NewStringReportProcessor(), model.NewCsvReportWriter(file))
	repErr := reportGenerator.GenerateReportRowBased(reportName, model.NewStringReportProcessor(), model.NewCsvReportWriter(file))

	file.Close()

	if repErr != nil {
		os.Remove(tableName)
		fmt.Println("FINISH", repErr, reportName, tableName, time.Now())
		return
	}

	tableNameTmp := fmt.Sprintf("%s_tmp", tableName)
	tableNameBac := fmt.Sprintf("%s_bac", tableName)

	commonRepository := repositoryFactoryZoho.CreateCommonRepository()

	commonRepository.CloneTable(tableName, tableNameTmp)

	file, err = os.Open(tableName)

	if err != nil {
		fmt.Println("file opening error:", tableName, err)
	}

	commonRepository.ImportTableData(file, tableNameTmp, []string{}, ",", "\"", "")

	tablesToDeploy := []*repository.DeployTable{
		{LiveName: tableName, TmpName: tableNameTmp, BackupName: tableNameBac},
	}

	commonRepository.DeployTables(tablesToDeploy)

	commonRepository.DropTable(tableNameBac)

	file.Close()

	os.Remove(tableName)

	fmt.Println("FINISH", reportName, tableName, time.Now())
}

func GenerateAndPublishReportZohoAnalytics(reportName, tableName string) {

	fmt.Println("START", reportName, tableName, time.Now())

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

	fmt.Println(buf.String()[:200])

	tableNameTmp := fmt.Sprintf("%s_tmp", tableName)
	tableNameBac := fmt.Sprintf("%s_bac", tableName)

	commonRepository := repositoryFactoryZoho.CreateCommonRepository()

	commonRepository.CloneTable(tableName, tableNameTmp)

	reader := bytes.NewReader(buf.Bytes())

	commonRepository.ImportTableData(reader, tableNameTmp, []string{}, ",", "\"", "")

	tablesToDeploy := []*repository.DeployTable{
		{LiveName: tableName, TmpName: tableNameTmp, BackupName: tableNameBac},
	}

	commonRepository.DeployTables(tablesToDeploy)

	commonRepository.DropTable(tableNameBac)

	fmt.Println("FINISH", reportName, tableName, time.Now())
}
