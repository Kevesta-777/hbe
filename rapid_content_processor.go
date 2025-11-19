package main

import (
	"bufio"
	"compress/gzip"
	"fmt"
	"github.com/joho/godotenv"
	"log"
	"os"
	"roomres/action/content/local"
	"roomres/action/hotelprovidercontent"
	"roomres/repository"
	"roomres/rrcontext"
	//"time"
)

var (
	repositoryFactory          *repository.RepositoryFactory
	hotelProviderContentAction *hotelprovidercontent.HotelProviderContentAction
	localContentAction         *local.LocalContentAction
)

//nohup ./rapid_content_processor rapid_content.cz &

func main() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()

	if len(os.Args) < 2 {

		fmt.Print("content file name is missing \n")
	}

	localContentAction.LoadRapidToEanMappings()

	contentFileName := os.Args[1]

	file, err := os.Open(contentFileName)
	defer file.Close()

	if err != nil {
		fmt.Printf("error to open file %s \n", err)
		return
	}

	buffReader := bufio.NewReader(file)

	zr, errZip := gzip.NewReader(buffReader)

	if errZip != nil {
		fmt.Printf("error to open Compressed CZ file %s \n", errZip)
		return
	}

	lineBuffReader := bufio.NewReader(zr)

	counter := 0
	errorCounter := 0

	for {

		line, err := lineBuffReader.ReadString('\n')

		if err != nil {
			fmt.Printf("read error: %s \n", err)
			errorCounter++

			if errorCounter > 100 {
				break
			}

			continue
		}

		//fmt.Printf("read %s\n", line)

		//localContentAction.ImportHotel(line)

		hotelProviderContentAction.ImportRapidHotelData(true, line)

		counter++

		if counter%1000 == 0 {
			fmt.Printf("hotels processed %d \n", counter)
		}

		//time.Sleep(time.Second * 10)
	}

	hotelProviderContentAction.UpdateHotelNameSearchIndex()
}

func Init() {

	fmt.Println("Connecting DB...")
	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

	profiles := repositoryFactory.CreateProfileRepository().Map(true)

	hotelProviderContentAction = hotelprovidercontent.NewHotelProviderContentAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		Profiles: profiles,
		Profile:  profiles[1],

		Request: nil,

		RepositoryFactory: repositoryFactory,
	})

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
