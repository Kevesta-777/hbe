package main

import (
	"log"
	"roomres/action"
	"roomres/hbemodels/models"
	repository "roomres/repository"
	"roomres/rrcontext"
	roomresutils "roomres/utils"

	"github.com/joho/godotenv"
)

var repositoryFactory *repository.RepositoryFactory
var profiles []*repository.Profile
var provider models.IHotelBookingProvider
var itineraryAction *action.ItineraryAction

var (
	dateFrom string
	dateTo   string
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()

	//itineraryAction.PayAtHotelBookingFetchProcess()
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

	itineraryAction = action.NewItineraryAction(&rrcontext.Context{
		User:              nil,
		Agency:            nil,
		Profile:           profile,
		Profiles:          contextProfiles,
		Request:           nil,
		RepositoryFactory: repositoryFactory,
		Log:               roomresutils.CreateRootLogScope(),
	})
}
