package main

import (
	"fmt"
	"log"
	"os"
	"roomres/action/hotelprovidercontent"
	"roomres/action/strategy"
	hbe "roomres/hbe"
	"roomres/hbemodels/models"
	repository "roomres/repository"
	"roomres/rrcontext"
	roomresutils "roomres/utils"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

var repositoryFactory *repository.RepositoryFactory
var profiles []*repository.Profile
var provider models.IHotelBookingProvider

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
	{
		logging = (os.Args[4] == "1")
	}

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Init()

	var processBookingReport = func(bookingReport *models.BookingReportResponse) {

		report := FilterBookings(bookingReport)
		reconcilations := ReconcileBookingReport(report)

		if logging {
			fmt.Println("Reconcile records", len(reconcilations))
		}

		PrintReconcilations(reconcilations)
	}

	DownloadBookingReport(providerId, dateFrom, dateTo, processBookingReport)

	/*
		report := FilterBookings(DownloadBookingReport(providerId, dateFrom, dateTo))
		reconcilations := ReconcileBookingReport(report)
		PrintReconcilations(reconcilations)

	*/

	//PrintBookingsReport(report)
}

type ReportReconcilationItem struct {
	Internal *repository.BookingExtView
	External *models.BookingReport
}

func ReconcileBookingReport(bookingReport *models.BookingReportResponse) []*ReportReconcilationItem {

	bookingRepository := repositoryFactory.CreateBookingRepository()
	reconcilationItems := []*ReportReconcilationItem{}

	for _, externalBooking := range bookingReport.Bookings {

		item := &ReportReconcilationItem{External: externalBooking}

		bookingId, err := strconv.Atoi(externalBooking.InternalRef)
		if err == nil && bookingId > 0 {
			booking := bookingRepository.GetExtView(bookingId)
			item.Internal = booking
		} else {
			booking := bookingRepository.GetBySupplierRef(providerId, externalBooking.InternalRef)
			if booking != nil {
				item.Internal = bookingRepository.GetExtView(booking.BookingId)

				// reduce memory usage
				item.Internal.Details = ""
				item.Internal.BookingDetails = nil
			}
		}

		reconcilationItems = append(reconcilationItems, item)
	}

	return reconcilationItems
}

func FilterBookings(originalReport *models.BookingReportResponse) *models.BookingReportResponse {

	filteredReport := &models.BookingReportResponse{Bookings: []*models.BookingReport{}}
	indexedItems := map[string]*models.BookingReport{}

	for _, item := range originalReport.Bookings {

		if _, ok := indexedItems[item.Ref]; ok {
			continue
		} else {
			indexedItems[item.Ref] = item
			filteredReport.Bookings = append(filteredReport.Bookings, item)
		}
	}

	return filteredReport
}

func DownloadBookingReport(providerId int, from, to string, processBookingReport func(bookingReport *models.BookingReportResponse)) *models.BookingReportResponse {

	//logScope := CreateRootLogScope()

	fromDate, _ := time.Parse(roomresutils.LayoutYYYYMMDD, from)
	toDate, _ := time.Parse(roomresutils.LayoutYYYYMMDD, to)

	localFromDate := fromDate

	completeResponse := &models.BookingReportResponse{Bookings: []*models.BookingReport{}}

	for {

		localToDate := localFromDate.AddDate(0, 0, 1)

		if toDate.Before(localToDate) {
			localToDate = toDate
		}

		if logging {
			fmt.Printf("period %s  - %s \n", localFromDate.Format(roomresutils.LayoutYYYYMMDD), localToDate.Format(roomresutils.LayoutYYYYMMDD))
		}

		periodBookings := 0

		for {

			request := &models.BookingReportRequest{
				BookingDateFrom:  localFromDate,
				BookingDateTo:    localToDate,
				BookingIndexFrom: periodBookings + 1,
			}

			request.ProviderId = providerId
			request.AgencyId = 1

			response := provider.ListBookingReport(request)

			//fmt.Printf("%v", response)

			completeResponse.Bookings = append(completeResponse.Bookings, response.Bookings...)

			periodBookings += len(response.Bookings)

			if logging {
				fmt.Printf("period %s  - %s  - %d \n", localFromDate.Format(roomresutils.LayoutYYYYMMDD), localToDate.Format(roomresutils.LayoutYYYYMMDD), periodBookings)
			}

			if !response.MoreBookings {
				break
			}

		}

		if len(completeResponse.Bookings) > 100 {
			if logging {
				fmt.Println("Process records: ", len(completeResponse.Bookings))
			}
			processBookingReport(completeResponse)
			completeResponse.Bookings = []*models.BookingReport{}
		}

		localFromDate = localToDate.AddDate(0, 0, 1)

		if toDate.Before(localFromDate) {
			break
		}
	}

	processBookingReport(completeResponse)

	return completeResponse
}

func DownloadBookingReport_(providerId int) *models.BookingReportResponse {

	now := time.Now()

	logScope := roomresutils.CreateRootLogScope()

	engine := hbe.NewHotelBookingEngine(logScope, repositoryFactory, profiles, nil, nil, nil)

	request := &models.BookingReportRequest{
		BookingDateFrom: time.Date(2017, 5, 1, 0, 0, 0, 0, time.UTC),
		BookingDateTo:   time.Date(2017, 5, 6, 0, 0, 0, 0, time.UTC),
	}

	request.ProviderId = providerId
	request.AgencyId = 1

	totalResponse := &models.BookingReportResponse{Bookings: []*models.BookingReport{}}

	for {

		response := engine.ListBookingReport(request)

		totalResponse.Bookings = append(totalResponse.Bookings, response.Bookings...)

		/*
		   for _, booking := range response.Bookings {
		     fmt.Printf("booking %v \n", booking)
		   }
		*/

		request.BookingDateFrom = request.BookingDateTo.AddDate(0, 0, 1)
		request.BookingDateTo = request.BookingDateTo.AddDate(0, 0, 5)

		if now.Before(request.BookingDateFrom) {
			break
		}
	}

	return totalResponse
}

func ReconcileBookingReport_(bookingReport *models.BookingReportResponse) {

	bookingRepository := repositoryFactory.CreateBookingRepository()
	hotelRepository := repositoryFactory.CreateHotelRepository()

	for _, booking := range bookingReport.Bookings {

		if booking.Status == models.BookingReportStatusConfirmed {

			bookingId, _ := strconv.Atoi(booking.InternalRef)

			b := bookingRepository.Get(bookingId)

			if b == nil {
				continue
			}

			h := hotelRepository.Get(b.HotelId)

			fmt.Printf("%s\t%s\t%s\t%s\t%s\n", booking.InternalRef, h.Name, h.City, booking.HotelName, booking.CityName)
		}
	}

}

func PrintBookingsReport(bookingReport *models.BookingReportResponse) {

	for _, booking := range bookingReport.Bookings {

		if booking.Status != models.BookingReportStatusConfirmed {
			continue
		}

		fmt.Printf("%s\t%s\t%s\t%s\t%s\t%d\t%.3f\t%s\t%s\n",
			booking.InternalRef,
			booking.Ref,
			booking.CheckIn.Format("2006-01-02"),
			booking.CheckOut.Format("2006-01-02"),
			booking.BookingDate.Format("2006-01-02"),
			booking.NoRooms,
			booking.Total,
			booking.HotelName,
			booking.CityName)
	}
}

func PrintReconcilations(reconcilations []*ReportReconcilationItem) {

	for _, item := range reconcilations {

		if logging {
			fmt.Println("Reconcile record", item.External.Ref)
		}

		internalBooking := item.Internal

		if internalBooking == nil {
			fmt.Printf("%d\t%d\t%s\t%s\t%s\t%s\t%.3f\t%s\t%s\t%s\t%s\t",
				0, 0,
				"",
				"",
				"",
				"",
				0.0,
				"",
				"",
				"",
				"",
			)
		} else {

			if internalBooking != nil && internalBooking.Hotel != nil {
				fmt.Printf("%d\t%d\t%s\t%s\t%s\t%s\t%.3f\t%s\t%s\t%d\t%s\t%s\t%s\t",
					internalBooking.BookingId,
					internalBooking.ProfileId,
					"",
					internalBooking.CheckIn.Format(roomresutils.LayoutYYYYMMDD),
					internalBooking.CheckOut.Format(roomresutils.LayoutYYYYMMDD),
					"",
					internalBooking.ProviderTotal,
					internalBooking.Hotel.Name,
					internalBooking.Hotel.City,
					internalBooking.Status,
					func() string {
						if internalBooking.PaidAt.Valid {
							return internalBooking.PaidAt.Time.Format(roomresutils.LayoutYYYYMMDD)
						} else {
							return ""
						}
					}(),
					func() string {
						if internalBooking.CancelledAt.Valid {
							return internalBooking.CancelledAt.Time.Format(roomresutils.LayoutYYYYMMDD)
						} else {
							return ""
						}
					}(),
					internalBooking.CreatedAt.Format(roomresutils.LayoutYYYYMMDD),
				)
			}

		}

		externalBooking := item.External

		BookNowPayLaterDate := ""

		if externalBooking.BookNowPayLaterDate.Valid {
			BookNowPayLaterDate = externalBooking.BookNowPayLaterDate.Time.Format(roomresutils.LayoutYYYYMMDD)
		}

		fmt.Printf("%s\t%s\t%s\t%s\t%s\t%d\t%.3f\t%s\t%s\t%s\t%s\t%d\t%s\n",
			externalBooking.InternalRef,
			externalBooking.Ref,
			externalBooking.CheckIn.Format(roomresutils.LayoutYYYYMMDD),
			externalBooking.CheckOut.Format(roomresutils.LayoutYYYYMMDD),
			"",
			externalBooking.NoRooms,
			externalBooking.Total,
			externalBooking.Currency,
			externalBooking.HotelName,
			externalBooking.CityName,
			externalBooking.StatusRaw,
			externalBooking.Status,
			BookNowPayLaterDate,
		)
	}
}

func Init() {

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()
	repositoryFactoryLog := repository.NewRepositoryFactoryByName("LOG")

	profileRepository := repositoryFactory.CreateProfileRepository()
	profiles = profileRepository.List(true)
	profilesMap := profileRepository.Map(true)

	strategyAction := strategy.NewStrategyAction(&rrcontext.Context{
		User:                 nil,
		Agency:               nil,
		Profiles:             profilesMap,
		RepositoryFactory:    repositoryFactory,
		RepositoryFactoryLog: repositoryFactoryLog,
		Log:                  roomresutils.CreateRootLogScope(),
	})

	hotelProviderContentAction := hotelprovidercontent.NewHotelProviderContentAction(&rrcontext.Context{
		User:                 nil,
		Agency:               nil,
		Profiles:             profilesMap,
		RepositoryFactory:    repositoryFactory,
		RepositoryFactoryLog: repositoryFactoryLog,
		Log:                  roomresutils.CreateRootLogScope(),
	})

	logScope := roomresutils.CreateRootLogScope()

	engine := hbe.NewHotelBookingEngine(logScope, repositoryFactory, profiles, strategyAction, hotelProviderContentAction, nil)
	provider = engine.CreateBookingProvider(providerId, 1, 1, 0)
	provider.Init()

}
