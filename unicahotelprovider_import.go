package main

import (
	"fmt"
	"log"
	"roomres/action/content/unicaapi"
	"roomres/repository"
	"roomres/rrcontext"

	"github.com/joho/godotenv"
)

var (
	repositoryFactory     *repository.RepositoryFactory
	unicaApiContentAction *unicaapi.UnicaApiContentAction
)

func main() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()

	unicaApiContentAction.Process()
	//unicaApiContentAction.ProcessSpecificHotels([]string{"160100", "89946"})
}

func Init() {

	fmt.Println("Connecting DB...")
	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

	profiles := repositoryFactory.CreateProfileRepository().Map(true)

	unicaApiContentAction = unicaapi.NewUnicaApiContentAction(&rrcontext.Context{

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
