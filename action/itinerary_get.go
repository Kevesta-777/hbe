package action

import (
	"roomres/action/deferred"
	"roomres/model"
	"roomres/model/cloning"
	"roomres/providers/directsupplier"
	"roomres/repository"
	"roomres/utils"
	"sync"
	"time"

	. "github.com/ahmetb/go-linq"
)

const (
	FULL_PAYMENT_DEADLINE_GAP = -10
	MULTITOUR_DEPOSIT_DAYS    = -10
)

func (m *ItineraryAction) GetItinerary(id int) *repository.Itinerary {

	itinerary := m.LoadItinerary(id)

	agency := m.AgencyRepository.Get(itinerary.AgencyId)

	From(itinerary.Bookings).Sort(func(i interface{}, j interface{}) bool {

		booking1 := i.(*repository.Booking)
		booking2 := j.(*repository.Booking)

		return booking1.CheckIn.Before(booking2.CheckIn)

	}).ToSlice(&itinerary.Bookings)

	//m.PopulateItineraryInfo(itinerary, itinerary.Bookings)

	var wg sync.WaitGroup

	wg.Add(1)

	go func() {

		if m.Context != nil && m.Context.Agency != nil && itinerary.IsSharedTemplate(m.Context.Agency.Id) {

			m.GenerateTemplatePricing(m.Context.Agency.ProfileId, m.Context.Agency.Id, m.Context.User.Id, itinerary)
		}

		wg.Done()
	}()

	if m.Context != nil && m.Context.Agency != nil && m.Context.Agency.IsLoyaltyActive() {

		itinerary.LoyaltySpendInfo = m.LoyaltyAction.GetLoyaltySpendInfo(&model.LoyaltyInfoRequest{

			AgencyId: m.Context.Agency.Id,
			UserId:   m.Context.User.Id,
		})

		itinerary.LoyaltyEarningInfo = m.LoyaltyAction.GetItineraryEarningInfo(itinerary)
	}

	if m.Context != nil && m.Context.Agency != nil && (len(itinerary.Bookings) > 0 ||
		len(itinerary.TransferBookings) > 0 ||
		len(itinerary.AttractionBookings) > 0 ||
		len(itinerary.CarRentalBookings) > 0 ||
		len(itinerary.MultiTourBookings) > 0) {

		isDeferred := m.Context.Agency.SettingsCheckDeferred()

		deadLine := itinerary.CancellationDeadline

		if deadLine.Valid && len(itinerary.MultiTourBookings) > 0 {
			deadLine.Time.AddDate(0, 0, MULTITOUR_DEPOSIT_DAYS)
		}
		itinerary.AllowBookHold = m.AllowBookHoldNull(deadLine)

		itinerary.AllowDefer = isDeferred && deferred.AllowDeferNull(itinerary.CancellationDeadline, m.Context.Agency.DeferDays)
		itinerary.DeferPaymentDate = deferred.DeferPaymentDate(itinerary.CancellationDeadline, m.Context.Agency.DeferDays)
		itinerary.DeferDays = m.Context.Agency.DeferDays
		itinerary.PayInDays = m.DeferRuleAction.CalculatePayInDaysFromPayByDate(itinerary.ProfileId, itinerary.PayByDate.Time)

		if itinerary.PayInDays == 0 {
			if itinerary.Status == repository.ItineraryStatusDeferred {
				itinerary.PayByDateDisplay = itinerary.PayByDate.Time.Format(utils.LayoutDD_Month_YYYY)
			} else {
				itinerary.PayByDateDisplay = ""
			}
		} else {
			itinerary.PayByDateDisplay = itinerary.PayByDate.Time.Format(utils.LayoutDD_Month_YYYY)
		}
	}

	dsNoPayment := false

	if len(itinerary.Bookings) > 0 {

		for _, booking := range itinerary.Bookings {
			m.PrepareBooking(booking)

			if booking.ProviderId == directsupplier.DirectSupplierProviderId && agency.SettingsDSNOPayment() {
				dsNoPayment = true
			}
		}
	}

	itinerary.DsNoPayment = dsNoPayment

	for _, booking := range itinerary.TransferBookings {
		m.PrepareTransferBooking(booking)
	}

	for _, booking := range itinerary.AttractionBookings {
		m.PrepareAttractionBooking(booking)
	}

	for _, booking := range itinerary.CarRentalBookings {
		m.PrepareCarRentalBooking(booking)
	}

	for _, booking := range itinerary.MultiTourBookings {
		m.PrepareMultiTourBooking(booking)
	}

	if itinerary.FirstCheckIn.Valid {
		itinerary.FirstCheckInString = itinerary.FirstCheckIn.Time.Format(utils.LayoutYYYYMMDD)
	}

	if m.Context.Agency != nil && m.Context.User != nil {
		itinerary.PaymentMethods = m.PaymentAction.ListPaymentMethodCodes(m.Context.Agency.Id, m.Context.User.Id)
	}

	/*
		if itinerary.Status == repository.ItineraryStatusDeferred {
			itinerary.PaymentMethods = m.PaymentAction.ListCCPaymentMethodCodes()
		}
	*/

	itinerary.PayDeadline = m.CalculatePayDeadline(itinerary.ProfileId, itinerary.HoldAt)

	itinerary.SortBookings()

	wg.Wait()

	if itinerary.CancellationDeadline.Valid {
		fullPaymentDeadlineDate := itinerary.CancellationDeadline.Time.AddDate(0, 0, FULL_PAYMENT_DEADLINE_GAP)
		if fullPaymentDeadlineDate.After(time.Now().AddDate(0, 0, 2)) {
			itinerary.FullPaymentDeadline = fullPaymentDeadlineDate.Format(utils.LayoutYYYYMMDD)
		}
	}

	itinerary.CreditLimit = m.GenerateCreditLimit(itinerary)
	return itinerary
}

func (m *ItineraryAction) GetItinerarySimple(id int) *repository.Itinerary {

	itinerary := m.BookingItineraryRepository.Get(id)

	return itinerary
}

func (m *ItineraryAction) GetItineraryForQuote(id int) *repository.Itinerary {

	itinerary := m.LoadItineraryByStatus(id, []int{
		repository.BookingStatusConfirmed,
		repository.BookingStatusItineraryDeferred,
		repository.BookingStatusItineraryDraft,
		repository.BookingStatusItineraryHold,
		repository.BookingStatusItineraryDraftExpired,
		// repository.BookingStatusItineraryDraftUnavailable,
		repository.BookingStatusItineraryPreRequest,
		repository.BookingStatusItineraryTemplate,
		repository.BookingStatusItineraryCustomerSelectedDates,
		repository.BookingStatusItineraryCustomerSubmitedSelection,
		repository.BookingStatusDepositTaken,
	})

	From(itinerary.Bookings).Sort(func(i interface{}, j interface{}) bool {

		booking1 := i.(*repository.Booking)
		booking2 := j.(*repository.Booking)

		return booking1.CheckIn.Before(booking2.CheckIn)

	}).ToSlice(&itinerary.Bookings)

	//m.PopulateItineraryInfo(itinerary, itinerary.Bookings)

	if m.Context.Agency != nil && m.Context.Agency.IsLoyaltyActive() {

		itinerary.LoyaltySpendInfo = m.LoyaltyAction.GetLoyaltySpendInfo(&model.LoyaltyInfoRequest{

			AgencyId: itinerary.AgencyId,
			UserId:   itinerary.UserId,
		})

		itinerary.LoyaltyEarningInfo = m.LoyaltyAction.GetItineraryEarningInfo(itinerary)
	}

	if m.Context.Agency != nil && (len(itinerary.Bookings) > 0 || len(itinerary.TransferBookings) > 0 || len(itinerary.AttractionBookings) > 0 || len(itinerary.MultiTourBookings) > 0) {
		deadLine := itinerary.CancellationDeadline

		if deadLine.Valid && len(itinerary.MultiTourBookings) > 0 {
			deadLine.Time.AddDate(0, 0, MULTITOUR_DEPOSIT_DAYS)
		}
		itinerary.AllowBookHold = m.AllowBookHoldNull(deadLine)

		itinerary.AllowDefer = deferred.AllowDeferNull(itinerary.CancellationDeadline, m.Context.Agency.DeferDays)
		itinerary.DeferPaymentDate = deferred.DeferPaymentDate(itinerary.CancellationDeadline, m.Context.Agency.DeferDays)
		itinerary.DeferDays = m.Context.Agency.DeferDays
	}

	if len(itinerary.Bookings) > 0 {

		for _, booking := range itinerary.Bookings {
			m.PrepareBooking(booking)
		}
	}

	for _, booking := range itinerary.TransferBookings {
		m.PrepareTransferBooking(booking)
	}

	for _, booking := range itinerary.AttractionBookings {
		m.PrepareAttractionBooking(booking)
	}

	for _, booking := range itinerary.CarRentalBookings {
		m.PrepareCarRentalBooking(booking)
	}

	for _, booking := range itinerary.MultiTourBookings {
		m.PrepareMultiTourBooking(booking)
	}

	if itinerary.FirstCheckIn.Valid {
		itinerary.FirstCheckInString = itinerary.FirstCheckIn.Time.Format(utils.LayoutYYYYMMDD)
	}

	if m.Context.Agency != nil && m.Context.User != nil {
		itinerary.PaymentMethods = m.PaymentAction.ListPaymentMethodCodes(m.Context.Agency.Id, m.Context.User.Id)
	}

	itinerary.PayDeadline = m.CalculatePayDeadline(itinerary.ProfileId, itinerary.HoldAt)

	itinerary.SortBookings()

	return itinerary
}

func (m *ItineraryAction) GetConfirmedItinerary(id int) *repository.Itinerary {

	itinerary := m.LoadItineraryByStatus(id, []int{repository.BookingStatusConfirmed, repository.BookingStatusItineraryDeferred, repository.BookingStatusDepositTaken})

	From(itinerary.Bookings).Sort(func(i interface{}, j interface{}) bool {

		booking1 := i.(*repository.Booking)
		booking2 := j.(*repository.Booking)

		return booking1.CheckIn.Before(booking2.CheckIn)

	}).ToSlice(&itinerary.Bookings)

	for _, booking := range itinerary.Bookings {
		m.PrepareBooking(booking)
	}

	for _, booking := range itinerary.TransferBookings {
		m.PrepareTransferBooking(booking)
	}

	for _, booking := range itinerary.AttractionBookings {
		m.PrepareAttractionBooking(booking)

		activityDb, err := model.NewAttractionBookingDbFromBooking(booking)

		if err != nil {
			// do something
			continue
		}

		booking.Activities = activityDb.Details
	}

	for _, booking := range itinerary.CarRentalBookings {
		m.PrepareCarRentalBooking(booking)

		activityDb, err := model.NewCarRentalBookingDbFromBooking(booking)

		if err != nil {
			// do something
			continue
		}

		booking.Activities = activityDb.Details
	}

	for _, booking := range itinerary.MultiTourBookings {
		m.PrepareMultiTourBooking(booking)

		activityDb, err := model.NewMultiTourBookingDbFromBooking(booking)

		if err != nil {
			// do something
			continue
		}

		booking.Activities = activityDb.Details
	}

	itinerary.SortBookings()

	activeEvent := m.EventScheduleRepository.GetActiveEvent(repository.AttractionUpsellEvent, itinerary.Id)
	if activeEvent != nil {
		itinerary.EventSchedule = activeEvent
	} else {
		// if m.Context.Agency.SettingsUpsellAttractions() && itinerary.Status == repository.ItineraryStatusConfirmed && len(itinerary.Bookings) >= 1 && itinerary.FirstCheckIn.Time.After(time.Now()) {
		if m.Context.Agency.SettingsUpsellAttractions() && itinerary.Status == repository.ItineraryStatusConfirmed && len(itinerary.Bookings) >= 1 && itinerary.FirstCheckIn.Time.After(time.Now().AddDate(0, 0, 7)) {
			//check if it is a upsell booking
			booking := itinerary.Bookings[0]
			cityName := booking.Hotel.City
			//fmt.Println("cityName", cityName)
			// cityName = "Singapore"
			if cityName != "" {
				merchpageDestination := m.MerchpageDestinationRepository.GetByKeyword(cityName)
				if merchpageDestination != nil {
					itinerary.UpsellInfo = &repository.UpsellInfo{
						MerchPageId: merchpageDestination.MerchpageId,
					}
				}
			}
		}
	}

	return itinerary
}

func (m *ItineraryAction) GetItineraryForClone(id int) *cloning.Itinerary {

	itinerary := m.LoadItineraryByStatus(id, []int{
		repository.BookingStatusConfirmed,
		repository.BookingStatusItineraryDeferred,
		repository.BookingStatusItineraryDraft,
		repository.BookingStatusItineraryHold,
		repository.BookingStatusItineraryDraftExpired,
		repository.BookingStatusItineraryDraftUnavailable,
		repository.BookingStatusItineraryPreRequest,
	})

	itineraryToClone := &cloning.Itinerary{
		Itinerary: *itinerary,
	}

	for _, booking := range itineraryToClone.Bookings {
		m.PrepareBooking(booking)
	}

	itineraryToClone.SortBookings()

	for _, booking := range itineraryToClone.Bookings {
		m.PrepareBooking(booking)
	}

	for _, booking := range itineraryToClone.TransferBookings {
		m.PrepareTransferBooking(booking)
	}

	for _, booking := range itineraryToClone.AttractionBookings {
		m.PrepareAttractionBooking(booking)
	}

	for _, booking := range itineraryToClone.CarRentalBookings {
		m.PrepareCarRentalBooking(booking)
	}

	for _, booking := range itineraryToClone.MultiTourBookings {
		m.PrepareMultiTourBooking(booking)
	}

	return itineraryToClone
}

func (m *ItineraryAction) ProduceAttractionBookingToClone(booking *repository.Booking) *cloning.AttractionBooking {

	attractionBooking := &cloning.AttractionBooking{
		Booking:           *booking,
		AttractionToClone: nil,
	}

	activityDb, err := model.NewAttractionBookingDbFromBooking(booking)

	if err != nil {
		// do something
		return attractionBooking
	}

	if activityDb.Details.BookingRequest == nil {
		return attractionBooking
	}

	attractionToClone := &cloning.AttractionToClone{
		Name:         activityDb.Details.GetName(),
		ModalityName: activityDb.Details.GetModalityName(),
		Address:      activityDb.Details.GetAddress(),
		PaxInfo:      activityDb.Details.GetPaxInfoFromRequest(),
		Email:        activityDb.Details.BookingRequest.Email,
		Phone:        activityDb.Details.BookingRequest.Phone,
	}

	for _, pax := range activityDb.Details.BookingRequest.Paxes {
		attractionToClone.Paxes = append(attractionToClone.Paxes, &cloning.Pax{
			FirstName: pax.Firstname,
			LastName:  pax.Lastname,
			Age:       pax.Age,
			Type:      pax.Type,
		})
	}

	for _, answer := range activityDb.Details.BookingRequest.Answers {
		attractionToClone.Questions = append(attractionToClone.Questions, &cloning.Question{
			Text:   answer.Question.Text,
			Code:   answer.Question.Code,
			Answer: answer.Answer,
		})
	}

	attractionBooking.AttractionToClone = attractionToClone

	return attractionBooking
}
