package providerimport

import (
	"fmt"
	hbe "roomres/hbe"
	"roomres/hbemodels/models"
	repository "roomres/repository"
	roomresutils "roomres/utils"
	"time"

	. "github.com/ahmetb/go-linq"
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

// func main() {

// 	{
// 		var err error
// 		providerId, err = strconv.Atoi(os.Args[1])
// 		if err != nil {
// 			panic(err)
// 		}
// 	}
// 	{
// 		dateFrom = os.Args[2]
// 	}
// 	{
// 		dateTo = os.Args[3]
// 	}

// 	err := godotenv.Load()
// 	if err != nil {
// 		log.Fatal("Error loading .env file")
// 	}

// 	fmt.Printf("Initializing...\n")

// 	Init()

// 	fmt.Printf("Initialized.\n")
// 	repositoryFactory.GetConnection().AutoMigrate(&repository.SupplierBooking{})
// 	report := FilterBookings(DownloadBookingReport(providerId, dateFrom, dateTo, providers[0]))
// 	SaveBookings(providerId, report.Bookings)
// 	report = FilterBookings(DownloadBookingReport(providerId, dateFrom, dateTo, providers[1]))
// 	SaveBookings(providerId, report.Bookings)
// 	OverallErrorCheckAndUpdate(providerId)
// }

func ImportProvider(providerId int, dateFrom string, dateTo string) {
	fmt.Printf("ImportProvider - Initializing...\n")

	Init(providerId)

	fmt.Printf("ImportProvider - Initialized.\n")
	repositoryFactory.GetConnection().AutoMigrate(&repository.SupplierBooking{})

	fmt.Printf("ImportProvider - Processing for Provider [1].\n")
	report1 := FilterBookings(DownloadBookingReport(providerId, dateFrom, dateTo, providers[0]))
	SaveBookings(repositoryFactory, providerId, report1.Bookings, 1)

	fmt.Printf("ImportProvider - Processing for Provider [2].\n")
	report2 := FilterBookings(DownloadBookingReport(providerId, dateFrom, dateTo, providers[1]))
	From(report2.Bookings).Where(func(i interface{}) bool {
		ref := i.(*models.BookingReport).Ref

		count := From(report1.Bookings).Where(func(report interface{}) bool {
			return report.(*models.BookingReport).Ref == ref
		}).Count()
		return count == 0
	}).ToSlice(&report2.Bookings)
	SaveBookings(repositoryFactory, providerId, report2.Bookings, 2)
	//OverallErrorCheckAndUpdate(repositoryFactory, providerId)
}

type ReportReconcilationItem struct {
	Internal *repository.BookingExtView
	External *models.BookingReport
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

func DownloadBookingReport(providerId int, from, to string, provider models.IHotelBookingProvider) *models.BookingReportResponse {

	//logScope := CreateRootLogScope()

	fromDate, _ := time.Parse(roomresutils.LayoutYYYYMMDD, from)
	toDate, _ := time.Parse(roomresutils.LayoutYYYYMMDD, to)

	localFromDate := fromDate

	completeResponse := &models.BookingReportResponse{Bookings: []*models.BookingReport{}}

	for {

		localToDate := localFromDate.AddDate(0, 0, 5)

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

			fmt.Printf("%v", response)

			completeResponse.Bookings = append(completeResponse.Bookings, response.Bookings...)

			periodBookings += len(response.Bookings)

			if logging {
				fmt.Printf("period %s  - %s  - %d \n", localFromDate.Format(roomresutils.LayoutYYYYMMDD), localToDate.Format(roomresutils.LayoutYYYYMMDD), periodBookings)
			}

			if !response.MoreBookings {
				break
			}
		}

		localFromDate = localToDate.AddDate(0, 0, 1)

		if toDate.Before(localFromDate) {
			break
		}
	}

	return completeResponse
}

func SaveBookings(repositoryFactory *repository.RepositoryFactory, providerId int, books []*models.BookingReport, profileId int) {
	fmt.Printf("SaveBookings = %d\n", len(books))
	supplierBookingRepository := repositoryFactory.CreateSupplierBookingRepository()
	for _, book := range books {
		//get booking id from bookings
		oldBooking := supplierBookingRepository.GetByReference(providerId, book.Ref)

		if oldBooking != nil {
			oldBooking.InternalRef = book.InternalRef
			oldBooking.CheckIn = book.CheckIn
			oldBooking.CheckOut = book.CheckOut
			oldBooking.BookingDate = book.BookingDate
			oldBooking.HotelSupplierRef = book.HotelSupplierRef
			oldBooking.HotelName = book.HotelName
			oldBooking.CityName = book.CityName
			oldBooking.StatusRaw = book.StatusRaw
			oldBooking.Status = int(book.Status)
			oldBooking.NoRooms = book.NoRooms
			oldBooking.Total = book.Total
			oldBooking.Refunded = book.Refunded
			oldBooking.Currency = book.Currency
			oldBooking.FreeCancellation = book.FreeCancellation
			oldBooking.CancelPolicies = book.CancellationPolicy
			oldBooking.Detail = book.Detail
			supplierBookingRepository.Update(oldBooking)
		} else {
			supplierBookingRepository.Create(&repository.SupplierBooking{
				ProviderId:  providerId,
				Ref:         book.Ref,
				InternalRef: book.InternalRef,

				CheckIn:     book.CheckIn,
				CheckOut:    book.CheckOut,
				BookingDate: book.BookingDate,

				HotelSupplierRef: book.HotelSupplierRef,
				HotelName:        book.HotelName,
				CityName:         book.CityName,
				StatusRaw:        book.StatusRaw,
				Status:           int(book.Status),
				NoRooms:          book.NoRooms,
				Total:            book.Total,
				Refunded:         book.Refunded,
				Currency:         book.Currency,
				FreeCancellation: book.FreeCancellation,
				CancelPolicies:   book.CancellationPolicy,
				Detail:           book.Detail,
				ProfileId:        profileId,
			})
		}
	}
}

func OverallErrorCheckAndUpdate(repositoryFactory *repository.RepositoryFactory, providerId int) {
	supplierBookingRepository := repositoryFactory.CreateSupplierBookingRepository()

	supplierBookingRepository.UpdateIsError(providerId)
	supplierBookingRepository.UpdateIsMismatchAmount(providerId)
	supplierBookingRepository.UpdateIsMismatchCancellation(providerId)
}

func Init(providerId int) {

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
