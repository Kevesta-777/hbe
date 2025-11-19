package main

import (
	"encoding/csv"
	"log"
	"os"
	"roomres/action/email"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strconv"

	"github.com/joho/godotenv"
)

var (
	factory     *repository.RepositoryFactory
	context     *rrcontext.Context
	emailAction *email.EmailAction
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	factory = repository.NewRepositoryFactoryWithDefaults()

	context = &rrcontext.Context{}
	context.RepositoryFactory = factory

	emailAction = email.NewEmailAction(context)

	//emailAction.SendWestaActivation(&utils.EmailAddress{Name: "Room-Res", Email: "us.support@room-res.com"}, 2966, 6109)
	//SendActivationEmail("/Users/dmitrymarenkin/Downloads/ta_agencies_20210119.csv")
	//SendActivationEmail("/Users/dmitrymarenkin/Downloads/travelmanagers_agents_20210130.csv")
	//SendActivationEmail("/Users/dmitrymarenkin/Downloads/travelmanagers_agents_20210205.csv")
	SendActivationEmail("/Users/dmitrymarenkin/Downloads/travelmanagers_agents_20210211.csv")
}

func SendActivationEmail(fileName string) {

	file, err := os.Open(fileName)
	check(err)

	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = '\t'

	tableReader := utils.NewTableReader(0, reader)

	for tableReader.Read() {

		var (
			agencyId, agentId int
			err               error
		)

		agencyId, err = strconv.Atoi(tableReader.GetValue("agency_id"))
		check(err)

		agentId, err = strconv.Atoi(tableReader.GetValue("agent_id"))
		check(err)

		emailAction.SendTravelManagerActivation(&utils.EmailAddress{Name: "Room-Res", Email: "support@room-res.com"}, agencyId, agentId)
	}

}

func check(e error) {
	if e != nil {
		panic(e)
	}
}
