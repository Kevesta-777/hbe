package main

import (
	"fmt"
	"log"
	"os"
	"roomres/action/content/dida"
	"roomres/api/config"
	didaModel "roomres/model/dida"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"

	"github.com/joho/godotenv"
)

var (
	repositoryFactory    *repository.RepositoryFactory
	repositoryFactoryLog *repository.RepositoryFactory
	didaClientAction     *dida.DidaClientAction
	conf                 *config.Config
)

func main() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	conf = config.LoadConfiguration("./config/config.json")
	fmt.Println("Config Load completed")

	fmt.Println("Connecting DB...")

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()
	profileRepository := repositoryFactory.CreateProfileRepository()
	profiles := profileRepository.Map(true)
	profile := profileRepository.Get(1, true)

	didaClientAction = dida.NewDidaClientAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		Request: nil,

		Profiles: profiles,
		Profile:  profile,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	request := &didaModel.Request{
		StaticType: "RoomImage",
	}
	err, url := didaClientAction.GetContentUrl(request)
	if err != nil {
		fmt.Println("dida url error: ", err)
	} else {
		fmt.Println("dida url: ", url)
	}

	if len(os.Args) < 2 {
		fmt.Print("filename is missing \n")
		return
	}

	fileName := os.Args[1]

	err = didaClientAction.DownloadContentFile(url, fileName)

	if err != nil {
		fmt.Println("download error: ", err)
	}

	// roomImages := didaClientAction.GetHotelRoomImages(hotelId, fileName)

	didaClientAction.ProcessRoomContentFile(fileName)

	// roomImages := didaClientAction.ListHotelRoomImages(fileName)

	// fmt.Println(roomImages)

	// defer didaClientAction.DeleteContentFile(fileName)

	return
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}

	//appDB.Close()
}
