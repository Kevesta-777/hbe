package main

import (
	"bytes"
	"fmt"
	"github.com/jinzhu/gorm"
	"github.com/joho/godotenv"
	"log"
	"os"
	"roomres/action"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strconv"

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

	if len(os.Args) != 4 {

		fmt.Println("os.Args are missing")

		return
	}

	createdFrom := os.Args[1]
	createdTo := os.Args[2]
	bookingStatus, err := strconv.Atoi(os.Args[3])

	if err != nil {
		fmt.Println("os.Args, booking status is incorrect", err)
	}

	DownloadBookingInfo(createdFrom, createdTo, bookingStatus)

	//DownloadBookingInfoByBookingIds([]int{438633, 438101, 472714, 429877})

	//DownloadBookingInfoByBookingIds([]int{662010})
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}

	//appDB.Close()
}

func DownloadBookingInfo(createdFrom, createdTo string, bookingStatus int) {

	//bookingInfoItems := itineraryAction.GetBookingInfos([]int{444449})

	bookingRepository := repositoryFactory.CreateBookingRepository()

	/*
		bookings := bookingRepository.ListByStatusCreationDatesProviders(
			[]int{repository.BookingStatusConfirmed},
			"2024-03-01", "2024-04-01",
			[]int{18, 19})

	*/

	bookings := bookingRepository.ListByStatusCreationDatesProviders(
		[]int{bookingStatus},
		createdFrom, createdTo,
		[]int{18, 19})

	var buf bytes.Buffer
	counter := 0

	fmt.Println("TOTAL #", len(bookings))

	for i, booking := range bookings {

		bookingInfo := itineraryAction.GetBookingInfo(booking)

		var freePolicy = ""
		if booking.BookingDetails == nil {
			freePolicy = "booking.BookingDetails not found"
		} else {
			freePolicy = booking.BookingDetails.FreeCancellation
		}

		fmt.Println(len(bookings), "#", i, booking.BookingId, booking.CheckIn, bookingInfo.BookingId, ">>", bookingInfo.NonRefundableDateRanges, "<<|", freePolicy, "|<<")

		if len(bookingInfo.NonRefundableDateRanges) > 0 {
			buf.WriteString(fmt.Sprintln(booking.BookingId, bookingInfo.BookingId, booking.CheckIn, bookingInfo.NonRefundableDateRanges, "<<|", freePolicy, "|<<"))
			counter++
		}

		if i > 20000 {
			break
		}
	}

	fmt.Println("LOGS ---------- #", counter)
	fmt.Println(buf.String())
}

func DownloadBookingInfoByBookingIds(bookingIds []int) {

	//bookingInfoItems := itineraryAction.GetBookingInfos([]int{444449})

	bookingRepository := repositoryFactory.CreateBookingRepository()

	bookings := bookingRepository.GetBookings(bookingIds)

	var buf bytes.Buffer
	counter := 0

	fmt.Println("TOTAL #", len(bookings))

	for i, booking := range bookings {
		bookingRepository.Decode(booking)

		bookingInfo := itineraryAction.GetBookingInfo(booking)

		var freePolicy = ""
		if booking.BookingDetails == nil {
			freePolicy = "booking.BookingDetails not found"
		} else {
			freePolicy = booking.BookingDetails.FreeCancellation
		}

		fmt.Println("#", i, booking.BookingId, booking.CheckIn, bookingInfo.BookingId, ">>", bookingInfo.NonRefundableDateRanges, "<<|", freePolicy, "|<<")

		if len(bookingInfo.NonRefundableDateRanges) > 0 {
			buf.WriteString(fmt.Sprintln(booking.BookingId, bookingInfo.BookingId, booking.CheckIn, bookingInfo.NonRefundableDateRanges, "<<|", freePolicy, "|<<"))
			counter++
		}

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
