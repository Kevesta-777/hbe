package main

import (
	"fmt"
	"log"
	"os"
	"roomres/action"
	repository "roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"

	"github.com/joho/godotenv"
)

var repositoryFactory *repository.RepositoryFactory
var profiles []*repository.Profile
var paymentTransactionAction *action.PaymentTransactionAction

var (
	dateFrom string
	dateTo   string

	logging bool = true
)

func main() {

	var err error
	dateFrom := os.Args[1]
	dateTo := os.Args[2]

	err = godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	fmt.Printf("Initializing...\n")

	Init()

	fmt.Printf("Initialized.\n")

	//migrate
	repositoryFactory.GetConnection().AutoMigrate(&repository.PaymentTransactionBooking{})

	paymentTransactionAction.Process(dateFrom, dateTo)
}

func Init() {

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

	profileRepository := repositoryFactory.CreateProfileRepository()
	profile := profileRepository.Get(1, true)

	paymentTransactionAction = action.NewPaymentTransactionAction(&rrcontext.Context{
		User:              nil,
		Agency:            nil,
		Profile:           profile,
		Request:           nil,
		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

}
