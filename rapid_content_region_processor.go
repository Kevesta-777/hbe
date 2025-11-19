package main

import (
	"fmt"
	"github.com/joho/godotenv"
	"log"
	"roomres/action/content/local"
	"roomres/repository"
	"roomres/rrcontext"
)

var (
	repositoryFactory  *repository.RepositoryFactory
	localContentAction *local.LocalContentAction
)

func main() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()

	//hotelProviderContentAction.ImportRapidHotelData(TestContentLine)
	//localContentAction.RefreshRegions()
	localContentAction.RefreshAutocompleteRegions()
}

func Init() {

	fmt.Println("Connecting DB...")
	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

	profiles := repositoryFactory.CreateProfileRepository().Map(true)

	localContentAction = local.NewLocalContentAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		Profiles: profiles,
		Profile:  profiles[1],

		Request: nil,

		RepositoryFactory: repositoryFactory,
	})
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}
}
