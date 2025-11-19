package main

import (
	"encoding/json"
	"fmt"
	"roomres/action"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"

	"github.com/jinzhu/gorm"
	"github.com/joho/godotenv"

	"log"

	"roomres/api/config"
	//"roomres/api/db"
)

var (
	repositoryFactory *repository.RepositoryFactory
	itineraryAction   *action.ItineraryAction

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
	ret := itineraryAction.GetBookingInfos([]int{74081, 74078, 74080, 74079, 74077, 74075, 74069})
	bytes, _ := json.Marshal(ret)
	fmt.Println("result", string(bytes))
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

	//profiles := repositoryFactory.CreateProfileRepository().List(true)

	itineraryAction = action.NewItineraryAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		//Profiles: profiles,
		Profile: profile,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	return
}
