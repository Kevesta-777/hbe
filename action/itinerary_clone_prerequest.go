package action

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"roomres/action/attraction"
	"roomres/action/email"
	"roomres/action/gst"
	hotelprovidercontent2 "roomres/action/hotelprovidercontent"
	"roomres/action/loyalty"
	"roomres/action/margin"
	"roomres/action/multitour"
	"roomres/action/strategy"
	utils2 "roomres/action/utils"
	"roomres/bokun"
	"roomres/carrental"
	"roomres/hbemodels"
	"roomres/hbemodels/commissionprovider"
	"roomres/hbemodels/models"
	"roomres/holidaytaxis"
	"roomres/model"
	"roomres/model/hotelprovidercontent"
	strategy2 "roomres/model/strategy"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strconv"
	"strings"
	"sync"
	"time"

	. "github.com/ahmetb/go-linq"
)

type ItineraryCloneAction struct {
	Context          *rrcontext.Context
	HbeClient        *hbemodels.HbeClient
	HolidayTaxClient *holidaytaxis.HolidayTaxClient

	EventAction   *EventAction
	PaymentAction *PaymentAction
	TroovoAction  *TroovoAction
	GstAction     *gst.GstAction

	//CommissionProvider commissionprovider.ICommissionProvider
	MarginAction *margin.MarginAction
	EmailAction  *email.EmailAction

	LoyaltyAction              *loyalty.LoyaltyAction
	UserTransactionAction      *UserTransactionAction
	BookingAction              *BookingAction
	TransferAction             *TransferAction
	AttractionAction           *attraction.AttractionAction
	ProfileAction              *ProfileAction
	ItineraryAction            *ItineraryAction
	HotelDetailAction          *HotelDetailAction
	MultiTourAction            *multitour.MultiTourAction
	HotelProviderContentAction *hotelprovidercontent2.HotelProviderContentAction
	StrategyAction             *strategy.StrategyAction

	BookingRepository               repository.IBookingRepository
	BookingItineraryRepository      repository.IBookingItineraryRepository
	HotelRepository                 repository.IHotelRepository
	AgencyRepository                repository.IAgencyRepository
	UserRepository                  repository.IUserRepository
	HotelMappingRepository          repository.IHotelMappingRepository
	ProviderRepository              repository.IProviderRepository
	TransferBookingRepository       repository.ITransferBookingRepository
	ProfileRepository               repository.IProfileRepository
	AffiliateProfileRepository      repository.IAffiliateProfileRepository
	ItineraryReportRepository       repository.IItineraryReportRepository
	BookingSupplierInfoRepository   repository.IBookingSupplierInfoRepository
	AttractionBookingRepository     repository.IAttractionBookingRepository
	AttractionDestinationRepository repository.IAttractionDestinationRepository
	HotelDescriptionRepository      repository.IHotelDescriptionRepository
	ExternalHashTableRepository     repository.IExternalHashTableRepository

	CarRentalClient *carrental.CarRentalClient
	BokunApiClient  *bokun.BokunApiClient

	Log utils.ILog
}

func NewItineraryCloneAction(context *rrcontext.Context) *ItineraryCloneAction {
	htProfile := context.Profile.GetVariableValueOrEmpty(repository.HolidayTaxisSettingsEnum)

	return &ItineraryCloneAction{
		Context:          context,
		HbeClient:        hbemodels.NewHbeClientWithDefaults(context),
		HolidayTaxClient: holidaytaxis.NewTransferBookingProviderByDbProfile(htProfile, context.Log),

		EventAction:                NewEventAction(context),
		PaymentAction:              NewPaymentAction(context),
		TroovoAction:               NewTroovoAction(context),
		MarginAction:               margin.NewMarginAction(context),
		EmailAction:                email.NewEmailAction(context),
		LoyaltyAction:              loyalty.NewLoyaltyAction(context),
		UserTransactionAction:      NewUserTransactionAction(context),
		BookingAction:              NewBookingAction(context),
		TransferAction:             NewTransferAction(context),
		AttractionAction:           attraction.NewAttractionAction(context),
		GstAction:                  gst.NewGstAction(context),
		ProfileAction:              NewProfileAction(context),
		ItineraryAction:            NewItineraryAction(context),
		HotelDetailAction:          NewHotelDetailAction(context),
		MultiTourAction:            multitour.NewMultiTourAction(context),
		HotelProviderContentAction: hotelprovidercontent2.NewHotelProviderContentAction(context),
		StrategyAction:             strategy.NewStrategyAction(context),

		BookingRepository:               context.RepositoryFactory.CreateBookingRepository(),
		BookingItineraryRepository:      context.RepositoryFactory.CreateBookingItineraryRepository(),
		HotelRepository:                 context.RepositoryFactory.CreateHotelRepository(),
		AgencyRepository:                context.RepositoryFactory.CreateAgencyRepository(),
		UserRepository:                  context.RepositoryFactory.CreateUserRepository(),
		HotelMappingRepository:          context.RepositoryFactory.CreateHotelMappingRepository(),
		ProviderRepository:              context.RepositoryFactory.CreateProviderRepository(),
		TransferBookingRepository:       context.RepositoryFactory.CreateTransferBookingRepository(),
		ProfileRepository:               context.RepositoryFactory.CreateProfileRepository(),
		AffiliateProfileRepository:      context.RepositoryFactory.CreateAffiliateProfileRepository(),
		ItineraryReportRepository:       context.RepositoryFactory.CreateItineraryReportRepository(),
		BookingSupplierInfoRepository:   context.RepositoryFactory.CreateBookingSupplierInfoRepository(),
		AttractionBookingRepository:     context.RepositoryFactory.CreateAttractionBookingRepository(),
		AttractionDestinationRepository: context.RepositoryFactory.CreateAttractionDestinationRepository(),
		HotelDescriptionRepository:      context.RepositoryFactory.CreateHotelDescriptionRepository(),
		ExternalHashTableRepository:     context.RepositoryFactory.CreateExternalHashTableRepository(),

		CarRentalClient: carrental.NewCarRentalBookingProvider(context),
		BokunApiClient:  bokun.NewBokunApiBookingProvider(context),

		Log: context.Log,
	}
}

func (m *ItineraryCloneAction) ItineraryCloneStep1Open(request *model.RequestItineraryCloneStep1Open) (*model.ResponseItineraryCloneStep1Open, error) {
	//get max pax
	itinerary := m.ItineraryAction.LoadItineraryByStatus(request.ItineraryId, []int{
		repository.BookingStatusConfirmed,
		repository.BookingStatusItineraryDraft,
		repository.BookingStatusItineraryHold,
		repository.BookingStatusItineraryDeferred,
		repository.BookingStatusItineraryTemplate,
	})

	firstCheckIn := itinerary.FirstCheckIn.Time

	// if time.Now().After(firstCheckIn) {
	// 	firstCheckIn = time.Now().AddDate(0, 0, 42)
	// }

	result := &model.ResponseItineraryCloneStep1Open{
		FirstCheckIn: firstCheckIn,
		Adults:       0,
		Children:     0,
		Guests:       []*model.RoomGuest{},
	}

	var adults int = 0
	var children int = 0

	//check availability
	booking := From(itinerary.Bookings).OrderByDescending(func(item interface{}) interface{} {
		booking := item.(*repository.Booking)
		_adults := 0
		_children := 0
		for _, room := range booking.BookingDetails.Rooms {
			_adults += room.Adults
			_children += room.Children
		}

		return _adults + _children
	}).First()

	if booking != nil {
		for _, room := range booking.(*repository.Booking).BookingDetails.Rooms {
			adults += room.Adults
			children += room.Children

			if room.Guests != nil {
				for _, guest := range room.Guests {
					result.Guests = append(result.Guests, &model.RoomGuest{
						FirstName: "",
						LastName:  "",
						Type:      guest.Type,
						Age:       guest.Age,
						Title:     guest.Title,
					})
				}
			}
		}

		result.Adults = adults
		result.Children = children
	}

	//transfers
	transfers := []*model.TransferCloneBookingInfo{}
	for _, transfer := range itinerary.TransferBookings {
		details := &model.TransferDetails{}
		transferBookingInfo := &model.TransferCloneBookingInfo{
			OriginalBookngId: transfer.Id,
			TransferInfo:     &model.TransferSimpleInfo{},
		}

		json.Unmarshal([]byte(transfer.DetailsJson), &details)
		if details != nil && details.BookingRequest != nil {
			bookingRequest := details.BookingRequest
			transferBookingInfo.PickUptime = bookingRequest.PickupOneway
			transferData := bookingRequest.Request.Transfers[0]
			transferBookingInfo.TransferInfo.From = transferData.FromDetails.Name
			transferBookingInfo.TransferInfo.To = transferData.ToDetails.Name
			transferBookingInfo.TransferInfo.Adults = transferData.NoAdults
			transferBookingInfo.TransferInfo.Children = transferData.NoChildren
			transferBookingInfo.TransferInfo.Infants = transferData.NoInfants

			if transferData.FromDetails.Flight != nil {
				transferBookingInfo.Flight = transferData.FromDetails.Flight
			} else if transferData.ToDetails.Flight != nil {
				transferBookingInfo.Flight = transferData.ToDetails.Flight
			}

			if transferData.FromDetails.Cruise != nil {
				transferBookingInfo.Cruise = transferData.FromDetails.Cruise
			} else if transferData.ToDetails.Cruise != nil {
				transferBookingInfo.Cruise = transferData.ToDetails.Cruise
			}

			if transferData.FromDetails.Accommodation != nil {
				transferBookingInfo.Accommodation = transferData.FromDetails.Accommodation
			} else if transferData.ToDetails.Cruise != nil {
				transferBookingInfo.Accommodation = transferData.ToDetails.Accommodation
			}
		}

		transfers = append(transfers, transferBookingInfo)
	}

	result.Transfers = transfers

	//attractions
	attractions := []*model.AttractionCloneBookingInfo{}
	for _, attraction := range itinerary.AttractionBookings {
		activityDb, _ := model.NewAttractionBookingDbFromBooking(attraction)
		bookingRequest := activityDb.Details.BookingRequest
		attractions = append(attractions, &model.AttractionCloneBookingInfo{
			OriginalBookngId: attraction.BookingId,
			ActivityName:     activityDb.Details.ActivityDetail.Name,
			From:             bookingRequest.From,
			To:               bookingRequest.To,
			Passengers:       len(bookingRequest.Paxes),
			RateKey:          bookingRequest.RateKey,
			ActivityCode:     bookingRequest.ActivityCode,
			ModalityCode:     bookingRequest.ModalityCode,
			Answers:          bookingRequest.Answers,
		})

		attractionAdults := 0
		attractionChildren := 0
		for _, pax := range bookingRequest.Paxes {

			if pax.Type == "" {
				pax.Type = activityDb.Details.GetPaxType(pax.Age)
			}

			if pax.Type == "CHILD" {
				attractionChildren++
			} else {
				attractionAdults++
			}

			if attractionAdults > result.Adults {
				result.Adults++
				result.Guests = append(result.Guests, &model.RoomGuest{
					FirstName: "",
					LastName:  "",
					Type:      "AD",
					Age:       pax.Age,
					Title:     "",
				})
			}

			if attractionChildren > result.Children {
				result.Children++
				result.Guests = append(result.Guests, &model.RoomGuest{
					FirstName: "",
					LastName:  "",
					Type:      "CH",
					Age:       pax.Age,
					Title:     "",
				})
			}
		}
	}
	result.Attractions = attractions

	//car rentals
	carRentals := []*model.CarRentalCloneBookingInfo{}
	for _, carrental := range itinerary.CarRentalBookings {
		carrentalDB, _ := model.NewCarRentalBookingDbFromBooking(carrental)
		bookingRequest := carrentalDB.Details.BookingRequest
		carRentals = append(carRentals, &model.CarRentalCloneBookingInfo{
			OriginalBookngId: carrental.BookingId,
			From:             bookingRequest.From,
			To:               bookingRequest.To,
			HasAdditional:    bookingRequest.HasAdditional,
			Country:          bookingRequest.Country,
			StateCode:        bookingRequest.StateCode,
		})

		if result.Adults == 0 {
			//add main driver
			result.Adults++
			result.Guests = append(result.Guests, &model.RoomGuest{
				FirstName: "",
				LastName:  "",
				Type:      "AD",
				Title:     "",
			})
		}

		// if result.Adults == 1 && bookingRequest.HasAdditional {
		// 	result.Adults++
		// 	result.Guests = append(result.Guests, &model.RoomGuest{
		// 		FirstName: "",
		// 		LastName:  "",
		// 		Type:      "AD",
		// 		Title:     "",
		// 	})
		// }
	}
	result.CarRentals = carRentals

	//multitours
	multitours := []*model.MultiTourCloneBookingInfo{}
	for _, multitour := range itinerary.MultiTourBookings {
		activityDb, _ := model.NewMultiTourBookingDbFromBooking(multitour)
		bookingRequest := activityDb.Details.BookingRequest
		multitours = append(multitours, &model.MultiTourCloneBookingInfo{
			OriginalBookngId: multitour.BookingId,
			ActivityName:     activityDb.Details.ActivityDetail.Title,
			From:             bookingRequest.From,
			To:               bookingRequest.To,
			Passengers:       len(bookingRequest.Paxes),
			ActivityId:       bookingRequest.ActivityId,
			Paxes:            bookingRequest.Paxes,
			CheckoutRequest:  bookingRequest.CheckoutRequest,
		})

		multitourAdults := 0
		multitourChildren := 0
		for _, pax := range bookingRequest.Paxes {
			if pax.Type == "CHILD" {
				multitourChildren++
			} else {
				multitourAdults++
			}

			if multitourAdults > result.Adults {
				result.Adults++
				result.Guests = append(result.Guests, &model.RoomGuest{
					FirstName: "",
					LastName:  "",
					Type:      "AD",
					Age:       pax.Age,
					Title:     "",
				})
			}

			if multitourChildren > result.Children {
				result.Children++
				result.Guests = append(result.Guests, &model.RoomGuest{
					FirstName: "",
					LastName:  "",
					Type:      "CH",
					Age:       pax.Age,
					Title:     "",
				})
			}
		}
	}
	result.MultiTours = multitours

	return result, nil
}

func (m *ItineraryCloneAction) ItineraryCloneStep1Confirm(request *model.RequestItineraryCloneStep1Confirm) (*model.ResponseItineraryCloneStep1Confirm, error) {
	itinerary := m.ItineraryAction.LoadItineraryByStatus(request.OldItineraryId, []int{
		repository.BookingStatusConfirmed,
		repository.BookingStatusItineraryDraft,
		repository.BookingStatusItineraryHold,
		repository.BookingStatusItineraryDeferred,
		repository.BookingStatusItineraryTemplate,
	})

	newStartDate, _ := time.Parse(utils.LayoutYYYYMMDD, request.FirstCheckIn)
	oldStartDate := itinerary.FirstCheckIn.Time
	diffDate := newStartDate.Sub(oldStartDate)

	itinerary.Id = 0
	itinerary.OriginalItineraryId.Valid = true
	itinerary.OriginalItineraryId.Int64 = int64(request.OldItineraryId)
	if m.Context.User != nil {
		itinerary.UserId = m.Context.User.Id
	}
	if m.Context.Agency != nil {
		itinerary.AgencyId = m.Context.Agency.Id
	}
	if m.Context.Profile != nil {
		itinerary.ProfileId = m.Context.Profile.Id
	}
	itinerary.FirstCheckIn = utils.NullTime{Valid: true, Time: newStartDate}

	oldItineraryCode := itinerary.Code
	itinerary.Code = ""
	itinerary.Status = 112
	itinerary.HoldAt = utils.NullTime{Valid: false}

	itinerary.ActionId = ""

	itinerary.PaidAt = utils.NullTime{Valid: false}
	itinerary.PaymentRef = ""
	itinerary.CreatedAt = time.Now().UTC()
	itinerary.UpdatedAt = time.Now().UTC()

	itinerary.TemplateAccessType = 0
	itinerary.TemplateAccessDetail.Valid = false

	m.BookingItineraryRepository.Save(itinerary) //TODO: looks redundant (saved again below), consider removing.
	firstName := ""
	lastName := ""

	firstName = request.AdultGuests[0].FirstName
	lastName = request.AdultGuests[0].LastName

	itinerary.Code = fmt.Sprintf("%s%d",
		strings.ToUpper(firstName[0:1])+strings.ToUpper(lastName[0:1]),
		itinerary.Id)

	itinerary.Name = fmt.Sprintf("%s %s", firstName, lastName)

	m.BookingItineraryRepository.Save(itinerary)

	m.CloneItineraryTransfer(itinerary, request, repository.BookingStatusItineraryPreRequest)
	m.CloneItineraryAttraction(itinerary, request, firstName, lastName, repository.BookingStatusItineraryPreRequest)
	m.CloneItineraryCarRental(itinerary, request, firstName, lastName, repository.BookingStatusItineraryPreRequest)
	m.CloneItineraryMultiTour(itinerary, request, firstName, lastName, repository.BookingStatusItineraryPreRequest)
	m.CloneItineraryHotel(itinerary, request, firstName, lastName, diffDate, repository.BookingStatusItineraryPreRequest)

	cloneTransfers := m.RefreshTransferBookings(itinerary.TransferBookings)
	cloneAttractionBookings := m.RefreshAttractionBookings(itinerary.AttractionBookings)
	cloneCarRentalBookings := m.RefreshCarRentalBookings(itinerary.CarRentalBookings)
	cloneMultiTourBookings := m.RefreshMultiTourBookings(itinerary.MultiTourBookings)
	cloneBookings := m.RefreshHotelBookings(itinerary.Bookings)

	fmt.Println("******************clone result", len(cloneTransfers), len(cloneAttractionBookings), len(cloneMultiTourBookings), len(cloneBookings))
	From(cloneBookings).Sort(func(i interface{}, j interface{}) bool {

		booking1 := i.(*model.CloneBooking)
		booking2 := j.(*model.CloneBooking)

		return booking1.CheckIn.Before(booking2.CheckIn)

	}).ToSlice(&cloneBookings)

	itineraryNew := m.ItineraryAction.GetItinerary(itinerary.Id)
	result := &model.ItineraryCloneUnavailableSummary{
		OldItineraryCode: oldItineraryCode,
		FirstCheckIn:     request.FirstCheckIn,
		CloneBookings:    []*model.CloneBookingWithSummary{},
	}

	for _, cloneTransfer := range cloneTransfers {
		cloneBookingWithSummary := &model.CloneBookingWithSummary{
			BookingId:     cloneTransfer.BookingId,
			ProductTypeId: cloneTransfer.ProductTypeId,
			Success:       cloneTransfer.Success,
			CheckIn:       cloneTransfer.CheckIn,
			CheckOut:      cloneTransfer.CheckOut,
		}

		iTransferBooking := From(itineraryNew.TransferBookings).Where(func(i interface{}) bool {
			return i.(*repository.TransferBooking).Id == cloneTransfer.BookingId
		}).First()

		if iTransferBooking == nil {
			continue
		}

		transferBooking := iTransferBooking.(*repository.TransferBooking)

		details := &model.TransferDetails{}

		json.Unmarshal([]byte(transferBooking.DetailsJson), &details)
		if details != nil && details.BookingRequest != nil {
			bookingRequest := details.BookingRequest
			transferData := bookingRequest.Request.Transfers[0]

			cloneBookingWithSummary.CloneSummary = fmt.Sprintf("Transfer from %s to %s - %d customers - %s",
				transferData.FromDetails.Name,
				transferData.ToDetails.Name,
				transferData.NoAdults+transferData.NoChildren+transferData.NoInfants,
				transferBooking.PickupOneway.Format("2 January"),
			)
		}

		result.CloneBookings = append(result.CloneBookings, cloneBookingWithSummary)
	}

	for _, cloneAttractBooking := range cloneAttractionBookings {
		cloneBookingWithSummary := &model.CloneBookingWithSummary{
			BookingId:     cloneAttractBooking.BookingId,
			ProductTypeId: cloneAttractBooking.ProductTypeId,
			Success:       cloneAttractBooking.Success,
			CheckIn:       cloneAttractBooking.CheckIn,
			CheckOut:      cloneAttractBooking.CheckOut,
		}

		iAattractBooking := From(itineraryNew.AttractionBookings).Where(func(i interface{}) bool {
			return i.(*repository.Booking).BookingId == cloneAttractBooking.BookingId
		}).First()

		if iAattractBooking == nil {
			continue
		}

		attractBooking := iAattractBooking.(*repository.Booking)

		activityDb, _ := model.NewAttractionBookingDbFromBooking(attractBooking)
		bookingRequest := activityDb.Details.BookingRequest

		cloneBookingWithSummary.CloneSummary = fmt.Sprintf("%s - %d passengers - %s",
			activityDb.Details.ActivityDetail.Name,
			len(bookingRequest.Paxes),
			attractBooking.CheckIn.Format("2 January"),
		)

		result.CloneBookings = append(result.CloneBookings, cloneBookingWithSummary)
	}

	for _, cloneCarRentalBooking := range cloneCarRentalBookings {
		cloneBookingWithSummary := &model.CloneBookingWithSummary{
			BookingId:     cloneCarRentalBooking.BookingId,
			ProductTypeId: cloneCarRentalBooking.ProductTypeId,
			Success:       cloneCarRentalBooking.Success,
			CheckIn:       cloneCarRentalBooking.CheckIn,
			CheckOut:      cloneCarRentalBooking.CheckOut,
		}

		iCarRentalBooking := From(itineraryNew.CarRentalBookings).Where(func(i interface{}) bool {
			return i.(*repository.Booking).BookingId == cloneCarRentalBooking.BookingId
		}).First()

		if iCarRentalBooking == nil {
			continue
		}

		carRentalBooking := iCarRentalBooking.(*repository.Booking)

		carRentalDb, _ := model.NewCarRentalBookingDbFromBooking(carRentalBooking)
		bookingRequest := carRentalDb.Details.BookingRequest

		cloneBookingWithSummary.CloneSummary = fmt.Sprintf("%s %s, %s",
			bookingRequest.Firstname,
			bookingRequest.Lastname,
			carRentalBooking.CheckIn.Format("2 January"),
		)

		result.CloneBookings = append(result.CloneBookings, cloneBookingWithSummary)
	}

	for _, cloneMultiTourBooking := range cloneMultiTourBookings {
		cloneBookingWithSummary := &model.CloneBookingWithSummary{
			BookingId:     cloneMultiTourBooking.BookingId,
			ProductTypeId: cloneMultiTourBooking.ProductTypeId,
			Success:       cloneMultiTourBooking.Success,
			CheckIn:       cloneMultiTourBooking.CheckIn,
			CheckOut:      cloneMultiTourBooking.CheckOut,
		}

		iMultiTourBooking := From(itineraryNew.MultiTourBookings).Where(func(i interface{}) bool {
			return i.(*repository.Booking).BookingId == cloneMultiTourBooking.BookingId
		}).First()

		if iMultiTourBooking == nil {
			continue
		}

		multitourBooking := iMultiTourBooking.(*repository.Booking)

		multitourDb, _ := model.NewMultiTourBookingDbFromBooking(multitourBooking)
		bookingRequest := multitourDb.Details.BookingRequest

		cloneBookingWithSummary.CloneSummary = fmt.Sprintf("%s %s, %s",
			bookingRequest.Paxes[0].Firstname,
			bookingRequest.Paxes[0].Lastname,
			multitourBooking.CheckIn.Format("2 January"),
		)

		result.CloneBookings = append(result.CloneBookings, cloneBookingWithSummary)
	}

	for _, cloneHotelBooking := range cloneBookings {
		cloneBookingWithSummary := &model.CloneBookingWithSummary{
			BookingId:     cloneHotelBooking.BookingId,
			ProductTypeId: cloneHotelBooking.ProductTypeId,
			Success:       cloneHotelBooking.Success,
			CheckIn:       cloneHotelBooking.CheckIn,
			CheckOut:      cloneHotelBooking.CheckOut,
		}

		iHotelBooking := From(itineraryNew.Bookings).Where(func(i interface{}) bool {
			return i.(*repository.Booking).BookingId == cloneHotelBooking.BookingId
		}).First()

		if iHotelBooking == nil {
			continue
		}

		hotelBooking := iHotelBooking.(*repository.Booking)

		cloneBookingWithSummary.CloneSummary = fmt.Sprintf("%s - %d guests in %d room - %s for %d nights",
			hotelBooking.Hotel.Name,
			hotelBooking.NumOfGuestsDisplay,
			hotelBooking.NumOfRoomsDisplay,
			hotelBooking.CheckIn.Format("2 January"),
			hotelBooking.Nights,
		)

		result.CloneBookings = append(result.CloneBookings, cloneBookingWithSummary)
	}

	From(result.CloneBookings).Sort(func(i interface{}, j interface{}) bool {

		booking1 := i.(*model.CloneBookingWithSummary)
		booking2 := j.(*model.CloneBookingWithSummary)

		return booking1.CheckIn.Before(booking2.CheckIn)

	}).ToSlice(&result.CloneBookings)

	customerDetails, _ := json.Marshal(result)
	itinerary.CustomerDetails = sql.NullString{
		String: string(customerDetails),
		Valid:  true,
	}

	m.BookingItineraryRepository.Save(itinerary)

	// return &model.ResponseItineraryCloneStep1Confirm{}, nil

	//update itinerary with clone bookings
	cloneBookingWorkflow, _ := json.Marshal(result.CloneBookings)
	itinerary.CloneWorkflowDetails = sql.NullString{
		String: string(cloneBookingWorkflow),
		Valid:  true,
	}

	m.BookingItineraryRepository.Save(itinerary)

	var firstBooking *model.CloneBookingWithSummary = nil

	for _, booking := range result.CloneBookings {
		if booking.ProductTypeId == 1 || booking.Success == false {
			firstBooking = booking
			break
		}
	}

	return &model.ResponseItineraryCloneStep1Confirm{
		ItineraryId:  itinerary.Id,
		CloneBooking: firstBooking,
		Available:    true,
	}, nil
}

// check availability of booking
// return booking detail and recommendations
func (m *ItineraryCloneAction) ItineraryCloneStep2Open(request *model.RequestItineraryCloneStep2Open) (*model.ResponseItineraryCloneStep2Open, error) {
	itineraryId := request.ItineraryId
	bookingId := request.BookingId
	productType := request.ProductType

	if productType == 1 {
		booking := m.BookingRepository.Get(bookingId)
		m.ItineraryAction.PrepareBooking(booking)
		itinerary := m.ItineraryAction.LoadItinerary(itineraryId)
		cloneBookings := []*model.CloneBookingWithSummary{}

		if itinerary.CloneWorkflowDetails.Valid {
			json.Unmarshal([]byte(itinerary.CloneWorkflowDetails.String), &cloneBookings)
		}

		if itinerary != nil && booking != nil {
			cloneBooking := From(cloneBookings).Where(func(i interface{}) bool {
				return i.(*model.CloneBookingWithSummary).BookingId == request.BookingId
			}).First()

			return &model.ResponseItineraryCloneStep2Open{
				ItineraryId: itineraryId,
				BookingId:   bookingId,
				ProductType: booking.ProductTypeId,
				Itinerary:   itinerary,
				Booking:     m.MappingBooking(booking),
				Success:     cloneBooking.(*model.CloneBookingWithSummary).Success,
				HotelDetail: m.GenerateHotelDetailWithRecommendationRooms(booking, true),
			}, nil
		}
	} else {
		booking := m.BookingRepository.Get(bookingId)
		//m.ItineraryAction.PrepareBooking(booking)
		itinerary := m.ItineraryAction.LoadItinerary(itineraryId)
		cloneBookings := []*model.CloneBookingWithSummary{}

		if itinerary.CloneWorkflowDetails.Valid {
			json.Unmarshal([]byte(itinerary.CloneWorkflowDetails.String), &cloneBookings)
		}

		if itinerary != nil && booking != nil {
			cloneBooking := From(cloneBookings).Where(func(i interface{}) bool {
				return i.(*model.CloneBookingWithSummary).BookingId == request.BookingId
			}).First()

			ret := &model.ResponseItineraryCloneStep2Open{
				ItineraryId:  itineraryId,
				BookingId:    bookingId,
				ProductType:  booking.ProductTypeId,
				Itinerary:    itinerary,
				Booking:      m.MappingBooking(booking),
				Success:      cloneBooking.(*model.CloneBookingWithSummary).Success,
				CloneBooking: cloneBooking.(*model.CloneBookingWithSummary),
			}

			if productType == 2 {
				transferBooking := m.TransferBookingRepository.Get(bookingId)
				var transferDetail *model.TransferDetails

				json.Unmarshal([]byte(transferBooking.DetailsJson), &transferDetail)
				transferBooking.Transfers = transferDetail.BookingRequest.Request.Transfers
				for _, transfer := range transferDetail.BookingRequest.Request.Transfers {
					transfer.ProductImage = utils.GetImageUrlByProductType(transfer.ProductType)
				}

				transferBooking.DisplayGstMessage, transferBooking.GstMessage = m.GstAction.GenerateGstMessage(transferBooking.GstType, transferBooking.GstValue, transferBooking.ProfileId)
				transferBooking.CancelPolicy = m.TransferBookingRepository.GenerateCancellationPolicyText(transferBooking.PickupOneway)

				ret.Booking = transferBooking
			} else {
				booking.ProfileCurrency = repository.GetProfileCurrencyCode(booking.ProfileId)
				booking.CheckInFormat = booking.CheckIn.Format(utils.LayoutDDMMYYYY)
				booking.CheckOutFormat = booking.CheckOut.Format(utils.LayoutDDMMYYYY)

				booking.CheckInDisplay = booking.CheckIn.Format(utils.LayoutDD_Month_YYYY)
				booking.CheckOutDisplay = booking.CheckOut.Format(utils.LayoutDD_Month_YYYY)

				booking.DisplayGstMessage, booking.GstMessage = m.GstAction.GenerateGstMessage(booking.GstType, booking.GstValue, booking.ProfileId)

				activityDb, err := model.NewAttractionBookingDbFromBooking(booking)

				if err == nil {
					booking.Activities = activityDb.Details
				}

				ret.Booking = booking
			}

			return ret, nil
		}
	}

	return nil, nil
}

func (m *ItineraryCloneAction) GetNextCloneBooking(cloneBookings []*model.CloneBookingWithSummary, bookingId int) *model.CloneBookingWithSummary {
	if len(cloneBookings) <= 1 {
		return nil
	}

	currentIndex := -1
	newIndex := 0
	for idx, cloneBooking := range cloneBookings {
		if currentIndex >= 0 && (cloneBooking.ProductTypeId == 1 || cloneBooking.Success == false) {
			newIndex = idx
			break
		}
		if cloneBooking.BookingId == bookingId {
			currentIndex = idx
		}
	}

	if newIndex > 0 {
		return cloneBookings[newIndex]
	}

	return nil
}

func (m *ItineraryCloneAction) ItineraryCloneStep2Confirm(request *model.RequestItineraryCloneStep2Confirm) (*model.ResponseItineraryCloneStep2Confirm, error) {
	itinerary := m.ItineraryAction.LoadItinerary(request.ItineraryId)
	cloneBookings := []*model.CloneBookingWithSummary{}

	if itinerary.CloneWorkflowDetails.Valid {
		json.Unmarshal([]byte(itinerary.CloneWorkflowDetails.String), &cloneBookings)
	}

	nextCloneBooking := m.GetNextCloneBooking(cloneBookings, request.BookingId)
	booking := m.BookingRepository.Get(request.BookingId)
	if booking.ProductTypeId == 1 {
		if request.SelectedRoomId == "" {
			booking.Status = repository.BookingStatusItineraryDraft
			m.BookingRepository.Save(booking)
		} else {
			//refresh booking with changed room rate
			if request.DefaultChanged {
				m.RefreshItineraryBookingWithSelectedRoom(
					request.ItineraryId,
					request.BookingId,
					request.SelectedRoomId,
					request.SelectedRoomCode,
					request.SelectedProviderId,
				)
			}
		}

		if nextCloneBooking != nil {
			return &model.ResponseItineraryCloneStep2Confirm{
				ItineraryId:   request.ItineraryId,
				Finished:      false,
				NextBookingId: nextCloneBooking.BookingId,
				ProductType:   nextCloneBooking.ProductTypeId,
			}, nil
		} else {
			return &model.ResponseItineraryCloneStep2Confirm{
				ItineraryId: request.ItineraryId,
				Finished:    true,
			}, nil
		}
	} else {
		booking := m.BookingRepository.Get(request.BookingId)
		booking.Status = repository.BookingStatusItineraryDraft
		m.BookingRepository.Save(booking)

		if nextCloneBooking != nil {
			if nextCloneBooking.ProductTypeId == 2 {
				transferBooking := m.TransferBookingRepository.Get(request.BookingId)
				transferBooking.Status = repository.BookingStatusItineraryDraft
				m.TransferBookingRepository.Save(transferBooking)
			}

			return &model.ResponseItineraryCloneStep2Confirm{
				ItineraryId:   request.ItineraryId,
				Finished:      false,
				NextBookingId: nextCloneBooking.BookingId,
				ProductType:   nextCloneBooking.ProductTypeId,
			}, nil
		} else {
			return &model.ResponseItineraryCloneStep2Confirm{
				ItineraryId: request.ItineraryId,
				Finished:    true,
			}, nil
		}
	}
}

func (m *ItineraryCloneAction) ItineraryCloneSimple(agencyId, userId int, request *model.RequestItineraryCloneStep1Confirm) (*model.ResponseItineraryCloneStep1Confirm, error) {
	itinerary := m.ItineraryAction.LoadItineraryByStatus(request.OldItineraryId, []int{
		repository.BookingStatusConfirmed,
		repository.BookingStatusItineraryDraft,
		repository.BookingStatusItineraryHold,
		repository.BookingStatusItineraryDeferred,
		repository.BookingStatusItineraryTemplate,
	})

	newStartDate, _ := time.Parse(utils.LayoutYYYYMMDD, request.FirstCheckIn)
	oldStartDate := itinerary.FirstCheckIn.Time
	diffDate := newStartDate.Sub(oldStartDate)

	itinerary.Id = 0
	itinerary.OriginalItineraryId.Valid = true
	itinerary.OriginalItineraryId.Int64 = int64(request.OldItineraryId)
	itinerary.UserId = userId
	itinerary.AgencyId = agencyId

	if m.Context.Profile != nil {
		itinerary.ProfileId = m.Context.Profile.Id
	}
	itinerary.FirstCheckIn = utils.NullTime{Valid: true, Time: newStartDate}

	itinerary.Code = ""
	itinerary.Status = repository.ItineraryStatusCustomerSelectedDates
	itinerary.HoldAt = utils.NullTime{Valid: false}

	itinerary.ActionId = ""

	itinerary.PaidAt = utils.NullTime{Valid: false}
	itinerary.PaymentRef = ""
	itinerary.CreatedAt = time.Now().UTC()
	itinerary.UpdatedAt = time.Now().UTC()

	itinerary.TemplateAccessType = 0
	itinerary.TemplateAccessDetail.Valid = false

	m.BookingItineraryRepository.Save(itinerary)
	firstName := ""
	lastName := ""

	firstName = request.AdultGuests[0].FirstName
	lastName = request.AdultGuests[0].LastName

	// else if request.Attractions != nil && len(request.Attractions) > 0 {
	// 	firstName = request.Attractions[0].AttractionToClone.Paxes[0].FirstName
	// 	lastName = request.Attractions[0].AttractionToClone.Paxes[0].LastName
	// }

	itinerary.Code = fmt.Sprintf("%s%d",
		strings.ToUpper(firstName[0:1])+strings.ToUpper(lastName[0:1]),
		itinerary.Id)

	itinerary.Name = fmt.Sprintf("%s %s", firstName, lastName)

	m.BookingItineraryRepository.Save(itinerary)

	if m.Context.User == nil || m.Context.Agency == nil {

		m.Context.User = m.UserRepository.Get(userId)
		m.Context.Agency = m.AgencyRepository.Get(agencyId)
		m.Context.Profile = m.Context.Profiles[m.Context.Agency.ProfileId]
	}

	m.CloneItineraryTransfer(itinerary, request, repository.ItineraryStatusCustomerSelectedDates)
	m.CloneItineraryAttraction(itinerary, request, firstName, lastName, repository.ItineraryStatusCustomerSelectedDates)
	m.CloneItineraryCarRental(itinerary, request, firstName, lastName, repository.ItineraryStatusCustomerSelectedDates)
	m.CloneItineraryHotel(itinerary, request, firstName, lastName, diffDate, repository.ItineraryStatusCustomerSelectedDates)

	cloneTransfers := m.RefreshTransferBookings(itinerary.TransferBookings)
	cloneAttractionBookings := m.RefreshAttractionBookings(itinerary.AttractionBookings)
	cloneCarRentalBookings := m.RefreshCarRentalBookings(itinerary.CarRentalBookings)
	cloneBookings := m.RefreshHotelBookingsWithNorrmalSearch(itinerary.Bookings)

	fmt.Println("******************clone result", len(cloneTransfers), len(cloneAttractionBookings), len(cloneCarRentalBookings), len(cloneBookings))

	//m.ItineraryAction.RefreshItineraryByItineraryId(itinerary.Id)
	m.ItineraryAction.RecalculateItineraryById(itinerary.Id)

	return &model.ResponseItineraryCloneStep1Confirm{
		ItineraryId: itinerary.Id,
		Available:   true,
	}, nil
}

func (m *ItineraryCloneAction) MappingBooking(booking *repository.Booking) *model.BookingClone {
	bookingDetails := booking.BookingDetails

	actualRoomRateCode := ""
	//check actual rate code of default booking
	if models.ApplyRoomRefHash(booking.ProviderId) && booking.BookingDetails != nil {
		intRoomId, _ := strconv.Atoi(booking.BookingDetails.RoomId)
		externalHash := m.ExternalHashTableRepository.Get(int64(intRoomId))
		if externalHash != nil {
			actualRoomRateCode = externalHash.HashValue
		}
	}

	actualRoomRateCode = ExtractComparableRateCodeFromOriginalRateOrActual(
		booking.ProviderId,
		bookingDetails.RoomRateCode,
		actualRoomRateCode,
		bookingDetails.Breakfast,
		bookingDetails.RoomNRF)

	result := &model.BookingClone{
		BookingId:  booking.BookingId,
		HotelId:    booking.HotelId,
		Status:     booking.Status,
		ProviderId: booking.ProviderId,
		RoomType:   booking.RoomType,

		BookingDetails: &model.HotelBookingDetails{
			CancelPolicies:       bookingDetails.CancelPolicies,
			CancellationDeadline: bookingDetails.CancellationDeadline,
			Breakfast:            bookingDetails.Breakfast,
			HotelNotes:           bookingDetails.HotelNotes,
			// Rooms:                      bookingDetails.Rooms,
			HotelName:                  bookingDetails.HotelName,
			HotelAddress:               bookingDetails.HotelAddress,
			Title:                      bookingDetails.Title,
			Firstname:                  bookingDetails.Firstname,
			Lastname:                   bookingDetails.Lastname,
			BookingEmail:               bookingDetails.BookingEmail,
			RoomId:                     bookingDetails.RoomId,
			RoomRateCode:               bookingDetails.RoomRateCode,
			ActualRoomRateCode:         actualRoomRateCode,
			RoomNRF:                    bookingDetails.RoomNRF,
			RoomPromo:                  bookingDetails.RoomPromo,
			FreeCancellation:           bookingDetails.FreeCancellation,
			CancelReason:               bookingDetails.CancelReason,
			PendingReason:              bookingDetails.PendingReason,
			FailedReason:               bookingDetails.FailedReason,
			EanAffiliateConfirmationId: bookingDetails.EanAffiliateConfirmationId,
			SpecialRequest:             booking.SpecialRequest, //bookingDetails.SpecialRequest,
			BookingGroupCode:           bookingDetails.BookingGroupCode,
			HotelExternalCode:          bookingDetails.HotelExternalCode,
			GuestTotalPrice:            bookingDetails.GuestTotalPrice,
			Balance:                    bookingDetails.Balance,
			Notes:                      bookingDetails.Notes,
		},

		Total:         booking.Total,
		ProductTypeId: booking.ProductTypeId,
	}

	if bookingDetails.Rooms != nil {
		result.BookingDetails.Rooms = []*model.BookingRoom{}

		for _, room := range bookingDetails.Rooms {
			result.BookingDetails.Rooms = append(result.BookingDetails.Rooms, &model.BookingRoom{
				Phone:     room.Phone,
				Adults:    room.Adults,
				Children:  room.Children,
				BoardType: room.BoardType,
			})
		}
	}
	return result
}

func (m *ItineraryCloneAction) GenerateHotelDetailWithRecommendationRooms(booking *repository.Booking, useMarginCalculaton bool) *model.HotelDetailResponse {
	var wg sync.WaitGroup
	var resp *model.HotelDetailResponse = nil
	var searchResponse *models.HotelSearchResponse = nil
	var additionalRooms []*model.HotelRoom = nil
	var hotelProviderRooms *hotelprovidercontent.Rooms = nil
	var BookingAmount float32 = 0

	wg.Add(4)

	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("GetHotelDetail Recovered ", err)
			}
		}()

		resp = m.HotelDetailAction.GetHotelDetail(booking.HotelId)
		wg.Done()
	}()
	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("SearchRequest Recovered ", err)
			}
		}()
		if useMarginCalculaton {
			searchResponse = m.searchByBooking(booking, booking.ProviderId)
		} else {
			searchResponse = m.SearchByBookingNoMargin(booking, booking.ProviderId)
		}
		wg.Done()
	}()
	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("GetAdditionalSearchResponse Recovered ", err)
			}
		}()
		additionalRooms = m.GetAdditionalSearchResponse(booking)

		wg.Done()
	}()
	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("HotelProviderContentAction.GetRooms Recovered ", err)
			}
		}()

		hotelMappings := m.HotelMappingRepository.ListHotelMappingByProviderAndEanHotelId_EnabledOnly(
			utils2.GetProviderIdForMapping(booking.ProviderId), booking.HotelId)

		if len(hotelMappings) == 0 {
			fmt.Printf("%s \n", " no mappings")
		}

		hotelProviderRooms = m.HotelProviderContentAction.GetRooms(
			booking.ProviderId,
			hotelMappings[0].SupplierId)

		wg.Done()
	}()

	wg.Wait()

	if searchResponse != nil && len(searchResponse.Hotels) > 0 {
		hotel := searchResponse.Hotels[0]
		rooms := []*model.HotelRoom{}
		fmt.Println("Room Counts", len(hotel.RoomTypes))
		for _, roomType := range hotel.RoomTypes {
			var providerRoom *hotelprovidercontent.Room
			if hotelProviderRooms != nil && hotelProviderRooms.Rooms != nil {

				for _, room := range hotelProviderRooms.Rooms {

					if room.Code == roomType.ShortRef {
						providerRoom = room
						break
					}
				}
			}
			room := m.HotelDetailAction.MakeRoomInformation(len(booking.BookingDetails.Rooms), booking.GetLos(), roomType, booking.ProviderId, providerRoom, nil)
			rooms = append(rooms, room)
			BookingAmount += room.Total
		}

		resp.TripAdvisorRating = int(hotel.TripAdvisorRating)
		resp.TripAdvisorReviewCount = hotel.TripAdvisorReviewCount
		resp.TripAdvisorRatingUrl = utils.MakeUrlSecure(hotel.TripAdvisorRatingUrl)
		resp.AllPaxNamesRequired = hotel.AllPaxNamesRequired

		resp.Rooms = rooms

		if booking.ProviderId == 1 || booking.ProviderId == 5 || booking.ProviderId == 18 || booking.ProviderId == 19 {
			resp.HotelNotes = m.ItineraryAction.GenerateProviderNotes(hotel)
		} else {
			resp.HotelNotes = hotel.Notes
		}
	}

	//recommeded rooms
	resp.Rooms = append(resp.Rooms, additionalRooms...)

	resp.RecommendedRooms = m.HotelDetailAction.MakeRecommendedRooms(resp.Rooms)

	roomIds := []int64{}
	for _, room := range resp.Rooms {
		if models.ApplyRoomRefHash(room.Provider) {
			intId, _ := strconv.Atoi(room.Id)
			roomIds = append(roomIds, int64(intId))
		}
	}
	fmt.Println("roomIds", roomIds)
	if len(roomIds) > 0 {
		externalHashs := m.ExternalHashTableRepository.Map(roomIds)
		for _, room := range resp.Rooms {
			intId, _ := strconv.Atoi(room.Id)
			value, found := externalHashs[int64(intId)]
			if found {
				room.ActualRateCode = value.HashValue
			}
		}
	}

	for _, room := range resp.Rooms {

		room.ActualRateCode = ExtractComparableRateCodeFromOriginalRateOrActual(
			room.Provider,
			room.RateCode,
			room.ActualRateCode,
			room.IncludesBreakfast,
			room.NonRefundable)
	}

	return resp
}

func (m *ItineraryCloneAction) GetAdditionalSearchResponse(booking *repository.Booking) []*model.HotelRoom {
	rules := m.HotelDetailAction.ProviderInventoryAction.ListEnabledSupportingProviderInventoryRules(m.Context.Profile.Id, booking.ProviderId, m.ProviderRepository.ListProviders())
	affliateProfile := m.AffiliateProfileRepository.Get(m.Context.Agency.AffiliateProfileId)

	providerIds := []int{}
	for _, rule := range rules {

		if affliateProfile.CheckSupplierExclusion(rule.SupportingProviderId) {
			continue
		}

		if m.Context.Agency.CheckSupplierExclusion(rule.SupportingProviderId, m.Context.Profile.GetVariableValueOrEmpty(repository.ProvidersExcludedByDefaultEnum)) {
			continue
		}

		providerIds = append(providerIds, rule.SupportingProviderId)
	}

	fmt.Println("activeIds", providerIds, booking.ProviderId)

	responses := []*models.HotelSearchResponse{}

	closableChannel := utils.NewClosableChannel()
	var i int = 0
	var maxBatches int = 30

	if len(providerIds) < maxBatches {
		maxBatches = len(providerIds)
	}

	for i < maxBatches {
		go m.SearchRequestChannel(closableChannel, booking, providerIds[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = 10000

	for len(responses) < len(providerIds) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			if response == nil {
				responses = append(responses, nil)
			} else {
				responses = append(responses, response.(*models.HotelSearchResponse))
			}
		case <-time.After(time.Duration(float64(time.Second) * remaining)):
			break
		}

		time2 := time.Now()
		duration := time2.Sub(time1)

		totalTime = time.Duration(float64(time.Second) * (totalTime.Seconds() + duration.Seconds()))

		if totalTime.Seconds() >= float64(smartTimeout) {
			closableChannel.Close()
			break
		}

		if i < len(providerIds) {
			go m.SearchRequestChannel(closableChannel, booking, providerIds[i])
			i++
		}
	}

	From(responses).Where(func(item interface{}) bool {

		if item == nil {
			return false
		}

		resp := item.(*models.HotelSearchResponse)
		if resp == nil || resp.Hotels == nil || len(resp.Hotels) == 0 {
			return false
		}

		hotel := resp.Hotels[0]
		if hotel == nil {
			return false
		}

		return true
	}).ToSlice(&responses)

	ResultRooms := []*model.HotelRoom{}

	for _, searchResponse := range responses {
		if searchResponse != nil && searchResponse.Hotels != nil {

			for _, hotel := range searchResponse.Hotels {
				if hotel.RoomTypes != nil {

					for _, roomType := range hotel.RoomTypes {
						room := m.HotelDetailAction.MakeRoomInformation(len(booking.BookingDetails.Rooms), booking.GetLos(), roomType, hotel.ProviderId, nil, nil)
						ResultRooms = append(ResultRooms, room)
					}
				}
			}
		}
	}

	return ResultRooms
}

func (m *ItineraryCloneAction) SearchRequestChannel(closableChannel *utils.ClosableChannel, booking *repository.Booking, providerId int) {
	defer func() {
		if err := recover(); err != nil {
			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	response := m.searchByBooking(booking, providerId)
	if response != nil && response.Hotels != nil && len(response.Hotels) > 0 {
		response.Hotels[0].ProviderId = providerId
	}

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- response
	})
}

func (m *ItineraryCloneAction) RefreshHotelBookings(bookings []*repository.Booking) []*model.CloneBooking {
	responses := []*model.CloneBooking{}

	closableChannel := utils.NewClosableChannel()
	var i int = 0
	var maxBatches int = 3

	if len(bookings) < maxBatches {
		maxBatches = len(bookings)
	}

	for i < maxBatches {
		go m.RefreshHotelBookinglRequestChannel(closableChannel, bookings[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = 10000

	for len(responses) < len(bookings) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			{
				if response != nil {
					responses = append(responses, response.(*model.CloneBooking))
				} else {
					responses = append(responses, &model.CloneBooking{Success: false})
				}
			}
		case <-time.After(time.Duration(float64(time.Second) * remaining)):
			break
		}

		time2 := time.Now()
		duration := time2.Sub(time1)

		totalTime = time.Duration(float64(time.Second) * (totalTime.Seconds() + duration.Seconds()))

		if totalTime.Seconds() >= float64(smartTimeout) {
			closableChannel.Close()
			break
		}

		if i < len(bookings) {
			go m.RefreshHotelBookinglRequestChannel(closableChannel, bookings[i])
			i++
		}
	}

	return responses
}

func (m *ItineraryCloneAction) RefreshHotelBookinglRequestChannel(closableChannel *utils.ClosableChannel, booking *repository.Booking) {
	defer func() {
		if err := recover(); err != nil {
			booking.Status = repository.BookingStatusItineraryDraftUnavailable
			m.BookingRepository.Save(booking)

			closableChannel.Execute(func(channel chan interface{}) {
				channel <- &model.CloneBooking{
					BookingId:           booking.BookingId,
					CheckIn:             booking.CheckIn,
					CheckOut:            booking.CheckOut,
					ProductTypeId:       1,
					Success:             false,
					SupplierPriceChange: false,
				}
			})
		}
	}()

	oldTotal := booking.Total
	m.ItineraryAction.RefreshBooking(booking)
	success := true
	priceChanged := false

	if booking.Status == repository.BookingStatusItineraryDraftUnavailable {
		success = false
	}

	if booking.Total != oldTotal {
		priceChanged = true
	}

	result := &model.CloneBooking{
		BookingId:           booking.BookingId,
		CheckIn:             booking.CheckIn,
		CheckOut:            booking.CheckOut,
		ProductTypeId:       1,
		Success:             success,
		SupplierPriceChange: priceChanged,
	}

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- result
	})
}

func (m *ItineraryCloneAction) RefreshTransferBookings(bookings []*repository.TransferBooking) []*model.CloneBooking {
	responses := []*model.CloneBooking{}

	closableChannel := utils.NewClosableChannel()
	var i int = 0
	var maxBatches int = 3

	if len(bookings) < maxBatches {
		maxBatches = len(bookings)
	}

	for i < maxBatches {
		go m.RefreshTransferBookinglRequestChannel(closableChannel, bookings[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = 10000

	for len(responses) < len(bookings) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			{
				if response != nil {
					responses = append(responses, response.(*model.CloneBooking))
				} else {
					responses = append(responses, &model.CloneBooking{Success: false})
				}
			}
		case <-time.After(time.Duration(float64(time.Second) * remaining)):
			break
		}

		time2 := time.Now()
		duration := time2.Sub(time1)

		totalTime = time.Duration(float64(time.Second) * (totalTime.Seconds() + duration.Seconds()))

		if totalTime.Seconds() >= float64(smartTimeout) {
			closableChannel.Close()
			break
		}

		if i < len(bookings) {
			go m.RefreshTransferBookinglRequestChannel(closableChannel, bookings[i])
			i++
		}
	}

	return responses
}

func (m *ItineraryCloneAction) RefreshTransferBookinglRequestChannel(closableChannel *utils.ClosableChannel, booking *repository.TransferBooking) {
	defer func() {
		if err := recover(); err != nil {
			booking.Status = repository.BookingStatusItineraryDraftUnavailable
			m.TransferBookingRepository.Save(booking)

			closableChannel.Execute(func(channel chan interface{}) {
				channel <- &model.CloneBooking{
					BookingId:     booking.Id,
					CheckIn:       booking.PickupOneway,
					ProductTypeId: 2,
					Success:       false,
				}
			})
		}
	}()

	oldTotal := booking.TotalPrice
	m.ItineraryAction.RefreshTransferBooking(booking)
	success := true
	priceChanged := false

	if booking.Status == repository.BookingStatusItineraryDraftUnavailable {
		success = false
	}

	if booking.TotalPrice != oldTotal {
		priceChanged = true
	}

	result := &model.CloneBooking{
		BookingId:           booking.Id,
		CheckIn:             booking.PickupOneway,
		ProductTypeId:       2,
		Success:             success,
		SupplierPriceChange: priceChanged,
	}

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- result
	})
}

func (m *ItineraryCloneAction) RefreshAttractionBookings(bookings []*repository.Booking) []*model.CloneBooking {
	responses := []*model.CloneBooking{}

	closableChannel := utils.NewClosableChannel()
	var i int = 0
	var maxBatches int = 30

	if len(bookings) < maxBatches {
		maxBatches = len(bookings)
	}

	for i < maxBatches {
		go m.RefreshAttractionBookinglRequestChannel(closableChannel, bookings[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = 30

	for len(responses) < len(bookings) {

		remaining := float64(smartTimeout) - totalTime.Seconds()

		if remaining < 0 {
			remaining = 0
		}

		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			{
				if response != nil {
					responses = append(responses, response.(*model.CloneBooking))
				} else {
					responses = append(responses, &model.CloneBooking{Success: false})
				}
			}
		case <-time.After(time.Duration(float64(time.Second) * remaining)):
			break
		}

		time2 := time.Now()
		duration := time2.Sub(time1)

		totalTime = time.Duration(float64(time.Second) * (totalTime.Seconds() + duration.Seconds()))

		if totalTime.Seconds() >= float64(smartTimeout) {
			closableChannel.Close()
			break
		}

		if i < len(bookings) {
			go m.RefreshAttractionBookinglRequestChannel(closableChannel, bookings[i])
			i++
		}
	}

	return responses
}

func (m *ItineraryCloneAction) RefreshAttractionBookinglRequestChannel(closableChannel *utils.ClosableChannel, booking *repository.Booking) {
	defer func() {
		if err := recover(); err != nil {

			fmt.Println("RefreshAttractionBookinglRequestChannel - ERROR", err)

			booking.Status = repository.BookingStatusItineraryDraftUnavailable
			m.BookingRepository.Save(booking)

			closableChannel.Execute(func(channel chan interface{}) {
				channel <- &model.CloneBooking{
					BookingId:     booking.BookingId,
					CheckIn:       booking.CheckIn,
					CheckOut:      booking.CheckOut,
					ProductTypeId: repository.ProductTypeIdAttraction,
					Success:       false,
				}
			})
		}
	}()

	oldTotal := booking.Total
	success := m.ItineraryAction.RefreshAttractionBooking(booking)
	priceChanged := false

	if booking.Total != oldTotal {
		priceChanged = true
	}

	result := &model.CloneBooking{
		BookingId:           booking.BookingId,
		CheckIn:             booking.CheckIn,
		CheckOut:            booking.CheckOut,
		ProductTypeId:       repository.ProductTypeIdAttraction,
		Success:             success,
		SupplierPriceChange: priceChanged,
	}

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- result
	})
}

func (m *ItineraryCloneAction) RefreshHotelBookingsWithNorrmalSearch(bookings []*repository.Booking) []*model.CloneBooking {
	responses := []*model.CloneBooking{}

	closableChannel := utils.NewClosableChannel()
	var i int = 0
	var maxBatches int = 3

	if len(bookings) < maxBatches {
		maxBatches = len(bookings)
	}

	for i < maxBatches {
		go m.RefreshHotelBookinglRequestChannelWithNormalSearch(closableChannel, bookings[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = 10000

	for len(responses) < len(bookings) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			{
				if response != nil {
					responses = append(responses, response.(*model.CloneBooking))
				} else {
					responses = append(responses, &model.CloneBooking{Success: false})
				}
			}
		case <-time.After(time.Duration(float64(time.Second) * remaining)):
			break
		}

		time2 := time.Now()
		duration := time2.Sub(time1)

		totalTime = time.Duration(float64(time.Second) * (totalTime.Seconds() + duration.Seconds()))

		if totalTime.Seconds() >= float64(smartTimeout) {
			closableChannel.Close()
			break
		}

		if i < len(bookings) {
			go m.RefreshHotelBookinglRequestChannelWithNormalSearch(closableChannel, bookings[i])
			i++
		}
	}

	return responses
}

func (m *ItineraryCloneAction) ProduceRawRoomCodes(providerId int, originalRoomCodes []string) map[string]string {

	rawRoomCodes := map[string]string{}

	for _, code := range originalRoomCodes {
		rawRoomCodes[code] = code
	}

	if models.ApplyRoomRefHash(providerId) {

		roomIds := []int64{}

		for _, code := range originalRoomCodes {

			intId, _ := strconv.Atoi(code)
			roomIds = append(roomIds, int64(intId))
		}

		if len(roomIds) > 0 {
			externalHashs := m.ExternalHashTableRepository.Map(roomIds)
			for _, code := range originalRoomCodes {
				intId, _ := strconv.Atoi(code)
				value, found := externalHashs[int64(intId)]
				if found {
					rawRoomCodes[code] = value.HashValue
				}
			}
		}
	}

	return rawRoomCodes
}

func (m *ItineraryCloneAction) RefreshCarRentalBookings(bookings []*repository.Booking) []*model.CloneBooking {
	responses := []*model.CloneBooking{}

	closableChannel := utils.NewClosableChannel()
	var i int = 0
	var maxBatches int = 30

	if len(bookings) < maxBatches {
		maxBatches = len(bookings)
	}

	for i < maxBatches {
		go m.RefreshCarRentalBookinglRequestChannel(closableChannel, bookings[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = 30

	for len(responses) < len(bookings) {

		remaining := float64(smartTimeout) - totalTime.Seconds()

		if remaining < 0 {
			remaining = 0
		}

		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			{
				if response != nil {
					responses = append(responses, response.(*model.CloneBooking))
				} else {
					responses = append(responses, &model.CloneBooking{Success: false})
				}
			}
		case <-time.After(time.Duration(float64(time.Second) * remaining)):
			break
		}

		time2 := time.Now()
		duration := time2.Sub(time1)

		totalTime = time.Duration(float64(time.Second) * (totalTime.Seconds() + duration.Seconds()))

		if totalTime.Seconds() >= float64(smartTimeout) {
			closableChannel.Close()
			break
		}

		if i < len(bookings) {
			go m.RefreshCarRentalBookinglRequestChannel(closableChannel, bookings[i])
			i++
		}
	}

	return responses
}

func (m *ItineraryCloneAction) RefreshCarRentalBookinglRequestChannel(closableChannel *utils.ClosableChannel, booking *repository.Booking) {
	defer func() {
		if err := recover(); err != nil {

			fmt.Println("RefreshCarRentalBookinglRequestChannel - ERROR", err)

			booking.Status = repository.BookingStatusItineraryDraftUnavailable
			m.BookingRepository.Save(booking)

			closableChannel.Execute(func(channel chan interface{}) {
				channel <- &model.CloneBooking{
					BookingId:     booking.BookingId,
					CheckIn:       booking.CheckIn,
					CheckOut:      booking.CheckOut,
					ProductTypeId: repository.ProductTypeIdCarRental,
					Success:       false,
				}
			})
		}
	}()

	oldTotal := booking.Total
	success := m.ItineraryAction.RefreshCarRentalBooking(booking)
	priceChanged := false

	if booking.Total != oldTotal {
		priceChanged = true
	}

	result := &model.CloneBooking{
		BookingId:           booking.BookingId,
		CheckIn:             booking.CheckIn,
		CheckOut:            booking.CheckOut,
		ProductTypeId:       repository.ProductTypeIdCarRental,
		Success:             success,
		SupplierPriceChange: priceChanged,
	}

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- result
	})
}

func (m *ItineraryCloneAction) RefreshHotelBookinglRequestChannelWithNormalSearch(closableChannel *utils.ClosableChannel, booking *repository.Booking) {
	defer func() {
		if err := recover(); err != nil {
			booking.Status = repository.BookingStatusItineraryDraftUnavailable
			m.BookingRepository.Save(booking)

			closableChannel.Execute(func(channel chan interface{}) {
				channel <- &model.CloneBooking{
					BookingId:           booking.BookingId,
					CheckIn:             booking.CheckIn,
					CheckOut:            booking.CheckOut,
					ProductTypeId:       1,
					Success:             false,
					SupplierPriceChange: false,
				}
			})
		}
	}()

	oldTotal := booking.Total
	bookingResult := m.SearchByBookingNoMargin(booking, booking.ProviderId)

	allRoomCodes := []string{}
	var selectedRoomType *models.RoomType = nil
	oldRoomCode := booking.BookingDetails.RoomRateCode //ExtractRoomCode(booking.ProviderId, booking.BookingDetails.RoomRateCode)

	allRoomCodes = append(allRoomCodes, oldRoomCode)

	if bookingResult.Hotels != nil && len(bookingResult.Hotels) > 0 {

		for _, roomType := range bookingResult.Hotels[0].RoomTypes {
			allRoomCodes = append(allRoomCodes, roomType.Ref)
		}

		rawRoomCodes := m.ProduceRawRoomCodes(booking.ProviderId, allRoomCodes)

		oldRoomCodeComparable := ExtractComparableRateCode(
			booking.ProviderId,
			rawRoomCodes[oldRoomCode],
			booking.BookingDetails.Breakfast,
			booking.BookingDetails.RoomNRF)

		for _, roomType := range bookingResult.Hotels[0].RoomTypes {

			roomTypeCodeComparable := ExtractComparableRateCode(
				booking.ProviderId,
				rawRoomCodes[roomType.Ref],
				roomType.Breakfast,
				roomType.NonRefundable)

			/*if ExtractRoomCode(booking.ProviderId, roomType.Ref) == oldRoomCode {
				selectedRoomType = roomType
			}*/

			if strings.ToLower(oldRoomCodeComparable) == strings.ToLower(roomTypeCodeComparable) {
				selectedRoomType = roomType
			}
		}

	}

	if selectedRoomType != nil {
		bookingResult.Hotels[0].RoomTypes = []*models.RoomType{
			selectedRoomType,
		}

		m.ItineraryAction.UpdateBooking(booking.BookingId, bookingResult)

		m.ItineraryAction.RefreshBooking(booking) //  added to get room specific search

	} else {
		booking.Status = repository.BookingStatusItineraryDraftUnavailable
		m.BookingRepository.Save(booking)
	}

	success := true
	priceChanged := false

	if booking.Status == repository.BookingStatusItineraryDraftUnavailable {
		success = false
	}

	if booking.Total != oldTotal {
		priceChanged = true
	}

	result := &model.CloneBooking{
		BookingId:           booking.BookingId,
		CheckIn:             booking.CheckIn,
		CheckOut:            booking.CheckOut,
		ProductTypeId:       1,
		Success:             success,
		SupplierPriceChange: priceChanged,
	}

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- result
	})
}

func (m *ItineraryCloneAction) searchByBooking(booking *repository.Booking, providerId int) *models.HotelSearchResponse {
	var searchRequest = m.ItineraryAction.GenerateHbeRequestByBookingAndProviderId(booking, providerId)

	if searchRequest == nil {
		return nil
	}

	searchRequest.ProviderId = providerId
	searchRequest.RoomId = ""
	searchRequest.RoomRateCode = ""
	searchRequest.SpecificRoomRefs = nil

	hbeSearchResponse := m.HbeClient.SearchRequest(searchRequest)

	var commissionProvider commissionprovider.ICommissionProvider
	var wg sync.WaitGroup
	wg.Add(1)

	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("commissionprovider.ICommissionProvider Recovered ", err)
			}
		}()

		//if m.Context.Agency != nil {
		commissionProvider = commissionprovider.ICommissionProvider(commissionprovider.NewFlexibleCommissionProvider(
			m.Context.Agency.ProfileId,
			searchRequest.ProviderId,
			m.Context.Agency.AffiliateProfileId,
			searchRequest.AgencyId,
			m.Context.RepositoryFactory))
		/*} else {
			agency := m.AgencyRepository.Get(booking.AgencyId)
			commissionProvider = commissionprovider.ICommissionProvider(commissionprovider.NewFlexibleCommissionProvider(
				agency.ProfileId,
				searchRequest.ProviderId,
				agency.AffiliateProfileId,
				searchRequest.AgencyId,
				m.Context.RepositoryFactory))
		}*/

		commissionProvider.ReloadCommissions()

		var strategyGroupResponse = m.StrategyAction.GetStrategyGroup(&strategy2.StrategyGroupRequest{
			StrategyGroupId: searchRequest.StrategyGroupId,
			RequestDate:     time.Now().UTC(),
			AgencyId:        searchRequest.AgencyId,
			UserId:          searchRequest.UserId,
			StrategyTypeId:  repository.StrategyTypeId_Search,
		})

		if strategyGroupResponse != nil {

			m.StrategyAction.AdjustCommissionProviderByProviderId(
				searchRequest.ProviderId,
				commissionProvider,
				strategyGroupResponse.MarginRules,
			)
		}

		wg.Done()
	}()

	wg.Wait()

	if hbeSearchResponse != nil && len(hbeSearchResponse.Hotels) > 0 {
		hbeSearchResponse.Hotels[0].ProviderId = searchRequest.ProviderId

		for _, roomType := range hbeSearchResponse.Hotels[0].RoomTypes {

			if searchRequest.ProviderId != 1 && searchRequest.ProviderId != 5 && searchRequest.ProviderId != 18 && searchRequest.ProviderId != 19 && searchRequest.ProviderId != 17 {
				// roomType.Rate.PerNight = commissionProvider.CalculateSellRate(roomType.Rate.PerNight)
				// roomType.Rate.PerNightBase = commissionProvider.CalculateSellRate(roomType.Rate.PerNightBase)
				//roomType.Rate.PerNightBase = commissionProvider.CalculateSellRate(roomType.Rate.PerNightBase) // added to match hotel search
				roomType.Rate.Total = commissionProvider.CalculateSellRate(roomType.Rate.Total)
				// roomType.Rate.CommissionableTotal = commissionProvider.CalculateSellRate(roomType.Rate.CommissionableTotal)
				// roomType.Rate.NightlyRateTotal = commissionProvider.CalculateSellRate(roomType.Rate.NightlyRateTotal)
				// roomType.Rate.SurchargeTotal = commissionProvider.CalculateSellRate(roomType.Rate.SurchargeTotal)
				// roomType.Rate.GrossProfitOnline = commissionProvider.CalculateSellRate(roomType.Rate.GrossProfitOnline)

			} else {

				roomType.Rate.PerNight = commissionProvider.CalculateSellRate(roomType.Rate.PerNight)
				roomType.Rate.PerNightBase = commissionProvider.CalculateSellRate(roomType.Rate.PerNightBase)
				roomType.Rate.Total = commissionProvider.CalculateSellRate(roomType.Rate.Total)

				//roomType.Rate.SurchargeTotal = commissionProvider.CalculateSellRate(roomType.Rate.SurchargeTotal) // added to match hotel search

				//roomType.Rate.CommissionableTotal = commissionProvider.CalculateSellRate(roomType.Rate.CommissionableTotal)
				// roomType.Rate.NightlyRateTotal = commissionProvider.CalculateSellRate(roomType.Rate.NightlyRateTotal)
				// roomType.Rate.SurchargeTotal = commissionProvider.CalculateSellRate(roomType.Rate.SurchargeTotal)
				// roomType.Rate.GrossProfitOnline = commissionProvider.CalculateSellRate(roomType.Rate.GrossProfitOnline)
			}
		}
	}

	return hbeSearchResponse
}

func (m *ItineraryCloneAction) SearchByBookingNoMargin(booking *repository.Booking, providerId int) *models.HotelSearchResponse {
	var searchRequest = m.ItineraryAction.GenerateHbeRequestByBookingAndProviderId(booking, providerId)

	if searchRequest == nil {
		return nil
	}

	searchRequest.ProviderId = providerId
	searchRequest.RoomId = ""
	searchRequest.RoomRateCode = ""
	searchRequest.SpecificRoomRefs = nil

	hbeSearchResponse := m.HbeClient.SearchRequest(searchRequest)

	var commissionProvider commissionprovider.ICommissionProvider
	var wg sync.WaitGroup
	wg.Add(1)

	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("commissionprovider.ICommissionProvider Recovered ", err)
			}
		}()

		//if m.Context.Agency != nil {
		commissionProvider = commissionprovider.ICommissionProvider(commissionprovider.NewFlexibleCommissionProvider(
			m.Context.Agency.ProfileId,
			searchRequest.ProviderId,
			m.Context.Agency.AffiliateProfileId,
			searchRequest.AgencyId,
			m.Context.RepositoryFactory))
		/*} else {
			agency := m.AgencyRepository.Get(booking.AgencyId)
			commissionProvider = commissionprovider.ICommissionProvider(commissionprovider.NewFlexibleCommissionProvider(
				agency.ProfileId,
				searchRequest.ProviderId,
				agency.AffiliateProfileId,
				searchRequest.AgencyId,
				m.Context.RepositoryFactory))
		}*/

		commissionProvider.ReloadCommissions()

		var strategyGroupResponse = m.StrategyAction.GetStrategyGroup(&strategy2.StrategyGroupRequest{
			StrategyGroupId: searchRequest.StrategyGroupId,
			RequestDate:     time.Now().UTC(),
			AgencyId:        searchRequest.AgencyId,
			UserId:          searchRequest.UserId,
			StrategyTypeId:  repository.StrategyTypeId_Search,
		})

		if strategyGroupResponse != nil {

			m.StrategyAction.AdjustCommissionProviderByProviderId(
				searchRequest.ProviderId,
				commissionProvider,
				strategyGroupResponse.MarginRules,
			)
		}

		wg.Done()
	}()

	wg.Wait()

	if hbeSearchResponse != nil && len(hbeSearchResponse.Hotels) > 0 {
		hbeSearchResponse.Hotels[0].ProviderId = searchRequest.ProviderId

		/*
			for _, roomType := range hbeSearchResponse.Hotels[0].RoomTypes {

				if searchRequest.ProviderId != 1 && searchRequest.ProviderId != 5 && searchRequest.ProviderId != 18 && searchRequest.ProviderId != 19 && searchRequest.ProviderId != 17 {
					// roomType.Rate.PerNight = commissionProvider.CalculateSellRate(roomType.Rate.PerNight)
					// roomType.Rate.PerNightBase = commissionProvider.CalculateSellRate(roomType.Rate.PerNightBase)
					roomType.Rate.PerNightBase = commissionProvider.CalculateSellRate(roomType.Rate.PerNightBase) // added to match hotel search
					roomType.Rate.Total = commissionProvider.CalculateSellRate(roomType.Rate.Total)
					// roomType.Rate.CommissionableTotal = commissionProvider.CalculateSellRate(roomType.Rate.CommissionableTotal)
					// roomType.Rate.NightlyRateTotal = commissionProvider.CalculateSellRate(roomType.Rate.NightlyRateTotal)
					// roomType.Rate.SurchargeTotal = commissionProvider.CalculateSellRate(roomType.Rate.SurchargeTotal)
					// roomType.Rate.GrossProfitOnline = commissionProvider.CalculateSellRate(roomType.Rate.GrossProfitOnline)

				} else {

					roomType.Rate.PerNight = commissionProvider.CalculateSellRate(roomType.Rate.PerNight)
					roomType.Rate.PerNightBase = commissionProvider.CalculateSellRate(roomType.Rate.PerNightBase)
					roomType.Rate.Total = commissionProvider.CalculateSellRate(roomType.Rate.Total)

					roomType.Rate.SurchargeTotal = commissionProvider.CalculateSellRate(roomType.Rate.SurchargeTotal) // added to match hotel search

					//roomType.Rate.CommissionableTotal = commissionProvider.CalculateSellRate(roomType.Rate.CommissionableTotal)
					// roomType.Rate.NightlyRateTotal = commissionProvider.CalculateSellRate(roomType.Rate.NightlyRateTotal)
					// roomType.Rate.SurchargeTotal = commissionProvider.CalculateSellRate(roomType.Rate.SurchargeTotal)
					// roomType.Rate.GrossProfitOnline = commissionProvider.CalculateSellRate(roomType.Rate.GrossProfitOnline)
				}
			}*/
	}

	return hbeSearchResponse
}

func (m *ItineraryCloneAction) RefreshItineraryBooking(itineraryId int, bookingId int) (*repository.Itinerary, *repository.Booking) {
	booking := m.BookingRepository.Get(bookingId)
	m.ItineraryAction.RefreshBooking(booking)
	itinerary := m.ItineraryAction.LoadItinerary(itineraryId)
	m.ItineraryAction.PrepareBooking(booking)
	return itinerary, booking
}

func (m *ItineraryCloneAction) RefreshItineraryBookingWithSelectedRoom(
	itineraryId int,
	bookingId int,
	roomId string,
	roomRateCode string,
	providerId int,
) (*repository.Itinerary, *repository.Booking) {

	booking := m.BookingRepository.Get(bookingId)
	booking.BookingDetails.RoomId = roomId
	booking.BookingDetails.RoomRateCode = roomRateCode

	booking.ProviderId = providerId
	m.BookingRepository.Save(booking)

	m.ItineraryAction.RefreshBooking(booking)
	itinerary := m.ItineraryAction.LoadItinerary(itineraryId)
	m.ItineraryAction.PrepareBooking(booking)
	return itinerary, booking
}

func (m *ItineraryCloneAction) CloneItineraryHotel(itinerary *repository.Itinerary, request *model.RequestItineraryCloneStep1Confirm, firstName, lastName string, diff time.Duration, status int) bool {

	for _, booking := range itinerary.Bookings {
		oldId := booking.BookingId

		booking.BookingId = 0
		booking.OriginalBookingId.Valid = true
		booking.OriginalBookingId.Int64 = int64(oldId)
		booking.BookingGroupCode = itinerary.Code

		if m.Context.User != nil {
			booking.UserId = m.Context.User.Id
		} else {
			booking.UserId = itinerary.UserId
		}
		if m.Context.Agency != nil {
			booking.AgencyId = m.Context.Agency.Id
			booking.AffiliateProfileId = m.Context.Agency.AffiliateProfileId
			booking.Email = m.Context.Agency.Email
		} else {
			booking.AgencyId = itinerary.AgencyId
			agency := m.AgencyRepository.Get(itinerary.AgencyId)
			booking.AffiliateProfileId = agency.AffiliateProfileId
			booking.Email = agency.Email
			booking.ProfileId = agency.ProfileId
		}

		if m.Context.Profile != nil {
			booking.ProfileId = m.Context.Profile.Id
		}
		booking.ItineraryId = itinerary.Id
		booking.BookingGroupCode = itinerary.Code
		booking.CustomerName = firstName + " " + lastName
		booking.Status = status
		booking.ProviderBookingRef = ""
		booking.SpecialRequest = ""
		booking.ActionId = ""

		booking.BookingDetails.Notes = ""

		booking.PaidAt = utils.NullTime{Valid: false}
		booking.PaymentRef = ""

		//set checkin/checkout
		booking.CheckIn = booking.CheckIn.Add(diff)
		booking.CheckOut = booking.CheckOut.Add(diff)

		//set lead contact
		booking.BookingDetails.Firstname = firstName
		booking.BookingDetails.Lastname = lastName
		booking.BookingDetails.BookingEmail = request.AdultGuests[0].Email
		booking.BookingDetails.BookingGroupCode = itinerary.Code

		//set guests
		adultIdx := 0
		childrenIdx := 0
		for roomIdx, room := range booking.BookingDetails.Rooms {
			if roomIdx == 0 {
				room.Phone = request.AdultGuests[0].MobileNumber
			}
			for _, guest := range room.Guests {
				if guest.Type == "AD" {
					roomGuest := request.AdultGuests[adultIdx]
					guest.FirstName = roomGuest.FirstName
					guest.LastName = roomGuest.LastName
					guest.Title = m.GetTitle(roomGuest.Title, booking.ProviderId)

					adultIdx++
				} else {
					roomGuest := request.ChildGuests[childrenIdx]
					guest.FirstName = roomGuest.FirstName
					guest.LastName = roomGuest.LastName
					guest.Age = roomGuest.Age
					guest.Title = m.GetTitle(roomGuest.Title, booking.ProviderId)

					childrenIdx++
				}
			}
		}

		//create hotel booking
		m.BookingRepository.Save(booking)
	}

	return true
}

func (m *ItineraryCloneAction) GetTitle(title string, providerId int) string {
	if title == "" || providerId != models.DOTW || providerId != models.DOTWPromo {
		return title
	}

	switch strings.ToLower(title) {
	case "mr":
		return "147"
	case "mrs":
		return "149"
	case "ms":
		return "148"
	case "dr":
		return "558"
	}

	return ""
}

func (m *ItineraryCloneAction) AdjustFinalTitle(title string, providerId int) string {

	if providerId == models.Agoda {
		return ""
	}

	return title
}

func (m *ItineraryCloneAction) CloneItinerary(request *model.ItineraryCloneRequest) (*repository.Itinerary, error) {
	itinerary := m.ItineraryAction.LoadItineraryByStatus(request.ItineraryId, []int{
		repository.BookingStatusItineraryPreRequest,
		repository.BookingStatusItineraryDraft,
	})

	firstName := ""
	lastName := ""

	if request.Bookings != nil && len(request.Bookings) > 0 {
		firstName = request.Bookings[0].Rooms[0].Guests[0].FirstName
		lastName = request.Bookings[0].Rooms[0].Guests[0].LastName
	} else if request.Transfers != nil && len(request.Transfers) > 0 {
		firstName = request.Transfers[0].Guests[0].FirstName
		lastName = request.Transfers[0].Guests[0].LastName
	} else if request.Attractions != nil && len(request.Attractions) > 0 {
		firstName = request.Attractions[0].AttractionToClone.Paxes[0].FirstName
		lastName = request.Attractions[0].AttractionToClone.Paxes[0].LastName
	} else if request.CarRentals != nil && len(request.CarRentals) > 0 {
		firstName = request.CarRentals[0].CarRentalToClone.Firstname
		lastName = request.CarRentals[0].CarRentalToClone.Lastname
	} else if request.MultiTours != nil && len(request.MultiTours) > 0 {
		activityBookings := request.MultiTours[0].MultiTourToClone.BookingAnswers.ActivityBookings
		if len(activityBookings) > 0 {
			passenger := activityBookings[0].Passengers[0]
			//get first name and last name
			for _, item := range passenger.PassengerDetails {
				if item.QuestionId == "firstName" {
					firstName = item.Values[0]
				} else if item.QuestionId == "lastName" {
					lastName = item.Values[0]
				}
			}
		}
	}

	if firstName == "" && lastName == "" {
		itinerary.Status = 0
		m.BookingItineraryRepository.Save(itinerary)
	} else {
		itinerary.Status = 0
		itinerary.Code = fmt.Sprintf("%s%d",
			strings.ToUpper(firstName[0:1])+strings.ToUpper(lastName[0:1]),
			itinerary.Id)

		itinerary.Name = fmt.Sprintf("%s %s", firstName, lastName)

		itinerary.ActionId = ""

		m.BookingItineraryRepository.Save(itinerary)

		if !m.UpdateItineraryHotels(itinerary, request, firstName, lastName) {
			return nil, nil
		}

		if !m.UpdateItineraryTransfers(itinerary, request) {
			return nil, nil
		}

		if !m.UpdateItineraryAttractions(itinerary, request) {
			return nil, nil
		}

		if !m.UpdateItineraryCarRentals(itinerary, request) {
			return nil, nil
		}

		if !m.UpdateItineraryMultiTours(itinerary, request) {
			return nil, nil
		}
	}

	m.ItineraryAction.RefreshItineraryByItineraryId(itinerary.Id)
	m.ItineraryAction.RecalculateItineraryById(itinerary.Id)

	return itinerary, nil
}

func (m *ItineraryCloneAction) CloneItineraryTransfer(itinerary *repository.Itinerary, request *model.RequestItineraryCloneStep1Confirm, status int) bool {

	for idx, transferBooking := range itinerary.TransferBookings {
		oldId := transferBooking.Id

		transferBooking.Id = 0
		transferBooking.OriginalBookingId.Valid = true
		transferBooking.OriginalBookingId.Int64 = int64(oldId)

		if m.Context.User != nil {
			transferBooking.UserId = m.Context.User.Id
		} else {
			transferBooking.UserId = itinerary.UserId
		}
		if m.Context.Agency != nil {
			transferBooking.AgencyId = m.Context.Agency.Id
			transferBooking.AffiliateProfileId = m.Context.Agency.AffiliateProfileId
		} else {
			transferBooking.AgencyId = itinerary.AgencyId
			agency := m.AgencyRepository.Get(itinerary.AgencyId)
			transferBooking.AffiliateProfileId = agency.AffiliateProfileId
			transferBooking.ProfileId = agency.ProfileId
		}
		if m.Context.Profile != nil {
			transferBooking.ProfileId = m.Context.Profile.Id
		}

		transferBooking.ItineraryId = itinerary.Id
		transferBooking.ItineraryCode = itinerary.Code
		transferBooking.Status = status
		transferBooking.Title = request.AdultGuests[0].Title
		transferBooking.Firstname = request.AdultGuests[0].FirstName
		transferBooking.Lastname = request.AdultGuests[0].LastName
		transferBooking.Telephone = request.AdultGuests[0].MobileNumber
		transferBooking.Email = request.AdultGuests[0].Email
		transferBooking.BookingReference = ""

		transferBooking.PaidAt = utils.NullTime{Valid: false}
		transferBooking.PaymentRef = ""

		transferBookingDetail := &model.TransferDetails{}
		err := json.Unmarshal([]byte(transferBooking.DetailsJson), &transferBookingDetail)
		if err == nil {
			transfer := transferBookingDetail.BookingRequest.Request.Transfers[0]
			pickupTime, _ := time.Parse("2006-01-02T15:04:05", request.Transfers[idx].PickUptime)

			if transfer.ToDetails.Flight != nil || (transfer.FromDetails.Flight == nil && transfer.ToDetails.Cruise != nil) {
				pickupTime = pickupTime.Add(time.Duration((transfer.TransferTime+150)*(-1)) * time.Minute)
			}

			transferBooking.PickupOneway = pickupTime
			pickUpTimeStr := pickupTime.Format("2006-01-02T15:04:05")
			transferBookingDetail.BookingRequest.PickupOneway = pickUpTimeStr

			contact := transferBookingDetail.BookingRequest.Request.Contact
			contact.Firstname = request.AdultGuests[0].FirstName
			contact.Lastname = request.AdultGuests[0].LastName
			contact.Telephone = request.AdultGuests[0].MobileNumber
			contact.Email = request.AdultGuests[0].Email
			contact.Title = request.AdultGuests[0].Title

			if transfer.FromDetails.Flight != nil {
				transfer.FromDetails.Flight.ArrivalDateTime = pickUpTimeStr
				if request.Transfers[idx].Flight != nil {
					transfer.FromDetails.Flight.FlightNumber = request.Transfers[idx].Flight.FlightNumber
					transfer.FromDetails.Flight.OriginAirport = request.Transfers[idx].Flight.OriginAirport
				}
			} else if transfer.FromDetails.Cruise != nil {
				transfer.FromDetails.Cruise.ArrivalDateTime = pickUpTimeStr
				if request.Transfers[idx].Cruise != nil {
					transfer.FromDetails.Cruise.ShipName = request.Transfers[idx].Cruise.ShipName
					transfer.FromDetails.Cruise.CruiseLine = request.Transfers[idx].Cruise.CruiseLine
				}
			} else if transfer.FromDetails.Accommodation != nil {
				transfer.FromDetails.Accommodation.PickupDateTime = pickUpTimeStr
			}

			if transfer.ToDetails.Flight != nil {
				transfer.ToDetails.Flight.DepartureDateTime = pickupTime.Add(time.Duration(transfer.TransferTime+150) * time.Minute).Format("2006-01-02T15:04:05")
				if request.Transfers[idx].Flight != nil {
					transfer.ToDetails.Flight.FlightNumber = request.Transfers[idx].Flight.FlightNumber
					transfer.ToDetails.Flight.DestinationAirport = request.Transfers[idx].Flight.DestinationAirport
				}
			} else if transfer.ToDetails.Cruise != nil {
				transfer.ToDetails.Cruise.DepartureDateTime = pickupTime.Add(time.Duration(transfer.TransferTime+150) * time.Minute).Format("2006-01-02T15:04:05")
				if request.Transfers[idx].Cruise != nil {
					transfer.ToDetails.Cruise.ShipName = request.Transfers[idx].Cruise.ShipName
					transfer.ToDetails.Cruise.CruiseLine = request.Transfers[idx].Cruise.CruiseLine
				}
			}
			detailsJson, _ := json.Marshal(transferBookingDetail)
			transferBooking.DetailsJson = string(detailsJson)
		}

		//create transfer booking
		m.TransferBookingRepository.Save(transferBooking)
	}

	return true
}

func (m *ItineraryCloneAction) CloneItineraryAttraction(itinerary *repository.Itinerary, request *model.RequestItineraryCloneStep1Confirm, firstName, lastName string, status int) bool {

	for _, booking := range itinerary.AttractionBookings {

		oldId := booking.BookingId

		attraction := From(request.Attractions).Where(func(i interface{}) bool {
			return i.(*model.AttractionCloneBookingInfo).OriginalBookngId == oldId
		}).First()

		activityDb, err := model.NewAttractionBookingDbFromBooking(booking)

		if err != nil {
			return false
		}

		booking.BookingId = 0
		booking.OriginalBookingId.Valid = true
		booking.OriginalBookingId.Int64 = int64(oldId)
		booking.BookingGroupCode = itinerary.Code
		booking.BookingDetails.Notes = ""

		if m.Context.User != nil {
			booking.UserId = m.Context.User.Id
		} else {
			booking.UserId = itinerary.UserId
		}
		if m.Context.Agency != nil {
			booking.AgencyId = m.Context.Agency.Id
			booking.AffiliateProfileId = m.Context.Agency.AffiliateProfileId
		} else {
			booking.AgencyId = itinerary.AgencyId
			agency := m.AgencyRepository.Get(itinerary.AgencyId)
			booking.AffiliateProfileId = agency.AffiliateProfileId
			booking.ProfileId = agency.ProfileId
		}
		if m.Context.Profile != nil {
			booking.ProfileId = m.Context.Profile.Id
		}
		booking.ItineraryId = itinerary.Id
		activityDb.Details.BookingRequest.ItineraryId = itinerary.Id
		booking.BookingGroupCode = itinerary.Code
		booking.CustomerName = fmt.Sprintf("%s %s", firstName, lastName)
		if m.Context.Agency != nil {
			booking.Email = m.Context.Agency.Email
		}
		booking.Status = status
		booking.ProviderBookingRef = ""

		booking.PaidAt = utils.NullTime{Valid: false}
		booking.PaymentRef = ""

		adultIdx := 0
		childrenIdx := 0
		for _, pax := range activityDb.Details.BookingRequest.Paxes {
			if pax.Type != "CHILD" {
				roomGuest := request.AdultGuests[adultIdx]
				pax.Firstname = roomGuest.FirstName
				pax.Lastname = roomGuest.LastName
				if roomGuest.Age > 0 {
					pax.Age = roomGuest.Age
				}

				adultIdx++
			} else {
				roomGuest := request.ChildGuests[childrenIdx]
				pax.Firstname = roomGuest.FirstName
				pax.Lastname = roomGuest.LastName
				if roomGuest.Age > 0 {
					pax.Age = roomGuest.Age
				}

				childrenIdx++
			}
		}

		activityDb.Details.BookingRequest.Email = request.AdultGuests[0].Email
		activityDb.Details.BookingRequest.Phone = request.AdultGuests[0].MobileNumber
		activityDb.Details.BookingRequest.Answers = attraction.(*model.AttractionCloneBookingInfo).Answers

		activityDb.Details.ConfirmationRequest = nil
		activityDb.Details.ConfirmationResponse = nil
		activityDb.Details.CancellationResponse = nil

		newCheckIn, _ := time.Parse("2006-01-02", attraction.(*model.AttractionCloneBookingInfo).From)
		diff := newCheckIn.Sub(booking.CheckIn)

		booking.CheckIn = booking.CheckIn.Add(diff)
		booking.CheckOut = booking.CheckOut.Add(diff)
		activityDb.Details.BookingRequest.From = booking.CheckIn.Format("2006-01-02")
		activityDb.Details.BookingRequest.To = booking.CheckOut.Format("2006-01-02")
		activityDb.UpdateAttractionDetailsBookingData()

		//create attraction booking
		m.BookingRepository.Save(booking)
	}

	return true
}

func (m *ItineraryCloneAction) CloneItineraryCarRental(itinerary *repository.Itinerary, request *model.RequestItineraryCloneStep1Confirm, firstName, lastName string, status int) bool {

	for _, booking := range itinerary.CarRentalBookings {

		oldId := booking.BookingId

		carrental := From(request.CarRentals).Where(func(i interface{}) bool {
			return i.(*model.CarRentalCloneBookingInfo).OriginalBookngId == oldId
		}).First().(*model.CarRentalCloneBookingInfo)

		carRentalDb, err := model.NewCarRentalBookingDbFromBooking(booking)

		if err != nil {
			return false
		}

		booking.BookingId = 0
		booking.OriginalBookingId.Valid = true
		booking.OriginalBookingId.Int64 = int64(oldId)
		booking.BookingDetails.Notes = ""

		if m.Context.User != nil {
			booking.UserId = m.Context.User.Id
		} else {
			booking.UserId = itinerary.UserId
		}
		if m.Context.Agency != nil {
			booking.AgencyId = m.Context.Agency.Id
			booking.AffiliateProfileId = m.Context.Agency.AffiliateProfileId
		} else {
			booking.AgencyId = itinerary.AgencyId
			agency := m.AgencyRepository.Get(itinerary.AgencyId)
			booking.AffiliateProfileId = agency.AffiliateProfileId
			booking.ProfileId = agency.ProfileId
		}
		if m.Context.Profile != nil {
			booking.ProfileId = m.Context.Profile.Id
		}
		booking.ItineraryId = itinerary.Id
		carRentalDb.Details.BookingRequest.ItineraryId = itinerary.Id
		booking.BookingGroupCode = itinerary.Code
		booking.CustomerName = fmt.Sprintf("%s %s", firstName, lastName)
		if m.Context.Agency != nil {
			booking.Email = m.Context.Agency.Email
		}
		booking.Status = status
		booking.ProviderBookingRef = ""

		booking.PaidAt = utils.NullTime{Valid: false}
		booking.PaymentRef = ""

		carRentalDb.Details.BookingRequest.Firstname = carrental.Firstname
		carRentalDb.Details.BookingRequest.Lastname = carrental.Lastname
		carRentalDb.Details.BookingRequest.Country = carrental.Country
		carRentalDb.Details.BookingRequest.Address = carrental.Address
		carRentalDb.Details.BookingRequest.City = carrental.City
		carRentalDb.Details.BookingRequest.PostalCode = carrental.PostalCode
		carRentalDb.Details.BookingRequest.StateCode = carrental.StateCode
		carRentalDb.Details.BookingRequest.Street = carrental.Street

		birthdate, err := time.Parse(utils.LayoutDDMMYYYY_Backslash, carrental.Birthdate)
		if err == nil {
			carRentalDb.Details.BookingRequest.Birthdate = birthdate.Format(utils.LayoutYYYYMMDD)
		}
		carRentalDb.Details.BookingRequest.HasAdditional = carrental.HasAdditional
		carRentalDb.Details.BookingRequest.Firstname2 = carrental.Firstname2
		carRentalDb.Details.BookingRequest.Lastname2 = carrental.Lastname2
		carRentalDb.Details.BookingRequest.Birthdate2 = carrental.Birthdate2

		carRentalDb.Details.BookingRequest.Email = request.AdultGuests[0].Email
		carRentalDb.Details.BookingRequest.Phone = request.AdultGuests[0].MobileNumber
		carRentalDb.Details.BookingRequest.FromLocationGeo = carRentalDb.Details.RateDetail.LocationDetails[0].AdditionalInfo.TPA_Extensions.Position.Latitude + "," + carRentalDb.Details.RateDetail.LocationDetails[0].AdditionalInfo.TPA_Extensions.Position.Longitude
		carRentalDb.Details.BookingRequest.ToLocationGeo = carRentalDb.Details.RateDetail.LocationDetails[1].AdditionalInfo.TPA_Extensions.Position.Latitude + "," + carRentalDb.Details.RateDetail.LocationDetails[1].AdditionalInfo.TPA_Extensions.Position.Longitude
		carRentalDb.Details.BookingRequest.VechicleCode = carRentalDb.Details.RateDetail.Vehicle.Code

		carRentalDb.Details.ConfirmationResponse = nil
		carRentalDb.Details.CancellationResponse = nil

		newCheckIn, _ := time.Parse(utils.LayoutYYYYMMDDHHMMSS, carrental.From)
		diff := newCheckIn.Sub(booking.CheckIn)

		booking.CheckIn = newCheckIn
		booking.CheckOut = booking.CheckOut.Add(diff)
		carRentalDb.Details.BookingRequest.From = booking.CheckIn.Format(utils.LayoutUTC)
		carRentalDb.Details.BookingRequest.To = booking.CheckOut.Format(utils.LayoutUTC)

		birthday, _ := time.Parse(utils.LayoutDDMMYYYY_Backslash, carrental.Birthdate)
		years := time.Now().Year() - birthday.Year()
		if time.Now().YearDay() < birthday.YearDay() {
			years--
		}

		rateDetail := carRentalDb.Details.RateDetail
		//fetch vehicle information from carnect
		searchResult, newIdContext := m.CarRentalClient.RateRule(&model.CarRentalRateSearchRequest{
			StartDate: carRentalDb.Details.BookingRequest.From,
			EndDate:   carRentalDb.Details.BookingRequest.To,

			FromLocationCode: rateDetail.LocationDetails[0].Code,
			ToLocationCode:   rateDetail.LocationDetails[1].Code,
			DriverAge:        years,
			DriverCountry:    carrental.Country,
			VendorCarType:    rateDetail.Vehicle.VendorCarType,
			VendorRateID:     rateDetail.RentalRate.RateQualifier.VendorRateID,
			VendorPrefCode:   rateDetail.VehRentalCore.Code,
			VehicleClassSize: rateDetail.Vehicle.VehClass.Size,
			ExcessHash:       m.ItineraryAction.GetExcessHash(rateDetail.RentalRate.VehicleCharges.VehicleCharge, rateDetail.PricedCoverages),
		})

		fmt.Println("selectedVehicle", searchResult)

		if searchResult != nil {
			carRentalDb.Details.BookingRequest.IdContext = newIdContext
			carRentalDb.Details.RateDetail = searchResult.Result.Result
		} else {
			carRentalDb.Details.RateDetail = nil
		}

		carRentalDb.UpdateCarRentalDetailsBookingData()

		//create attraction booking
		m.BookingRepository.Save(booking)
	}

	return true
}

func (m *ItineraryCloneAction) CloneItineraryPreRequest(request *model.ItineraryClonePreRequest) (*repository.Itinerary, error) {
	itinerary := m.ItineraryAction.LoadItineraryByStatus(request.ItineraryId, []int{
		repository.BookingStatusConfirmed,
		repository.BookingStatusItineraryDraft,
		repository.BookingStatusItineraryHold,
		repository.BookingStatusItineraryDeferred,
	})

	newCheckInDate, _ := time.Parse(utils.LayoutYYYYMMDD, request.FirstCheckIn)
	oldCheckInDate := itinerary.FirstCheckIn.Time
	diffDate := newCheckInDate.Sub(oldCheckInDate)

	firstName := request.CustomerForAdults[0].FirstName
	lastName := request.CustomerForAdults[0].LastName
	//check availability
	for _, booking := range itinerary.Bookings {
		booking.UserId = m.Context.User.Id
		booking.AgencyId = m.Context.Agency.Id
		booking.ProfileId = m.Context.Profile.Id
		booking.AffiliateProfileId = m.Context.Agency.AffiliateProfileId
		booking.BookingGroupCode = itinerary.Code
		booking.CustomerName = firstName + " " + lastName
		booking.Email = m.Context.Agency.Email
		//set lead contact
		booking.BookingDetails.Firstname = firstName
		booking.BookingDetails.Lastname = lastName
		booking.BookingDetails.BookingEmail = request.CustomerForAdults[0].Email
		booking.CheckIn = booking.CheckIn.Add(diffDate)
		booking.CheckOut = booking.CheckOut.Add(diffDate)

		m.CheckCloneRequest(booking)
	}

	return itinerary, nil
}

func (m *ItineraryCloneAction) CheckCloneRequest(booking *repository.Booking) error {
	logScope := m.Log.StartLogScope(utils.LogScopeRef{})

	request := m.ItineraryAction.GenerateHbeRequest(booking)

	if request == nil {
		logScope.LogEvent(utils.EventTypeError, "RefreshBooking - GenerateHbeRequest", fmt.Sprintf("%s", "error"))
		return nil
	}
	logScope.LogEvent(utils.EventTypeInfo1, "RefreshBooking - request", fmt.Sprintf("%v", *request))

	response := m.HbeClient.SearchRequest(request)

	if response.ErrorMessages != nil && len(response.ErrorMessages) > 0 {
		return nil
	}

	return nil
}

func (m *ItineraryCloneAction) UpdateItineraryHotels(itinerary *repository.Itinerary, request *model.ItineraryCloneRequest, firstName, lastName string) bool {

	if request.Bookings != nil {
		for _, booking := range itinerary.Bookings {
			bookingId := booking.BookingId
			var bookingContact *model.BookingContact = nil
			for _, temp := range request.Bookings {
				if temp.Id == bookingId {
					bookingContact = temp
					break
				}
			}

			if bookingContact == nil {
				return false
			}

			guest := bookingContact.Rooms[0].Guests[0]

			booking.BookingGroupCode = itinerary.Code
			booking.CustomerName = guest.FirstName + " " + guest.LastName
			booking.Status = 100
			booking.ProviderBookingRef = ""
			//set lead contact
			booking.BookingDetails.Firstname = guest.FirstName
			booking.BookingDetails.Lastname = guest.LastName

			//set guests
			for idx, room := range booking.BookingDetails.Rooms {
				if len(bookingContact.Rooms) > idx {
					roomGuests := bookingContact.Rooms[idx]

					room.Phone = roomGuests.MobileNumber
					room.BedTypeId2 = roomGuests.BedTypeId2
					room.BedTypeId2Description = roomGuests.BedTypeId2Description

					for guestIdx, guest := range room.Guests {
						if len(roomGuests.Guests) > guestIdx {
							roomGuest := roomGuests.Guests[guestIdx]
							guest.FirstName = roomGuest.FirstName
							guest.LastName = roomGuest.LastName
							guest.Age = roomGuest.Age
							guest.Title = m.AdjustFinalTitle(roomGuest.Title, booking.ProviderId)
							guest.CountryResidenceCode = roomGuest.CountryResidenceCode
							guest.CountryNationalityCode = roomGuest.CountryCode
						}
					}
				}
			}

			//update hotel booking
			m.BookingRepository.Save(booking)
		}
	}

	return true
}

func (m *ItineraryCloneAction) UpdateItineraryTransfers(itinerary *repository.Itinerary, request *model.ItineraryCloneRequest) bool {

	if request.Transfers != nil {
		for _, transferBooking := range itinerary.TransferBookings {
			oldId := transferBooking.Id
			var bookingContact *model.BookingContact = nil
			for _, temp := range request.Transfers {
				if temp.Id == oldId {
					bookingContact = temp
					break
				}
			}

			if bookingContact == nil {
				return false
			}

			transferBooking.ItineraryCode = itinerary.Code
			transferBooking.Status = 100
			transferBooking.Firstname = bookingContact.Guests[0].FirstName
			transferBooking.Lastname = bookingContact.Guests[0].LastName
			transferBooking.Telephone = bookingContact.Guests[0].MobileNumber
			transferBooking.Email = bookingContact.Guests[0].Email
			transferBooking.BookingReference = ""

			transferBooking.PaidAt = utils.NullTime{Valid: false}
			transferBooking.PaymentRef = ""

			pickupOneway, _ := time.Parse("2006-01-02T15:04:05", bookingContact.PickupOneway)
			transferBooking.PickupOneway = pickupOneway

			transferBookingDetail := &model.TransferDetails{}
			err := json.Unmarshal([]byte(transferBooking.DetailsJson), &transferBookingDetail)
			if err == nil {

				transferBookingDetail.BookingRequest.PickupOneway = bookingContact.PickupOneway

				contact := transferBookingDetail.BookingRequest.Request.Contact
				contact.Firstname = bookingContact.Guests[0].FirstName
				contact.Lastname = bookingContact.Guests[0].LastName
				contact.Telephone = bookingContact.Guests[0].MobileNumber
				contact.Email = bookingContact.Guests[0].Email
				transfer := transferBookingDetail.BookingRequest.Request.Transfers[0]
				if transfer.FromDetails.Flight != nil {
					transfer.FromDetails.Flight.ArrivalDateTime = bookingContact.PickupTime
					if bookingContact.FlightNumber != "" {
						transfer.FromDetails.Flight.FlightNumber = bookingContact.FlightNumber
					}
				} else if transfer.FromDetails.Cruise != nil {
					transfer.FromDetails.Cruise.ArrivalDateTime = bookingContact.PickupTime
				} else if transfer.FromDetails.Accommodation != nil {
					transfer.FromDetails.Accommodation.PickupDateTime = bookingContact.PickupTime
				}

				if transfer.ToDetails.Flight != nil {
					if bookingContact.FlightNumber != "" {
						transfer.ToDetails.Flight.FlightNumber = bookingContact.FlightNumber
					}

					if bookingContact.DepartureTime != "" {
						transfer.ToDetails.Flight.DepartureDateTime = bookingContact.DepartureTime
					} else {
						transfer.ToDetails.Flight.DepartureDateTime = pickupOneway.Add(time.Duration(transfer.TransferTime+150) * time.Minute).Format("2006-01-02T15:04:05")
					}
				} else if transfer.ToDetails.Cruise != nil {
					if bookingContact.DepartureTime != "" {
						transfer.ToDetails.Cruise.DepartureDateTime = bookingContact.DepartureTime
					} else {
						transfer.ToDetails.Cruise.DepartureDateTime = pickupOneway.Add(time.Duration(transfer.TransferTime+150) * time.Minute).Format("2006-01-02T15:04:05")
					}
				}
				detailsJson, _ := json.Marshal(transferBookingDetail)
				transferBooking.DetailsJson = string(detailsJson)
			}

			//create transfer booking
			m.TransferBookingRepository.Save(transferBooking)
		}
	}

	return true
}

func (m *ItineraryCloneAction) UpdateItineraryAttractions(itinerary *repository.Itinerary, request *model.ItineraryCloneRequest) bool {

	if request.Attractions != nil {

		for _, booking := range itinerary.AttractionBookings {

			oldId := booking.BookingId
			var bookingContact *model.BookingContact = nil
			for _, temp := range request.Attractions {
				if temp.Id == oldId {
					bookingContact = temp
					break
				}
			}

			if bookingContact == nil ||
				bookingContact.AttractionToClone == nil ||
				len(bookingContact.AttractionToClone.Paxes) == 0 {
				return false
			}

			mainPax := bookingContact.AttractionToClone.Paxes[0]

			booking.BookingGroupCode = itinerary.Code
			booking.CustomerName = fmt.Sprintf("%s %s", mainPax.FirstName, mainPax.LastName)
			booking.Email = m.Context.Agency.Email
			booking.Status = 100
			booking.ProviderBookingRef = ""

			booking.PaidAt = utils.NullTime{Valid: false}
			booking.PaymentRef = ""

			paxRequests := []*model.PaxRequest{}

			for _, pax := range bookingContact.AttractionToClone.Paxes {
				paxRequests = append(paxRequests, &model.PaxRequest{
					Age:       pax.Age,
					Firstname: pax.FirstName,
					Lastname:  pax.LastName,
					Type:      pax.Type,
				})
			}

			activityDb, err := model.NewAttractionBookingDbFromBooking(booking)

			if err != nil {
				return false
			}
			activityDb.Details.BookingRequest.ItineraryId = itinerary.Id

			activityDb.Details.BookingRequest.Paxes = paxRequests
			activityDb.Details.BookingRequest.Email = bookingContact.AttractionToClone.Email
			activityDb.Details.BookingRequest.Phone = bookingContact.AttractionToClone.Phone

			activityDb.Details.ConfirmationRequest = nil
			activityDb.Details.ConfirmationResponse = nil
			activityDb.Details.CancellationResponse = nil

			activityDb.UpdateAttractionDetailsBookingData()

			//create attraction booking
			m.BookingRepository.Save(booking)
		}

	}

	return true
}

func (m *ItineraryCloneAction) GetItineraryCloneUnavailbleInformation(id int) *model.ItineraryCloneUnavailableSummary {
	itinerary := m.BookingItineraryRepository.Get(id)

	if itinerary.CustomerDetails.Valid {
		result := &model.ItineraryCloneUnavailableSummary{}
		json.Unmarshal([]byte(itinerary.CustomerDetails.String), &result)

		return result
	}

	return nil
}
