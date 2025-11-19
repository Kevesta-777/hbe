package main

import (
	"fmt"
	"github.com/joho/godotenv"
	"roomres/action/content/hotelbeds"
	"roomres/repository"
	"roomres/rrcontext"
	"log"
)

var (
	repositoryFactory *repository.RepositoryFactory
	hotelbedsContentAction *hotelbeds.HotelbedsContentAction
)

func main() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()

	hotelbedsContentAction.ProcessAllHotels()
	//hotelbedsContentAction.ProcessSpecificHotels([]string{"160100", "89946"})
}

func Init() {

	fmt.Println("Connecting DB...")
	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

	profiles := repositoryFactory.CreateProfileRepository().Map(true)

	hotelbedsContentAction = hotelbeds.NewHotelbedsContentAction(&rrcontext.Context{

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
