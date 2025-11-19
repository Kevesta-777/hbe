package main

import (
	"fmt"
	"log"
	"os"
	"roomres/action/content/local"
	"roomres/repository"
	"roomres/rrcontext"

	"github.com/joho/godotenv"
)

var (
	factory            *repository.RepositoryFactory
	context            *rrcontext.Context
	localContentAction *local.LocalContentAction
)

// nohup ./rapid_prepare_hotels /home/ec2-user/rapid/content content_20231030.cz &

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	if len(os.Args) < 3 {
		fmt.Print("content filename & output folder are missing \n")
		return
	}

	contentFolderPath := os.Args[1]
	rapidContentFile := os.Args[2]

	//  /Users/dmitrymarenkin/localcontent

	factory = repository.NewRepositoryFactoryWithDefaults()

	profileRepository := factory.CreateProfileRepository()
	profile := profileRepository.Get(1, true)

	//profiles := repositoryFactory.CreateProfileRepository().Map(true)

	context = &rrcontext.Context{
		User:              nil,
		Agency:            nil,
		Request:           nil,
		Profile:           profile,
		RepositoryFactory: factory,
	}

	localContentAction = local.NewLocalContentAction(context)

	localContentAction.PrepareHotelFiles(rapidContentFile, contentFolderPath)
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}
