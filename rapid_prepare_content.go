package main

import (
	"fmt"
	"log"
	"os"
	"roomres/action/content/local"
	"roomres/repository"
	"roomres/rrcontext"
	"strings"

	"github.com/joho/godotenv"
)

var (
	factory            *repository.RepositoryFactory
	context            *rrcontext.Context
	localContentAction *local.LocalContentAction
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	if len(os.Args) < 3 {
		fmt.Print("filename or command is missing \n")
		return
	}

	contentFolderPath := os.Args[1]
	commandText := strings.ToUpper(os.Args[2])

	//  nohup ./rapid_prepare_content /home/ec2-user/rapid/content REGIONS &
	//  nohup ./rapid_prepare_content /home/ec2-user/rapid/content AIRPORT_HOTEL_MAPPING &

	//  nohup ./rapid_prepare_content /home/ec2-user/rapid/content IMPORT_FILES_HOTELS &

	//  nohup ./rapid_prepare_content /home/ec2-user/rapid/content IMPORT_FILES &

	//  nohup ./rapid_prepare_content /home/ec2-user/rapid/content POI_FILE_RESTRICTION &
	//  nohup ./rapid_prepare_content /home/ec2-user/rapid/content POI_RESTRICTION &

	//  /Users/dmitrymarenkin/localcontent

	factory = repository.NewRepositoryFactoryWithDefaults()

	profileRepository := factory.CreateProfileRepository()
	profile := profileRepository.Get(1, true)

	//profiles := repositoryFactory.CreateProfileRepository().Map(true)

	context = &rrcontext.Context{
		User:              nil,
		Agency:            nil,
		Request:           nil,
		Profile:           profile,
		RepositoryFactory: factory,
	}

	localContentAction = local.NewLocalContentAction(context)

	//localContentAction.CommonRepository.CloneTable("autocomplete", "autocomplete_tmp")

	//return

	// 2 h
	if commandText == "POI_RESTRICTION" {

		errPoi := factory.CreateRegionRepository().ExecPoiMappingRestriction()

		fmt.Println("ExecPoiMappingRestriction result >", errPoi, "<")
	}

	// 15 mins
	if commandText == "POI_FILE_RESTRICTION" {

		errPoi := factory.CreateRegionRepository().ExecPoiMappingFileRestriction()

		fmt.Println("ExecPoiFileMappingRestriction result >", errPoi, "<")
	}

	if commandText == "POI_HOTEL_MAPPING" {

		localContentAction.PreparePOIHotelMappingFiles(contentFolderPath)

	}

	if commandText == "AIRPORT_HOTEL_MAPPING" {

		localContentAction.PrepareAirportHotelMappingFiles(contentFolderPath)

	}

	if commandText == "REGIONS" {

		localContentAction.PrepareRegionContentFiles(contentFolderPath)
	}

	if commandText == "IMPORT_FILES_PREPARE_TABLES" {

		localContentAction.ImportContentData_PrepareTables(contentFolderPath)
	}

	if commandText == "IMPORT_FILES_HOTELS" {

		localContentAction.ImportContentData_Hotels(contentFolderPath)
	}

	if commandText == "IMPORT_FILES" {

		localContentAction.ImportContentData(contentFolderPath)
	}

	if commandText == "IMPORT_POI_MAPPING_FILE" {

		localContentAction.ImportPoiPropertyMappingFile(contentFolderPath)
	}

	if commandText == "IMPORT_AIRPORT_MAPPING_FILE" {

		localContentAction.ImportAirportPropertyMappingFile(contentFolderPath)
	}

}

func check(e error) {
	if e != nil {
		panic(e)
	}
}
