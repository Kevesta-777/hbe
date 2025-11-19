package main

import (
	"fmt"
	"roomres/action"
	"roomres/action/loyalty"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"

	"github.com/joho/godotenv"

	"log"

	"github.com/jasonlvhit/gocron"
)

var (
	repositoryFactory *repository.RepositoryFactory

	loyaltyAction         *loyalty.LoyaltyAction
	userTransactionAction *action.UserTransactionAction
	bookingAction         *action.BookingAction
)

func main() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()

	gocron.ChangeLoc(utils.GetCompanyLocation())

	RunSegmentHistoryProcess()

	return

	gocron.Every(1).Day().At("05:30").Do(func() {

		RunSegmentHistoryProcess()
	})

	<-gocron.Start()
}

func RunSegmentHistoryProcess() {

	loyaltyAction.RefreshSegmentHistoryAction()
}
func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}
}

func Init() {

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

	loyaltyAction = loyalty.NewLoyaltyAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		//Profiles: profiles,
		//Profile:  profiles[1],

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	return
}
