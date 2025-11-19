package main

import (
	"fmt"
	"log"
	"os"
	"roomres/action/content/fitruums"
	"roomres/hbemodels/models"
	repository "roomres/repository"
	"roomres/rrcontext"
	roomresutils "roomres/utils"

	"github.com/joho/godotenv"
	//"roomres/api/db"
)

var repositoryFactory *repository.RepositoryFactory
var profiles []*repository.Profile
var provider models.IHotelBookingProvider
var fitruumsAction *fitruums.FitruumsAction

//  download the file first
//  http://book.fitruums.com/1/DownloadExport.aspx?username=******&password=*****&language=en&xmlType=RoomTypeStaticData&format=zip&version=170

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	Init()

	if len(os.Args) < 2 {

		fmt.Print("file name is missing \n")
	}

	fmt.Println("XML engine is started....")
	//fitruumsAction.LoadXml("/Users/dmitrymarenkin/Downloads/RoomTypeStaticData_en_2.xml")
	//fitruumsAction.LoadXmlSeq("/Users/dmitrymarenkin/Downloads/RoomTypeStaticData_en_2.xml")

	fitruumsAction.LoadXmlSeq(os.Args[1])
	fmt.Println("XML engine is finished....")
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}

}

func Init() {

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

	profileRepository := repositoryFactory.CreateProfileRepository()
	profiles = profileRepository.List(true)

	contextProfiles := map[int]*repository.Profile{}
	for _, profile := range profiles {
		contextProfiles[profile.Id] = profile
	}
	profile := profileRepository.Get(1, true)

	fitruumsAction = fitruums.NewFitruumsAction(&rrcontext.Context{
		User:              nil,
		Agency:            nil,
		Profile:           profile,
		Profiles:          contextProfiles,
		Request:           nil,
		RepositoryFactory: repositoryFactory,
		Log:               roomresutils.CreateRootLogScope(),
	})

}
