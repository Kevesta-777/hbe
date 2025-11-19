package main

import (
	"fmt"
	"log"
	"roomres/action"
	"roomres/api/config"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"time"

	"github.com/joho/godotenv"
	//"roomres/api/db"
)

var (
	repositoryFactory                  *repository.RepositoryFactory
	repositoryFactoryLog               *repository.RepositoryFactory
	fitruumsReconciliationReportAction *action.FitruumsReconciliationReportAction
	conf                               *config.Config
)

func main() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()

	fitruumsReconciliationReportAction.SentFitruumsReconciliationReport(time.Now())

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
	// repositoryFactoryLog := repository.NewRepositoryFactoryByName("LOG")
	profileRepository := repositoryFactory.CreateProfileRepository()
	profile := profileRepository.Get(1, true)

	fitruumsReconciliationReportAction = action.NewFitruumsReconciliationReportAction(&rrcontext.Context{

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
