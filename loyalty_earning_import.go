package main

import (
	"encoding/csv"
	"fmt"
	"github.com/joho/godotenv"
	"log"
	"os"
	"roomres/action"
	loyalty2 "roomres/action/loyalty"
	"roomres/model/loyalty"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strconv"
	"time"
)

var (
	repositoryFactory *repository.RepositoryFactory

	loyaltyAction         *loyalty2.LoyaltyAction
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

	ImportFile("/Users/dmitrymarenkin/Documents/agents_incentive20180219.csv")
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}
}

func Init() {

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

	loyaltyAction = loyalty2.NewLoyaltyAction(&rrcontext.Context{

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


func ImportFile(fileName string) {

	file, err := os.Open(fileName)
	check(err)

	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = ','

	tableReader := utils.NewTableReader(0, reader)

	for tableReader.Read() {

		var (
			agentId int
			incentive float64
			err               error
		)


		agentId, err = strconv.Atoi(tableReader.GetValue("agent_id"))
		check(err)

		incentive, err = strconv.ParseFloat(tableReader.GetValue("incentive"), 64)
		check(err)

		importEarning := &loyalty.EarningImport{
			AgentId: agentId,
			Points: float32(incentive * 100.0),
			ExpireAt: time.Now().AddDate(1,0,0),
		}

		fmt.Printf("importEarning %v \n", *importEarning)

		loyaltyAction.ImportEarning(importEarning)
	}

}


func check(e error) {
	if e != nil {
		panic(e)
	}
}



