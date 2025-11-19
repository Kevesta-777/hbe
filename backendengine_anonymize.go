package main

import (
	"fmt"
	action "roomres/action"
	"roomres/action/multitour"
	"roomres/repository"
	"roomres/rrcontext"

	"github.com/jinzhu/gorm"
	"github.com/joho/godotenv"

	"log"

	"roomres/api/config"
	//"roomres/api/db"
)

var (
	repositoryFactory *repository.RepositoryFactory
	multiTourAction   *multitour.MultiTourAction
	authAction        *action.AuthAction
	appDB             *gorm.DB
	conf              *config.Config
)

func main() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()
	authAction.AutoAnonymize(5)

}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}
	//appDB.Close()
}

func Init() {

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()
	authAction = action.NewAuthAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               nil,
	})
	return
}
