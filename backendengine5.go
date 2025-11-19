package main

import (
	"fmt"
	"roomres/action"
	"roomres/repository"
	"roomres/rrcontext"
	roomresutils "roomres/utils"

	"github.com/jinzhu/gorm"
	"github.com/joho/godotenv"

	"log"

	"roomres/api/config"
	//"roomres/api/db"
)

var (
	repositoryFactory    *repository.RepositoryFactory
	itineraryRangeAction *action.ItineraryRangeAction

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

	// itineraryRange, err := itineraryRangeAction.CreateItineraryRange(&model.RequestItineraryRangeCreate{
	// 	ItineraryTemplateId: 2364,
	// 	RangeContext: &model.RangeContext{
	// 		RangeDays: 15,
	// 	},
	// 	StartDate: "2020-12-10",
	// 	AgencyId:  1,
	// 	UserId:    178,
	// })

	// if err == nil {
	// 	itineraryRangeAction.RefreshItineraryRange(&model.RequestItineraryRangeRefresh{
	// 		ItineraryRangeId: itineraryRange.Id,
	// 		AgencyId:         1,
	// 		UserId:           178,
	// 	})
	// }

	itineraryRangeAction.RefreshItineraryRanges()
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
	profile := profileRepository.Get(1, true)
	profiles := profileRepository.List(true)
	contextProfiles := map[int]*repository.Profile{}
	for _, profile := range profiles {
		contextProfiles[profile.Id] = profile
	}
	//profiles := repositoryFactory.CreateProfileRepository().List(true)

	itineraryRangeAction = action.NewItineraryRangeAction(&rrcontext.Context{
		User:              repositoryFactory.CreateUserRepository().Get(178),
		Agency:            repositoryFactory.CreateAgencyRepository().Get(1),
		Profile:           profile,
		Profiles:          contextProfiles,
		Request:           nil,
		RepositoryFactory: repositoryFactory,
		Log:               roomresutils.CreateRootLogScope(),
	})

	return
}
