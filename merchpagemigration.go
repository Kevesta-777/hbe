package main

import (
	"fmt"
	"log"
	"roomres/action"
	"roomres/api/config"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"

	"github.com/jinzhu/gorm"
	"github.com/joho/godotenv"
)

var (
	repositoryFactory *repository.RepositoryFactory
	merchpageAction   *action.MerchpageAction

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

	merchpageAction.MigrationMerchpageList()
}

func Init() {

	conf = config.LoadConfiguration("./config/config.json")
	fmt.Println("Config Load completed")

	fmt.Println("Connecting DB...")

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

	profileRepository := repositoryFactory.CreateProfileRepository()
	profile := profileRepository.Get(1, true)

	merchpageAction = action.NewMerchpageAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		Profile: profile,

		Request: nil,

		RepositoryFactory: repositoryFactory,

		Log: utils.CreateRootLogScope(),
	})
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}
}
