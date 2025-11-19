package main

import (
	"fmt"
	"log"
	"roomres/api/config"
	"roomres/repository"
	"strings"
	"testing"

	"github.com/joho/godotenv"

	uuid "github.com/satori/go.uuid"
)

var (
	repositoryFactory *repository.RepositoryFactory

	//appDB *gorm.DB
	conf *config.Config
)

func Init() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	conf = config.LoadConfiguration("./config/config.json")
	fmt.Println("Config Load completed")

	fmt.Println("Connecting DB...")
	//appDB = db.New(conf)

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

}

func TestBookingNotesUpdate(t *testing.T) {

	Init()

	bookingRepository := repositoryFactory.CreateBookingRepository()

	booking := bookingRepository.Get(73849)

	testMessage := fmt.Sprintf("\ntest %s", uuid.Must(uuid.NewV4()))

	booking.BookingDetails.Notes += testMessage

	err := bookingRepository.UpdateBookingDetails(repository.BookingDetailsUpdateFlagNotes, booking.BookingId, booking.BookingDetails)

	if err != nil {
		log.Printf("TestBookingNotesUpdate FAILED, %s \n", err)
		t.FailNow()
		return
	}

	updatedBooking := bookingRepository.Get(booking.BookingId)

	if updatedBooking.BookingDetails != nil {

		if strings.Contains(updatedBooking.BookingDetails.Notes, testMessage) {

			log.Printf("TestBookingNotesUpdate SUCCESS \n")

			return
		}
	}

	log.Printf("TestBookingNotesUpdate FAILED, %s not found in %d \n", testMessage, booking.BookingId)
}
