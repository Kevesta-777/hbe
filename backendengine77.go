package main

import (
	"fmt"
	"github.com/jinzhu/gorm"
	"github.com/joho/godotenv"
	"roomres/action"
	"roomres/repository"
	"roomres/rrcontext"
	roomresutils "roomres/utils"

	"log"

	"roomres/api/config"
	//"roomres/api/db"
)

var (
	repositoryFactory           *repository.RepositoryFactory
	itineraryConfirmationAction *action.ItineraryAction
	appDB                       *gorm.DB
	conf                        *config.Config
)

func main() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()
	ConfirmBNPLRequestedMethodPOABookings()
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}
	//appDB.Close()
}
func ConfirmBNPLRequestedMethodPOABookings() {
	//itineraryConfirmationAction.ConfirmBNPLRequestedMethodPOABookings(utils.ConvertTimeToStringWithFormat(time.Now(), utils.LayoutYYYYMMDD))
	//itineraryConfirmationAction.ConfirmBNPLRequestedMethodPOABookings("2024-07-21 12:00:00")
	//itineraryConfirmationAction.ConfirmBNPLRequestedMethodPOABookings("2024-07-28 12:00:00")
	//itineraryConfirmationAction.ConfirmBNPLRequestedMethodPOABookings("2024-08-04 12:00:00")
	//itineraryConfirmationAction.ConfirmBNPLRequestedMethodPOABookings("2024-08-11 12:00:00")
	//itineraryConfirmationAction.ConfirmBNPLRequestedMethodPOABookings("2024-08-18 10:00:00")
	//itineraryConfirmationAction.ConfirmBNPLRequestedMethodPOABookings("2024-08-25 10:00:00")
	//itineraryConfirmationAction.ConfirmBNPLRequestedMethodPOABookings("2024-09-01 10:00:00")
	//itineraryConfirmationAction.ConfirmBNPLRequestedMethodPOABookings("2024-09-08 10:00:00")
	//itineraryConfirmationAction.ConfirmBNPLRequestedMethodPOABookings("2024-09-15 10:00:00")
	//itineraryConfirmationAction.ConfirmBNPLRequestedMethodPOABookings("2024-09-22 10:00:00")
	//itineraryConfirmationAction.ConfirmBNPLRequestedMethodPOABookings("2024-09-29 10:00:00")
	//itineraryConfirmationAction.ConfirmBNPLRequestedMethodPOABookings("2024-10-06 10:00:00")
	//itineraryConfirmationAction.ConfirmBNPLRequestedMethodPOABookings("2024-10-13 10:00:00")
	//itineraryConfirmationAction.ConfirmBNPLRequestedMethodPOABookings("2024-10-20 10:00:00")
	//itineraryConfirmationAction.ConfirmBNPLRequestedMethodPOABookings("2024-10-27 10:00:00")
	//itineraryConfirmationAction.ConfirmBNPLRequestedMethodPOABookings("2024-11-03 10:00:00")
	itineraryConfirmationAction.ConfirmBNPLRequestedMethodPOABookings("2024-11-10 10:00:00")
}

func Init() {

	conf = config.LoadConfiguration("./config/config.json")
	fmt.Println("Config Load completed")

	fmt.Println("Connecting DB...")
	//appDB = db.New(conf)

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()
	profileRepository := repositoryFactory.CreateProfileRepository()
	profile := profileRepository.Get(1, true)
	profiles := profileRepository.List(true)
	contextProfiles := map[int]*repository.Profile{}
	for _, profile := range profiles {
		contextProfiles[profile.Id] = profile
	}
	//profiles := repositoryFactory.CreateProfileRepository().List(true)

	itineraryConfirmationAction = action.NewItineraryAction(&rrcontext.Context{
		User:              repositoryFactory.CreateUserRepository().Get(1),
		Agency:            repositoryFactory.CreateAgencyRepository().Get(1),
		Profile:           profile,
		Profiles:          contextProfiles,
		Request:           nil,
		RepositoryFactory: repositoryFactory,
		Log:               roomresutils.CreateRootLogScope(),
	})

	return
}
