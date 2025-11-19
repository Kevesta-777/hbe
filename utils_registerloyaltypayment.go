package main

import (
	"fmt"
	"github.com/jinzhu/gorm"
	"github.com/joho/godotenv"
	"roomres/action"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"

	"log"

	"roomres/api/config"
	//"roomres/api/db"
)

var (
	repositoryFactory *repository.RepositoryFactory

	userTransactionAction *action.UserTransactionAction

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

	/*
		bookingId := 427209
		agencyId := 8
		userId := 37
		loyaltyAmount := float32(592.18)
	*/

	bookingId := 611017
	agencyId := 8829
	userId := 59634
	loyaltyAmount := float32(996.17)

	userTransaction := userTransactionAction.Charge(&model.UserTransactionRequest{
		AgencyId: agencyId,
		UserId:   userId,

		TotalAmount: loyaltyAmount,
		PointsToUse: loyaltyAmount * 100.00,

		Items: []*model.UserTransactionItem{
			&model.UserTransactionItem{

				ObjectType: repository.UserTransactionObjectTypeBooking,
				ObjectId:   bookingId,

				Amount: loyaltyAmount,
			},
		},
	})

	userTransactionAction.ActivateTransactions(userTransaction)

	return
}

func Init() {

	conf = config.LoadConfiguration("./config/config.json")
	fmt.Println("Config Load completed")

	fmt.Println("Connecting DB...")
	//appDB = db.New(conf)

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

	profileRepository := repositoryFactory.CreateProfileRepository()
	profiles := profileRepository.Map(true)
	profile := profileRepository.Get(1, true)

	userTransactionAction = action.NewUserTransactionAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		Profiles: profiles,
		Profile:  profile,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	return
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}

	//appDB.Close()
}
