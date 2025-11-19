package main

import (
	"fmt"
	"log"
	"os"
	"roomres/action/email"
	"strings"

	"roomres/action"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"

	"github.com/joho/godotenv"
)

var (
	repositoryFactory *repository.RepositoryFactory
	emailAction       *email.EmailAction
	bookingAction     *action.BookingAction
)

func main() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	if len(os.Args) == 0 {
		return
	}

	emails := os.Args[1]
	emailArray := strings.Split(emails, ",")

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()
	profileRepository := repositoryFactory.CreateProfileRepository()
	profile := profileRepository.Get(1, true)
	fmt.Println("profile-:", profile)
	emailAction = email.NewEmailAction(&rrcontext.Context{
		User:              nil,
		Agency:            nil,
		Profile:           profile,
		Request:           nil,
		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	bookingAction = action.NewBookingAction(&rrcontext.Context{
		User:              nil,
		Agency:            nil,
		Profile:           profile,
		Request:           nil,
		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	searchItem := &repository.BookingHeldSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 100
	searchItem.Field = "failToCancel"

	bookings, totalCount, err := bookingAction.GetHeldBookings(searchItem)

	if err != nil {
		log.Println(err)
	} else {
		emailAction.SendEmailAutoCancelledHelds(emailArray, bookings, totalCount)
	}

}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}
}
