package main

import (
	"fmt"
	"log"
	"os"
	hbe "roomres/hbe"
	"roomres/hbemodels/models"
	"roomres/providers/providerimport"
	repository "roomres/repository"
	roomresutils "roomres/utils"
	"strconv"

	. "github.com/ahmetb/go-linq"
	"github.com/joho/godotenv"
)

var repositoryFactory *repository.RepositoryFactory
var profiles []*repository.Profile
var providers []models.IHotelBookingProvider

var (
	dateFrom   string
	dateTo     string
	providerId int

	logging bool = true
)

func main() {

	{
		var err error
		providerId, err = strconv.Atoi(os.Args[1])
		if err != nil {
			panic(err)
		}
	}
	{
		dateFrom = os.Args[2]
	}
	{
		dateTo = os.Args[3]
	}

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	fmt.Printf("Initializing...\n")

	Init()

	fmt.Printf("Initialized.\n")
	repositoryFactory.GetConnection().AutoMigrate(&repository.SupplierBooking{})

	fmt.Printf("ImportProvider - Processing for Provider [1].\n")
	report1 := providerimport.FilterBookings(providerimport.DownloadBookingReport(providerId, dateFrom, dateTo, providers[0]))
	providerimport.SaveBookings(repositoryFactory, providerId, report1.Bookings, 1)

	fmt.Printf("ImportProvider - Processing for Provider [2].\n")
	report2 := providerimport.FilterBookings(providerimport.DownloadBookingReport(providerId, dateFrom, dateTo, providers[1]))
	From(report2.Bookings).Where(func(i interface{}) bool {
		ref := i.(*models.BookingReport).Ref

		count := From(report1.Bookings).Where(func(report interface{}) bool {
			return report.(*models.BookingReport).Ref == ref
		}).Count()
		return count == 0
	}).ToSlice(&report2.Bookings)
	providerimport.SaveBookings(repositoryFactory, providerId, report2.Bookings, 2)
}

func Init() {

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()

	profileRepository := repositoryFactory.CreateProfileRepository()
	profiles = profileRepository.List(true)

	logScope := roomresutils.CreateRootLogScope()

	engine := hbe.NewHotelBookingEngine(logScope, repositoryFactory, profiles, nil, nil, nil)
	providers = append(providers, engine.CreateBookingProviderUsingProfileId(providerId, 1))
	providers = append(providers, engine.CreateBookingProviderUsingProfileId(providerId, 2))
	providers = append(providers, engine.CreateBookingProviderUsingProfileId(providerId, 3))
	providers[0].Init()
	providers[1].Init()
	providers[2].Init()
}
