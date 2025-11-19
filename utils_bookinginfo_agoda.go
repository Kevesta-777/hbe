package main

import (
	"bytes"
	"fmt"
	"github.com/jinzhu/gorm"
	"github.com/joho/godotenv"
	"log"
	"roomres/action"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"

	"roomres/api/config"
)

var (
	repositoryFactory *repository.RepositoryFactory
	itineraryAction   *action.ItineraryAction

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

	DownloadBookingInfo()
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}

	//appDB.Close()
}

func DownloadBookingInfo() {

	//bookingInfoItems := itineraryAction.GetBookingInfos([]int{444449})

	bookingRepository := repositoryFactory.CreateBookingRepository()

	bookings := bookingRepository.ListByStatusCheckInDatesProvidersProfiles(
		[]int{repository.BookingStatusConfirmed, repository.BookingStatusCancelledWithCharges, repository.BookingStatusItineraryHold},
		"2023-03-11", "2030-02-10",
		[]int{6}, []int{2})

	var buf bytes.Buffer
	counter := 0

	fmt.Println("TOTAL #", len(bookings))

	for i, booking := range bookings {

		bookingInfo := itineraryAction.GetBookingInfo(booking)

		fmt.Println("#", i, booking.BookingId, booking.CheckIn, bookingInfo.BookingId, ">>", bookingInfo.BookNowPayLaterDate, "<<")

		buf.WriteString(fmt.Sprintln(booking.BookingId, bookingInfo.BookingId, booking.CheckIn.Format(utils.LayoutYYYYMMDD), booking.ProviderTotal, bookingInfo.BookNowPayLaterDate))

		if i > 20000 {
			break
		}
	}

	fmt.Println("LOGS ---------- #", counter)
	fmt.Println(buf.String())
}

func Init() {

	conf = config.LoadConfiguration("./config/config.json")
	fmt.Println("Config Load completed")

	fmt.Println("Connecting DB...")
	//appDB = db.New(conf)

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()
	//repositoryFactoryLog := repository.NewRepositoryFactoryByName("LOG")
	profileRepository := repositoryFactory.CreateProfileRepository()
	profile := profileRepository.Get(1, true)

	//profiles := repositoryFactory.CreateProfileRepository().Map(true)

	itineraryAction = action.NewItineraryAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		Profile: profile,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               utils.CreateRootLogScope(),
	})

	return
}
