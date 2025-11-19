package main

import (
	"fmt"
	"log"
	"roomres/action"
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
var directLoadAction *action.DirectSupplierAction

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()
	fmt.Println("excel engine is started....")
	directLoadAction.LoadExcel()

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

	directLoadAction = action.NewDirectLoadAction(&rrcontext.Context{
		User:              nil,
		Agency:            nil,
		Profile:           profile,
		Profiles:          contextProfiles,
		Request:           nil,
		RepositoryFactory: repositoryFactory,
		Log:               roomresutils.CreateRootLogScope(),
	})

}
