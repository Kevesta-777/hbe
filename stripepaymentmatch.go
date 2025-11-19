package main

import (
	"fmt"
	"roomres/action"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"

	"github.com/jinzhu/gorm"
	"github.com/joho/godotenv"

	"log"

	"roomres/api/config"
	//"roomres/api/db"
)

var (
	repositoryFactory *repository.RepositoryFactory

	paymentTransactionAction *action.PaymentTransactionAction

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
	RunBookingMatch()
	// gocron.Every(1).Hour().Do(func() {
	// 	RunBookingMatch()
	// })

	// <-gocron.Start()
}

func RunBookingMatch() {
	paymentTransactionAction.BookingMatch()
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

	return
}
