package action

import (
	"fmt"
	utils2 "roomres/action/utils"
	"roomres/constants"
	"roomres/events"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"strconv"
	"sync"
	"time"

	. "github.com/ahmetb/go-linq"
	"github.com/go-errors/errors"
	uuid "github.com/satori/go.uuid"
)

const (
	GuestAdultCode string = "AD"
	GuestChildCode string = "CH"

	BOOKING_FAILED_WITH_RESTART_MESSAGE string = "Unfortunately we weren’t able to confirm your booking - please try another room."
)

func (m *ItineraryAction) ChargeItinerary(itineraryAgency *repository.Agency, itinerary *repository.Itinerary,
	itineraryRequest *repository.ItineraryRequest,
	userTransactionResponse *model.UserTransactionResponse) bool {

	preparedItineraryCode := utils.PrepareStatementText(itinerary.Code, strconv.Itoa(itinerary.Id))

	var chargeToken string = ""
	var err error = nil
	if itineraryRequest.PaymentIntentId != "" {
		//retrieve stripe payment intent
		chargeToken, err = m.PaymentAction.UpdatePaymentIndent(itineraryRequest.PaymentIntentId, preparedItineraryCode)
		if err != nil {
			m.Context.Log.LogEvent(utils.EventTypeError,
				fmt.Sprintf("Stripe Payment Indent Error Itinerary %d IndentId:%s", itinerary.Id, itineraryRequest.PaymentIntentId),
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			return false
		}
	} else {
		var paymentMethod *repository.PaymentMethod

		if itineraryRequest.PaymentMethodId > 0 {
			paymentMethod = m.PaymentAction.GetPaymentMethod(itineraryRequest.PaymentMethodId)
		} else {

			var err error
			paymentMethod, err = m.PaymentAction.CreatePaymentMethodWithStripe(itineraryRequest.AgencyId, itineraryRequest.Token)

			if err != nil {

				m.Context.Log.LogEvent(utils.EventTypeError,
					fmt.Sprintf("Stripe Payment Method Creation Error Itinerary %d token:%s", itinerary.Id, itineraryRequest.Token),
					fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
				)

				return false
			}

			if m.Context.Agency.AgencySettingsParams.SaveCC {
				m.PaymentAction.RegisterPaymentMethod(m.Context.User, paymentMethod)
			}
		}

		//statementDescription := m.GenerateStatementDescription("Room-Res.com", "ID", preparedItineraryCode)
		statementDescription, statementSuffix := utils.GenerateStatementDescriptionAndSuffix("Room-Res.com", "ID", preparedItineraryCode)

		chargeToken, err = m.PaymentAction.CreateCharge(
			itinerary.AgencyId,
			paymentMethod.ReferenceId,
			userTransactionResponse.ChargeAmount, //itinerary.TotalChargeAmount
			m.Context.Profile.GetVariableValueOrEmpty(repository.ProfileCurrencyEnum),
			false,
			statementDescription,
			statementSuffix,
			preparedItineraryCode)

		if err != nil {

			m.Context.Log.LogEvent(utils.EventTypeError,
				fmt.Sprintf("Stripe Payment Error Itinerary %d", itinerary.Id),
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			return false
		}
	}

	if itinerary.Status == repository.ItineraryStatusDepositTaken {
		itinerary.SecondaryPaymentRef = chargeToken
	} else {
		itinerary.PaymentRef = chargeToken
	}

	indexedBookings := userTransactionResponse.GetIndexedItems()

	if itinerary.Status != repository.ItineraryStatusDepositTaken {
		for _, booking := range itinerary.Bookings {

			booking.PaymentRef = utils2.GetPaymentReference(itineraryAgency, booking.ProviderId, chargeToken)
			booking.PaymentType = itineraryRequest.PaymentType
			booking.CcProvider = "stripe"
			//booking.PaidByPoints = userTransactionResponse.PointsAmount

			if item, ok := indexedBookings[booking.BookingId]; ok {

				booking.PaidByPoints = item.PointsAmount
			}

			m.BookingRepository.Save(booking)
		}

		for _, booking := range itinerary.TransferBookings {

			booking.PaymentRef = chargeToken
			booking.PaymentTypeBooking = itineraryRequest.PaymentType
			booking.CcProvider = "stripe"
			//booking.PaidByPoints = userTransactionResponse.PointsAmount

			if item, ok := indexedBookings[booking.Id]; ok {

				booking.PaidByPoints = item.PointsAmount
			}

			m.TransferBookingRepository.Save(booking)
		}

		for _, booking := range itinerary.AttractionBookings {

			booking.PaymentRef = chargeToken
			booking.PaymentType = itineraryRequest.PaymentType
			booking.CcProvider = "stripe"
			//booking.PaidByPoints = userTransactionResponse.PointsAmount

			if item, ok := indexedBookings[booking.BookingId]; ok {

				booking.PaidByPoints = item.PointsAmount
			}

			m.BookingRepository.Save(booking)
		}

		for _, booking := range itinerary.CarRentalBookings {

			booking.PaymentRef = chargeToken
			booking.PaymentType = itineraryRequest.PaymentType
			booking.CcProvider = "stripe"
			//booking.PaidByPoints = userTransactionResponse.PointsAmount

			if item, ok := indexedBookings[booking.BookingId]; ok {

				booking.PaidByPoints = item.PointsAmount
			}

			m.BookingRepository.Save(booking)
		}

		for _, booking := range itinerary.MultiTourBookings {

			booking.PaymentRef = chargeToken
			booking.PaymentType = itineraryRequest.PaymentType
			booking.CcProvider = "stripe"
			//booking.PaidByPoints = userTransactionResponse.PointsAmount

			if item, ok := indexedBookings[booking.BookingId]; ok {

				booking.PaidByPoints = item.PointsAmount
			}

			m.BookingRepository.Save(booking)
		}
	} else {
		for _, booking := range itinerary.MultiTourBookings {

			booking.SecondaryPaymentRef = chargeToken
			// booking.PaymentType = itineraryRequest.PaymentType
			// booking.CcProvider = "stripe"
			//booking.PaidByPoints = userTransactionResponse.PointsAmount

			if item, ok := indexedBookings[booking.BookingId]; ok {

				booking.PaidByPoints = booking.PaidByPoints + item.PointsAmount
			}

			m.BookingRepository.Save(booking)
		}
	}
	//itinerary.RequestedPaymentMethod = itineraryRequest.PaymentType
	m.SaveItinerary(itinerary)

	return true
}

func (m *ItineraryAction) ConfirmChargeItinerary(itineraryAgency *repository.Agency, itinerary *repository.Itinerary, itineraryRequest *repository.ItineraryRequest) {

	if itinerary.Status != repository.ItineraryStatusDepositTaken {
		_, err, chargedAmount := m.PaymentAction.Capture(itinerary.PaymentRef)
		if err != nil {
			m.Context.Log.LogEvent(utils.EventTypeError,
				fmt.Sprintf("Stripe Confirm Charge Error Itinerary %d", itinerary.Id),
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			return
		}

		m.AdjustItineraryBookingTotalPerPaymentIntentAmount(itinerary, itineraryRequest, chargedAmount)

		paidTime := time.Now()

		itinerary.PaidAt.Time = time.Now()
		itinerary.PaidAt.Valid = true

		for _, booking := range itinerary.Bookings {
			if booking.PaymentRef == itinerary.PaymentRef || utils2.IsCreditPayment(itineraryAgency, booking.ProviderId) {
				booking.PaymentStatus = repository.PaymentStatusSuccessed
			}
			booking.PaidAt.Time = paidTime
			booking.PaidAt.Valid = true

			m.BookingRepository.Save(booking)
		}

		for _, transfer := range itinerary.TransferBookings {

			transfer.PaidAt.Time = paidTime
			transfer.PaidAt.Valid = true

			m.TransferBookingRepository.Save(transfer)

			if transfer.PaymentRef == itinerary.PaymentRef {
				booking := m.BookingRepository.Get(transfer.Id)
				booking.PaymentStatus = repository.PaymentStatusSuccessed
				m.BookingRepository.Save(booking)
			}
		}

		for _, booking := range itinerary.AttractionBookings {
			if booking.PaymentRef == itinerary.PaymentRef {
				booking.PaymentStatus = repository.PaymentStatusSuccessed
			}

			booking.PaidAt.Time = paidTime
			booking.PaidAt.Valid = true

			m.BookingRepository.Save(booking)
		}

		for _, booking := range itinerary.CarRentalBookings {
			if booking.PaymentRef == itinerary.PaymentRef {
				booking.PaymentStatus = repository.PaymentStatusSuccessed
			}

			booking.PaidAt.Time = paidTime
			booking.PaidAt.Valid = true

			m.BookingRepository.Save(booking)
		}

		for _, booking := range itinerary.MultiTourBookings {
			if booking.PaymentRef == itinerary.PaymentRef {
				booking.PaymentStatus = repository.PaymentStatusSuccessed
			}

			booking.PaidAt.Time = paidTime
			booking.PaidAt.Valid = true

			m.BookingRepository.Save(booking)
		}
	} else {
		_, err, _ := m.PaymentAction.Capture(itinerary.SecondaryPaymentRef)
		if err != nil {
			m.Context.Log.LogEvent(utils.EventTypeError,
				fmt.Sprintf("Stripe Confirm Charge Error Itinerary %d", itinerary.Id),
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			return
		}

		paidTime := time.Now()

		itinerary.SecondaryPaidAt.Time = time.Now()
		itinerary.SecondaryPaidAt.Valid = true

		for _, booking := range itinerary.MultiTourBookings {
			if booking.SecondaryPaymentRef == itinerary.SecondaryPaymentRef {
				booking.PaymentStatus = repository.PaymentStatusSuccessed
			}

			booking.SecondaryPaidAt.Time = paidTime
			booking.SecondaryPaidAt.Valid = true

			m.BookingRepository.Save(booking)
		}
	}

	// itinerary.PaymentStatus = repository.PaymentStatusSuccessed
	m.SaveItinerary(itinerary)
}

func (m *ItineraryAction) ReleaseCharge(itinerary *repository.Itinerary, itineraryRequest *repository.ItineraryRequest) {

	m.PaymentAction.Release(itinerary.PaymentRef)
}

func (m *ItineraryAction) TestItinerary(itineraryId int) *model.ItineraryConfirmation {
	itinerary := m.LoadItinerary(itineraryId)

	itineraryConfirmation := m.GenerateItineraryConfirmation(false, false, false, itinerary)
	return itineraryConfirmation
}

func (m *ItineraryAction) PopulateProfileCurrency(booking *repository.Booking) *repository.Booking {
	booking.ProfileCurrency = repository.GetProfileCurrencyCode(booking.ProfileId)
	return booking
}

func (m *ItineraryAction) PopulateItineraryProfileCurrency(itinerary *repository.Itinerary) *repository.Itinerary {

	for _, booking := range itinerary.Bookings {
		m.PopulateProfileCurrency(booking)
	}

	for _, transferBooking := range itinerary.TransferBookings {
		transferBooking.ProfileCurrency = repository.GetProfileCurrencyCode(transferBooking.ProfileId)
	}

	for _, attractionBooking := range itinerary.AttractionBookings {
		attractionBooking.ProfileCurrency = repository.GetProfileCurrencyCode(attractionBooking.ProfileId)
	}

	for _, carrentalBooking := range itinerary.CarRentalBookings {
		carrentalBooking.ProfileCurrency = repository.GetProfileCurrencyCode(carrentalBooking.ProfileId)
	}

	for _, multitourBooking := range itinerary.MultiTourBookings {
		multitourBooking.ProfileCurrency = repository.GetProfileCurrencyCode(multitourBooking.ProfileId)
	}

	itinerary.ProfileCurrency = repository.GetProfileCurrencyCode(itinerary.ProfileId)

	return itinerary
}

func (m *ItineraryAction) LoadItinerary(itineraryId int) *repository.Itinerary {

	/*
		itinerary := m.BookingItineraryRepository.Get(itineraryId)

		itinerary.Bookings = m.BookingRepository.ListByItineraryId(itineraryId, []int{
			repository.BookingStatusItineraryDraft,
			repository.BookingStatusItineraryHold,
			repository.BookingStatusItineraryDraftExpired,
			repository.BookingStatusItineraryDraftUnavailable,
		})

		itinerary.TransferBookings = m.TransferBookingRepository.ListByItineraryId(
			itineraryId,
			[]int{
				repository.BookingStatusItineraryDraft,
				repository.BookingStatusItineraryHold,
				repository.BookingStatusItineraryDraftExpired,
				repository.BookingStatusItineraryDraftUnavailable,
			})

		return m.PopulateItineraryProfileCurrency(itinerary)

	*/

	return m.LoadItineraryByStatus(itineraryId, m.LoadItineraryStatuses())
}

func (m *ItineraryAction) LoadItineraryStatuses() []int {
	return []int{
		repository.BookingStatusItineraryDraft,
		repository.BookingStatusItineraryHold,
		repository.BookingStatusItineraryDeferred,
		repository.BookingStatusItineraryDraftExpired,
		repository.BookingStatusItineraryDraftUnavailable,
		repository.BookingStatusItineraryPreRequest,
		repository.BookingStatusItineraryTemplate,
		repository.BookingStatusItineraryTemplateDraft,
		repository.BookingStatusItineraryCustomerSelectedDates,
		repository.BookingStatusItineraryCustomerSubmitedSelection,
		repository.BookingStatusDepositTaken,
	}
}

func (m *ItineraryAction) LoadItineraryByStatus(itineraryId int, statuses []int) *repository.Itinerary {

	itinerary := m.BookingItineraryRepository.Get(itineraryId)

	itinerary.Bookings = m.BookingRepository.ListByItineraryId(itineraryId, statuses)
	itinerary.TransferBookings = m.TransferBookingRepository.ListByItineraryId(itineraryId, statuses)
	//itinerary.AttractionBookings = m.AttractionBookingRepository.ListByItineraryId(itineraryId, statuses)
	itinerary.AttractionBookings = m.BookingRepository.ListByItineraryIdProductAndStatus(
		itineraryId, []int{repository.ProductTypeIdAttraction}, statuses)
	itinerary.CarRentalBookings = m.BookingRepository.ListByItineraryIdProductAndStatus(
		itineraryId, []int{repository.ProductTypeIdCarRental}, statuses)
	itinerary.MultiTourBookings = m.BookingRepository.ListByItineraryIdProductAndStatus(
		itineraryId, []int{repository.ProductTypeIdMultiTour}, statuses)

	for _, transferBooking := range itinerary.TransferBookings {
		transferBooking.CancelPolicy = m.TransferBookingRepository.GenerateCancellationPolicyText(transferBooking.PickupOneway)
	}

	return m.PopulateItineraryProfileCurrency(itinerary)
}

func (m *ItineraryAction) LoadConfirmedItinerary(itineraryId int) *repository.Itinerary {

	itinerary := m.BookingItineraryRepository.Get(itineraryId)

	itinerary.Bookings = m.BookingRepository.ListByItineraryId(itineraryId, []int{
		repository.BookingStatusConfirmed,
		repository.BookingStatusDepositTaken,
		repository.BookingStatusItineraryDeferred,
	})

	itinerary.TransferBookings = m.TransferBookingRepository.ListByItineraryId(itineraryId, []int{
		repository.BookingStatusConfirmed,
		repository.BookingStatusDepositTaken,
		repository.BookingStatusItineraryDeferred,
	})

	itinerary.AttractionBookings = m.BookingRepository.ListByItineraryIdProductAndStatus(itineraryId,
		[]int{repository.ProductTypeIdAttraction},
		[]int{
			repository.BookingStatusConfirmed,
			repository.BookingStatusDepositTaken,
			repository.BookingStatusItineraryDeferred,
		},
	)

	itinerary.CarRentalBookings = m.BookingRepository.ListByItineraryIdProductAndStatus(itineraryId,
		[]int{repository.ProductTypeIdCarRental},
		[]int{
			repository.BookingStatusConfirmed,
			repository.BookingStatusDepositTaken,
			repository.BookingStatusItineraryDeferred,
		},
	)

	itinerary.MultiTourBookings = m.BookingRepository.ListByItineraryIdProductAndStatus(itineraryId,
		[]int{repository.ProductTypeIdMultiTour},
		[]int{
			repository.BookingStatusConfirmed,
			repository.BookingStatusItineraryDeferred,
			repository.BookingStatusDepositTaken,
		},
	)

	return m.PopulateItineraryProfileCurrency(itinerary)
}

type BookingResponse struct {
	Booking     *repository.Booking
	HbeResponse *models.BookingResponse
}

func (m *ItineraryAction) ProcessConfirmedBooking(bookingStatus int, booking *repository.Booking, hbeResponse *models.BookingResponse) {

	booking.Status = bookingStatus
	booking.ProviderBookingRef = hbeResponse.Booking.Ref
	booking.BookingDetails.ProviderBooking = hbeResponse.ProviderBooking
	booking.SupplierName = hbeResponse.Booking.SupplierName
	booking.SupplierRef = hbeResponse.Booking.SupplierReference

	if hbeResponse.Booking.Total > 0.0 {
		booking.ProviderTotal = hbeResponse.Booking.Total
	}

	if len(hbeResponse.Booking.Notes) > 0 {
		booking.BookingDetails.HotelNotes = m.GenerateBookingNotes(hbeResponse.Booking.Notes)
	}

	if len(hbeResponse.Booking.Rooms) > 0 {

		for i, hbeRoom := range hbeResponse.Booking.Rooms {

			if len(booking.BookingDetails.Rooms) > i {

				room := booking.BookingDetails.Rooms[i]

				room.BedType = hbeRoom.BedType
				room.RateCode = hbeRoom.RateCode
				room.ConfirmationRef, _ = strconv.ParseInt(hbeRoom.ConfirmationNumber, 10, 64)
			}
		}

	}

	if booking.HotelPhoneNumber == "" {

		bookingInfo := m.GetBookingInfo(booking)

		if bookingInfo != nil {
			booking.HotelPhoneNumber = bookingInfo.HotelPhoneNumber
		}
	}

	m.BookingRepository.Save(booking)
}

func (m *ItineraryAction) ProcessNotConfirmedBooking(bookingStatus int, booking *repository.Booking, requestedByUserId int) {
	booking.Status = bookingStatus
	m.BookingRepository.Save(booking)

	fmt.Printf("Nont Confirmed booking %d \n", booking.BookingId)

	/*
		m.EventAction.RaiseEvent(
			&events.BookingFailedEvent{
				BookingId:         booking.BookingId,
				RequestedByUserId: requestedByUserId,
			},
		)
	*/

	m.EventAction.RaiseEvent(
		&events.ItineraryFailureEvent{
			ItineraryId:       booking.ItineraryId,
			RequestedByUserId: requestedByUserId,

			ItineraryFailureType: events.ItineraryFailureTypeNewEnum,
		},
	)

}

func (m *ItineraryAction) PreConfirmItinerary(itineraryId int) *repository.Itinerary {

	itinerary := m.LoadItinerary(itineraryId)

	for _, booking := range itinerary.AttractionBookings {

		m.RefreshAttractionBooking(booking)
	}

	for _, booking := range itinerary.MultiTourBookings {

		m.RefreshMultiTourBooking(booking)
	}

	if len(itinerary.AttractionBookings) > 0 || len(itinerary.MultiTourBookings) > 0 {
		m.RecalculateItinerary(itinerary)
	}

	return itinerary
}

func (m *ItineraryAction) ConfirmItinerary(itineraryRequest *repository.ItineraryRequest) *model.ItineraryConfirmation {

	m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation ConfirmItinerary",
		fmt.Sprintf("Itinerary confirmation: %v \n", itineraryRequest),
	)

	//itinerary := m.LoadItinerary(itineraryRequest.ItineraryId)
	itinerary := m.PreConfirmItinerary(itineraryRequest.ItineraryId)

	itinerary.AgentBookingFee = itineraryRequest.AgentBookingFee

	if !m.CheckPoaCreditLimit(itinerary) {
		itineraryConfirmation := &model.ItineraryConfirmation{
			ItineraryCode: itinerary.Code,
			Bookings:      []*model.BookingConfirmation{},
		}
		itineraryConfirmation.Status = "Payment"
		itineraryConfirmation.ErrorMessage = "You won't be able to confirm this itinerary using Payment on Account because your agency reached the credit limit.  Please, pay the outstanding invoices to enable Payment on Account payment option or use a credit card payment. "
		return itineraryConfirmation
	}

	if len(itinerary.Bookings) == 1 && itinerary.Bookings[0].ProviderId == 23 {
		return m.ConfirmItineraryWithPayment(itineraryRequest, &repository.BookingRequest{
			ProviderId: 23,
			CCType:     itineraryRequest.CCType,
			CCNumber:   itineraryRequest.CCNumber,
			CCName:     itineraryRequest.CCName,
			CCExpMonth: itineraryRequest.CCExpMonth,
			CCExpYear:  itineraryRequest.CCExpYear,
			Cvv:        itineraryRequest.Cvv,
		})
	}

	// to force not to charge single itinerary non refundable hotel booking
	if itinerary.IsSingleNonRefundableHotelBooking() && !itineraryRequest.DoNotChargeFirstNonRefundable {
		itineraryRequest.DoNotChargeFirstNonRefundable = true

		m.Context.Log.LogEvent(utils.EventTypeInfo1, "itineraryRequest.DoNotChargeFirstNonRefundable set to TRUE",
			fmt.Sprintf("Itinerary Code: %s \n", itinerary.Code),
		)
	}

	//check if request is deposit
	if itinerary.DepositRequired != itineraryRequest.DepositRequired {

		itineraryConfirmation := &model.ItineraryConfirmation{
			ItineraryCode: itinerary.Code,
			Bookings:      []*model.BookingConfirmation{},
		}

		itineraryConfirmation.Status = "Payment"

		if itineraryRequest.DepositRequired {
			itineraryConfirmation.ErrorMessage = "Itinerary does not support deposit"
		} else {
			itineraryConfirmation.ErrorMessage = "Itinerary requires the deposit taken"
		}

		return itineraryConfirmation
	}

	itineraryAgency := m.AgencyRepository.Get(itinerary.AgencyId)

	From(itinerary.Bookings).Where(func(i interface{}) bool {

		return (i.(*repository.Booking).Status == repository.BookingStatusItineraryDraft || i.(*repository.Booking).Status == repository.BookingStatusItineraryCustomerSubmitedSelection)

	}).ToSlice(&itinerary.Bookings)

	// sort bookings - low price first
	From(itinerary.Bookings).OrderBy(func(booking interface{}) interface{} {
		return booking.(*repository.Booking).ProviderTotal
	}).ToSlice(&itinerary.Bookings)

	From(itinerary.TransferBookings).Where(func(i interface{}) bool {

		return i.(*repository.TransferBooking).Status == repository.BookingStatusItineraryDraft || i.(*repository.Booking).Status == repository.BookingStatusItineraryCustomerSubmitedSelection

	}).ToSlice(&itinerary.TransferBookings)

	From(itinerary.AttractionBookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusItineraryDraft || i.(*repository.Booking).Status == repository.BookingStatusItineraryCustomerSubmitedSelection

	}).ToSlice(&itinerary.AttractionBookings)

	From(itinerary.CarRentalBookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusItineraryDraft || i.(*repository.Booking).Status == repository.BookingStatusItineraryCustomerSubmitedSelection

	}).ToSlice(&itinerary.CarRentalBookings)

	From(itinerary.MultiTourBookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusItineraryDraft || i.(*repository.Booking).Status == repository.BookingStatusItineraryCustomerSubmitedSelection

	}).ToSlice(&itinerary.MultiTourBookings)

	if itinerary.Status != repository.ItineraryStatusCreated && itinerary.Status != repository.ItineraryStatusCustomerSubmitedSelection {

		itineraryConfirmation := &model.ItineraryConfirmation{
			ItineraryCode: itinerary.Code,
			Bookings:      []*model.BookingConfirmation{},
		}

		itineraryConfirmation.Status = "Payment"

		if itinerary.Status == repository.ItineraryStatusExpired {

			itineraryConfirmation.Status = "Unavailable"

			itineraryConfirmation.ErrorMessage = "Rooms selection is no longer available, please try to select another one."
		} else {
			itineraryConfirmation.ErrorMessage = "Itinerary not in Draft status, please refresh the page."
		}

		m.PaymentAction.SimplePaymentIntentRelease(itinerary.ProfileId, itineraryRequest.PaymentIntentId)

		return itineraryConfirmation
	}

	if len(itinerary.Bookings) == 0 && len(itinerary.TransferBookings) == 0 && len(itinerary.AttractionBookings) == 0 && len(itinerary.CarRentalBookings) == 0 && len(itinerary.MultiTourBookings) == 0 {

		itineraryConfirmation := &model.ItineraryConfirmation{
			ItineraryCode: itinerary.Code,
			Bookings:      []*model.BookingConfirmation{},
		}

		itineraryConfirmation.Status = "Payment"
		itineraryConfirmation.ErrorMessage = "Itinerary does not have bookings to confirm, please refresh the page."

		m.PaymentAction.SimplePaymentIntentRelease(itinerary.ProfileId, itineraryRequest.PaymentIntentId)

		return itineraryConfirmation
	}

	// refresh itinerary prior the booking to update pricing

	// trigger a feedback if pricing is changed or become unavailable

	userInfo := m.LoyaltyAction.GetUserLoyaltyInfo(&model.LoyaltyInfoRequest{
		UserId:   itineraryRequest.UserId,
		AgencyId: itineraryRequest.AgencyId,
	})

	if userInfo.LoyaltyPoints+10.0 < itineraryRequest.PointsToUse {

		itineraryConfirmation := &model.ItineraryConfirmation{
			ItineraryCode: itinerary.Code,
			Bookings:      []*model.BookingConfirmation{},
		}

		itineraryConfirmation.Status = "Payment"
		itineraryConfirmation.ErrorMessage = "There was a problem with processing your payment. Total Amount of Loyalty points is not sufficient."

		m.PaymentAction.SimplePaymentIntentRelease(itinerary.ProfileId, itineraryRequest.PaymentIntentId)

		return itineraryConfirmation
	}

	m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation itinerary",
		fmt.Sprintf("itinerary: %v \n", itinerary),
	)

	chargeTotal := itinerary.TotalChargeAmount
	if itineraryRequest.DepositRequired && !itineraryRequest.IsFullPayment {
		chargeTotal = itinerary.DepositTotal
	}

	userTransaction := m.UserTransactionAction.Charge(&model.UserTransactionRequest{
		AgencyId: itineraryRequest.AgencyId,
		UserId:   itineraryRequest.UserId,

		//ObjectType: repository.UserTransactionObjectTypeItinerary,
		//ObjectId:   itinerary.Id,

		TotalAmount: chargeTotal,
		PointsToUse: itineraryRequest.PointsToUse,

		Items: func() []*model.UserTransactionItem {

			items := []*model.UserTransactionItem{}

			for _, v := range itinerary.Bookings {

				items = append(items, &model.UserTransactionItem{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   v.BookingId,

					Amount: v.Total + m.CalculateChargeBookingAmount(itineraryRequest.AgentBookingFee, v.Total, chargeTotal),
				})

				m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation itinerary.Bookings",
					fmt.Sprintf("UserTransactionItem: %v \n", v),
				)
			}

			for _, v := range itinerary.TransferBookings {

				items = append(items, &model.UserTransactionItem{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   v.Id,

					Amount: v.TotalPrice + m.CalculateChargeBookingAmount(itineraryRequest.AgentBookingFee, v.TotalPrice, chargeTotal),
				})

				m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation itinerary.TransferBookings",
					fmt.Sprintf("UserTransactionItem: %v \n", v),
				)
			}

			for _, v := range itinerary.AttractionBookings {

				items = append(items, &model.UserTransactionItem{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   v.BookingId,

					Amount: v.Total + m.CalculateChargeBookingAmount(itineraryRequest.AgentBookingFee, v.Total, chargeTotal),
				})

				m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation itinerary.AttractionBookings",
					fmt.Sprintf("UserTransactionItem: %v \n", v),
				)
			}

			for _, v := range itinerary.CarRentalBookings {

				items = append(items, &model.UserTransactionItem{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   v.BookingId,

					Amount: v.Total + m.CalculateChargeBookingAmount(itineraryRequest.AgentBookingFee, v.Total, chargeTotal),
				})

				m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation itinerary.CarRentalBookings",
					fmt.Sprintf("UserTransactionItem: %v \n", v),
				)
			}

			for _, v := range itinerary.MultiTourBookings {
				items = append(items, &model.UserTransactionItem{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   v.BookingId,

					Amount: v.Total + m.CalculateChargeBookingAmount(itineraryRequest.AgentBookingFee, v.Total, chargeTotal),
				})

				m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation itinerary.MultiTourBookings",
					fmt.Sprintf("UserTransactionItem: %v \n", v),
				)
			}

			return items
		}(),
	})

	bookingFeeCommissionRr := float32(0.0)
	bookingFeeCommissonPayOut := float32(0.0)

	if itinerary.AgentBookingFee > 0 {
		bookingFeeCommissionRr = utils.MaxFloat32(constants.BOOKING_FEE_MIN, constants.BOOKING_FEE_SHARE*itinerary.AgentBookingFee)
		bookingFeeCommissonPayOut = itinerary.AgentBookingFee - bookingFeeCommissionRr
	}

	if userTransaction.ChargeAmount > 0.05 {
		for _, booking := range itinerary.Bookings {
			fmt.Printf("Booking Total %f Charge Total %f AgentBookingFee%f\n", booking.Total, chargeTotal, itinerary.AgentBookingFee)
			booking.CommissionPayout += m.CalculateChargeBookingAmount(bookingFeeCommissonPayOut, booking.Total, chargeTotal)
			booking.CommissionRr += m.CalculateChargeBookingAmount(bookingFeeCommissionRr, booking.Total, chargeTotal)
			booking.AgentBookingFee = m.CalculateChargeBookingAmount(itinerary.AgentBookingFee, booking.Total, chargeTotal)
			booking.Total += m.CalculateChargeBookingAmount(itinerary.AgentBookingFee, booking.Total, chargeTotal)
			fmt.Printf("Booking Total %f\n", booking.AgentBookingFee)
		}
		for _, booking := range itinerary.TransferBookings {
			booking.CommissionPayout += m.CalculateChargeBookingAmount(bookingFeeCommissonPayOut, booking.TotalPrice, chargeTotal)
			booking.CommissionCompany += m.CalculateChargeBookingAmount(bookingFeeCommissionRr, booking.TotalPrice, chargeTotal)
			booking.AgentBookingFee = m.CalculateChargeBookingAmount(itinerary.AgentBookingFee, booking.TotalPrice, chargeTotal)
			booking.TotalPrice += m.CalculateChargeBookingAmount(itinerary.AgentBookingFee, booking.TotalPrice, chargeTotal)
		}
		for _, booking := range itinerary.AttractionBookings {
			booking.CommissionPayout += m.CalculateChargeBookingAmount(bookingFeeCommissonPayOut, booking.Total, chargeTotal)
			booking.CommissionRr += m.CalculateChargeBookingAmount(bookingFeeCommissionRr, booking.Total, chargeTotal)
			booking.AgentBookingFee = m.CalculateChargeBookingAmount(itinerary.AgentBookingFee, booking.Total, chargeTotal)
			booking.Total += m.CalculateChargeBookingAmount(itinerary.AgentBookingFee, booking.Total, chargeTotal)
		}
		for _, booking := range itinerary.CarRentalBookings {
			booking.CommissionPayout += m.CalculateChargeBookingAmount(bookingFeeCommissonPayOut, booking.Total, chargeTotal)
			booking.CommissionRr += m.CalculateChargeBookingAmount(bookingFeeCommissionRr, booking.Total, chargeTotal)
			booking.AgentBookingFee = m.CalculateChargeBookingAmount(itinerary.AgentBookingFee, booking.Total, chargeTotal)
			booking.Total += m.CalculateChargeBookingAmount(itinerary.AgentBookingFee, booking.Total, chargeTotal)
		}
		for _, booking := range itinerary.MultiTourBookings {
			booking.CommissionPayout += m.CalculateChargeBookingAmount(bookingFeeCommissonPayOut, booking.Total, chargeTotal)
			booking.CommissionRr += m.CalculateChargeBookingAmount(bookingFeeCommissionRr, booking.Total, chargeTotal)
			booking.AgentBookingFee = m.CalculateChargeBookingAmount(itinerary.AgentBookingFee, booking.Total, chargeTotal)
			booking.Total += m.CalculateChargeBookingAmount(itinerary.AgentBookingFee, booking.Total, chargeTotal)
		}
		// pre charge itinerary
		if itineraryRequest.IsCC() {
			if !m.ChargeItinerary(itineraryAgency, itinerary, itineraryRequest, userTransaction) {

				itineraryConfirmation := &model.ItineraryConfirmation{
					ItineraryCode: itinerary.Code,
					Bookings:      []*model.BookingConfirmation{},
				}

				itineraryConfirmation.Status = "Payment"
				itineraryConfirmation.ErrorMessage = "There was a problem with processing your payment. Please try again, and contact us if the problem persists."

				m.PaymentAction.SimplePaymentIntentRelease(itinerary.ProfileId, itineraryRequest.PaymentIntentId)

				return itineraryConfirmation

			}
		} else if itineraryRequest.IsEnett() {

			for _, booking := range itinerary.Bookings {

				booking.PaymentType = itineraryRequest.PaymentType

				m.BookingRepository.Save(booking)
			}

			for _, booking := range itinerary.TransferBookings {

				booking.PaymentTypeBooking = itineraryRequest.PaymentType

				m.TransferBookingRepository.Save(booking)
			}

			for _, booking := range itinerary.AttractionBookings {

				booking.PaymentType = itineraryRequest.PaymentType

				m.BookingRepository.Save(booking)
			}

			for _, booking := range itinerary.CarRentalBookings {

				booking.PaymentType = itineraryRequest.PaymentType

				m.BookingRepository.Save(booking)
			}

			for _, booking := range itinerary.MultiTourBookings {

				booking.PaymentType = itineraryRequest.PaymentType

				m.BookingRepository.Save(booking)
			}
		} else if itineraryRequest.IsPayOnAccount() && itineraryAgency.SettingsCheckPaymentOnAccount() {

			for _, booking := range itinerary.Bookings {

				booking.PaymentType = itineraryRequest.PaymentType
				m.BookingRepository.Save(booking)
			}

			for _, booking := range itinerary.TransferBookings {

				booking.PaymentTypeBooking = itineraryRequest.PaymentType
				m.TransferBookingRepository.Save(booking)
			}

			for _, booking := range itinerary.AttractionBookings {

				booking.PaymentType = itineraryRequest.PaymentType
				m.BookingRepository.Save(booking)
			}

			for _, booking := range itinerary.CarRentalBookings {

				booking.PaymentType = itineraryRequest.PaymentType
				m.BookingRepository.Save(booking)
			}

			for _, booking := range itinerary.MultiTourBookings {

				booking.PaymentType = itineraryRequest.PaymentType
				m.BookingRepository.Save(booking)
			}
		} else {

			itineraryConfirmation := &model.ItineraryConfirmation{
				ItineraryCode: itinerary.Code,
				Bookings:      []*model.BookingConfirmation{},
			}

			itineraryConfirmation.Status = "Payment"
			itineraryConfirmation.ErrorMessage = "There was a problem with processing your payment. Please try again, and contact us if the problem persists."

			return itineraryConfirmation
		}
	}

	m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation userTransaction",
		fmt.Sprintf("userTransaction: %v \n", userTransaction),
	)

	var wg sync.WaitGroup
	refundableBookingResponses := []*BookingResponse{}

	for _, booking := range itinerary.Bookings {

		m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation A",
			fmt.Sprintf("Itinerary confirmation A: %s, %d, %s   \n", itinerary.Code, booking.BookingId, strconv.FormatBool(booking.IsNonRefundable())),
		)

		if (booking.Status != repository.BookingStatusItineraryDraft && booking.Status != repository.BookingStatusItineraryCustomerSubmitedSelection) || booking.IsNonRefundable() {
			continue
		}

		wg.Add(1)
		refundableBookingResponses = append(refundableBookingResponses, &BookingResponse{
			Booking:     booking,
			HbeResponse: nil,
		})

		index := len(refundableBookingResponses) - 1

		/*
			hbeBookingRequest := m.GenerateHbeBookingRequest(booking)

			if hbeBookingRequest == nil {
				continue
			}
		*/

		bookingLocal := booking

		go func() {

			//bookingLocal := booking

			defer func() {

				wg.Done()

				if err := recover(); err != nil {

					m.Context.Log.LogEvent(utils.EventTypeError,
						fmt.Sprintf("Booking HBE Request Error %d", bookingLocal.BookingId),
						fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
					)

					return
				}
			}()

			refreshErr, refreshBooking, infoText := m.RefreshBooking_PriceCheck(itineraryRequest, bookingLocal, bookingLocal.Status)

			if refreshErr != nil {

				m.Context.Log.LogEvent(utils.EventTypeError,
					fmt.Sprintf("Booking to Hold HBE Request Refresh Error %d", bookingLocal.BookingId),
					fmt.Sprintf("%s", refreshErr),
				)

				m.ProviderlogRepository.CreateLogRecord(
					bookingLocal.ProviderId,
					repository.ProviderLogType_PriceCheckFailedConfirmRequest,
					strconv.Itoa(bookingLocal.BookingId),
					refreshErr.Error())

				refundableBookingResponses[index].HbeResponse = &models.BookingResponse{
					BookingStatus: models.BookingStatusFailedRestartEnum,
				}

				return
			} else if infoText != "" {

				m.ProviderlogRepository.CreateLogRecord(
					bookingLocal.ProviderId,
					repository.ProviderLogType_PriceCheckFailedConfirmRequest,
					strconv.Itoa(bookingLocal.BookingId),
					infoText)
			}

			hbeBookingRequest := m.GenerateHbeBookingRequest(refreshBooking)

			if hbeBookingRequest == nil {

				m.Context.Log.LogEvent(utils.EventTypeError,
					fmt.Sprintf("Booking to Confirm HBE Request EMPTY Request Error %d", bookingLocal.BookingId),
					"",
				)

				refundableBookingResponses[index].HbeResponse = &models.BookingResponse{
					BookingStatus: models.BookingStatusFailedRestartEnum,
				}

				return
			}

			if booking.ProviderId == 23 {
				//add credit card information
				hbeBookingRequest.CreditCardInfo, _ = m.CryptAction.EncryptCreditCardInfo(&models.CreditCardInfo{
					CardType:   itineraryRequest.CCType,
					Number:     itineraryRequest.CCNumber,
					ExpiryDate: itineraryRequest.CCExpMonth + "/" + itineraryRequest.CCExpYear,
					Cvc:        itineraryRequest.Cvv,
					HolderName: itineraryRequest.CCName,
				})

				//update itinerary payment_detail part
				//strPayment, _ := json.Marshal(hbeBookingRequest.CreditCardInfo)
				//itinerary.PaymentDetails = string(strPayment)

				/*
					itinerary.PaymentDetails, _ = m.EncodePayment(hbeBookingRequest.CreditCardInfo)
					m.BookingItineraryRepository.Save(itinerary)
				*/
			}

			refundableBookingResponses[index].HbeResponse = m.HbeClient.SendBookingRequest(hbeBookingRequest)
		}()
	}

	var (
		allTransfersConfirmed bool = false
	)

	var transferBookingConfirmations []*model.TransferBookingConfirmation

	m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation T:",
		fmt.Sprintf("Itinerary confirmation T: %s   \n", itinerary.Code),
	)

	bookingConfirmationStatus := repository.BookingStatusConfirmed
	if itineraryRequest.DepositRequired && !itineraryRequest.IsFullPayment {
		bookingConfirmationStatus = repository.BookingStatusDepositTaken
	}
	transferBookingConfirmations, allTransfersConfirmed = m.BookTransfers(itinerary, bookingConfirmationStatus)

	firstTransferConfirmed := false

	//if !allTransfersConfirmed {

	for _, v := range transferBookingConfirmations {

		m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation T1:",
			fmt.Sprintf("Itinerary confirmation T1: %s  %s %s \n", itinerary.Code, strconv.FormatBool(v.Confirmed), strconv.FormatBool(v.Failed)),
		)

		if v.Failed {

			v.Booking.Status = repository.BookingStatusNew

			m.TransferBookingRepository.Save(v.Booking)

			// send email
			m.EventAction.RaiseEvent(
				&events.ItineraryFailureEvent{
					ItineraryId:       itinerary.Id,
					RequestedByUserId: itinerary.UserId,

					ItineraryFailureType: events.ItineraryFailureTypeNewEnum,
				},
			)
		}

		if v.Confirmed {
			firstTransferConfirmed = true
		}
	}
	//}

	var (
		attractionConfirmations   []*model.AttractionBookingConfirmation
		allAttractionsConfirmed   = false
		firstAttractionsConfirmed = false
	)

	attractionConfirmations, allAttractionsConfirmed = m.BookAttractions(itinerary, bookingConfirmationStatus)

	for _, v := range attractionConfirmations {

		m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation T1:",
			fmt.Sprintf("Itinerary attraction confirmation T1: %s  %s %s \n", itinerary.Code, strconv.FormatBool(v.Confirmed), strconv.FormatBool(v.Failed)),
		)

		if v.Failed {

			v.Booking.Booking.Status = repository.BookingStatusNew

			m.BookingRepository.Save(v.Booking.Booking)

			// send email
			m.EventAction.RaiseEvent(
				&events.ItineraryFailureEvent{
					ItineraryId:       itinerary.Id,
					RequestedByUserId: itinerary.UserId,

					ItineraryFailureType: events.ItineraryFailureTypeNewEnum,
				},
			)
		}

		if v.Confirmed {
			firstAttractionsConfirmed = true
		}
	}

	var (
		carRentalConfirmations  []*model.CarRentalBookingConfirmation
		allCarRentalConfirmed   = false
		firstCarRentalConfirmed = false
	)

	carRentalConfirmations, allCarRentalConfirmed = m.BookCarRentals(itinerary, bookingConfirmationStatus)

	for _, v := range carRentalConfirmations {

		m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation T1:",
			fmt.Sprintf("Itinerary carrental confirmation T1: %s  %s %s \n", itinerary.Code, strconv.FormatBool(v.Confirmed), strconv.FormatBool(v.Failed)),
		)

		if v.Failed {

			v.Booking.Booking.Status = repository.BookingStatusNew

			m.BookingRepository.Save(v.Booking.Booking)

			// send email
			m.EventAction.RaiseEvent(
				&events.ItineraryFailureEvent{
					ItineraryId:       itinerary.Id,
					RequestedByUserId: itinerary.UserId,

					ItineraryFailureType: events.ItineraryFailureTypeNewEnum,
				},
			)
		}

		if v.Confirmed {
			firstCarRentalConfirmed = true
		}
	}

	var (
		multitourConfirmations   []*model.MultiTourBookingConfirmation
		allMultiToursConfirmed   = false
		firstMultiToursConfirmed = false
	)

	multitourConfirmations, allMultiToursConfirmed = m.BookMultiTours(itinerary, bookingConfirmationStatus)

	for _, v := range multitourConfirmations {

		m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation T1:",
			fmt.Sprintf("Itinerary multitour confirmation T1: %s  %s %s \n", itinerary.Code, strconv.FormatBool(v.Confirmed), strconv.FormatBool(v.Failed)),
		)

		if v.Failed {

			v.Booking.Booking.Status = repository.BookingStatusNew

			m.BookingRepository.Save(v.Booking.Booking)

			// send email
			m.EventAction.RaiseEvent(
				&events.ItineraryFailureEvent{
					ItineraryId:       itinerary.Id,
					RequestedByUserId: itinerary.UserId,

					ItineraryFailureType: events.ItineraryFailureTypeNewEnum,
				},
			)
		}

		if v.Confirmed {
			firstMultiToursConfirmed = true
		}
	}

	wg.Wait()

	failedFromSupplierCount := 0
	for _, response := range refundableBookingResponses {
		if response.HbeResponse != nil && response.HbeResponse.BookingStatus == models.BookingStatusFailedRestartEnum {
			failedFromSupplierCount++
		}
	}

	allBookingCount := len(itinerary.Bookings) + len(itinerary.TransferBookings) + len(itinerary.AttractionBookings) + len(itinerary.CarRentalBookings) + len(itinerary.MultiTourBookings)

	if failedFromSupplierCount == allBookingCount {
		itineraryConfirmation := &model.ItineraryConfirmation{
			Id:            itinerary.Id,
			ItineraryCode: itinerary.Code,
			Bookings:      []*model.BookingConfirmation{},
			SystemStatus:  itinerary.Status,
		}

		itineraryConfirmation.Status = "Pending"
		itineraryConfirmation.ErrorMessage = BOOKING_FAILED_WITH_RESTART_MESSAGE

		m.PaymentAction.SimplePaymentIntentRelease(itinerary.ProfileId, itineraryRequest.PaymentIntentId)

		return itineraryConfirmation
	}

	allConfirmed := true
	firstConfirmed := false

	for _, response := range refundableBookingResponses {

		if response.HbeResponse != nil && response.HbeResponse.BookingStatus == models.BookingStatusConfirmedEnum {

			m.ProcessConfirmedBooking(bookingConfirmationStatus, response.Booking, response.HbeResponse)

			firstConfirmed = true
			continue

		} else {

			allConfirmed = false

			m.ProcessNotConfirmedBooking(repository.BookingStatusNew, response.Booking, itineraryRequest.UserId)

			continue
		}
	}

	if !firstConfirmed && len(refundableBookingResponses) == 0 && !itineraryRequest.DoNotChargeFirstNonRefundable {
		firstConfirmed = true
	}

	if len(refundableBookingResponses) == 0 &&
		((!firstTransferConfirmed && len(transferBookingConfirmations) > 0) ||
			(!firstAttractionsConfirmed && len(attractionConfirmations) > 0) ||
			(!firstMultiToursConfirmed && len(multitourConfirmations) > 0) ||
			(!firstCarRentalConfirmed && len(carRentalConfirmations) > 0)) {

		firstConfirmed = false
	}

	if firstTransferConfirmed || firstAttractionsConfirmed || firstCarRentalConfirmed || firstMultiToursConfirmed {
		firstConfirmed = true
	}

	allConfirmed = allConfirmed && allTransfersConfirmed && allAttractionsConfirmed && allCarRentalConfirmed && allMultiToursConfirmed

	m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation B:",
		fmt.Sprintf("Itinerary confirmation B: %s, %d, %s, %s, %s, %s, %s   \n",
			itinerary.Code,
			len(refundableBookingResponses),
			strconv.FormatBool(firstConfirmed),
			strconv.FormatBool(firstTransferConfirmed),
			strconv.FormatBool(firstAttractionsConfirmed),
			strconv.FormatBool(firstCarRentalConfirmed),
			strconv.FormatBool(firstMultiToursConfirmed)),
	)

	var chargeTransaction = func() {

		if userTransaction.ChargeAmount > 0.05 {
			if itineraryRequest.IsCC() {
				m.ConfirmChargeItinerary(itineraryAgency, itinerary, itineraryRequest)
			} else {

				if itineraryRequest.IsEnett() && itineraryRequest.AcceptedEnett() {

					agencySettings := m.AgencyRepository.GetSettings(itinerary.AgencyId)

					customerName := "tbd"
					departureDate := utils.GetCurrentLocalCompanyTime().Format(utils.LayoutYYYYMMDD)

					if len(itinerary.Bookings) > 0 {

						firstBooking := itinerary.Bookings[0]

						customerName = firstBooking.CustomerName
						departureDate = firstBooking.CheckIn.Format(utils.LayoutYYYYMMDD)
					} else if len(itinerary.TransferBookings) > 0 {

						firstTransferBooking := itinerary.TransferBookings[0]

						customerName = fmt.Sprintf("%s %s", firstTransferBooking.Firstname, firstTransferBooking.Lastname)
						departureDate = firstTransferBooking.PickupOneway.Format(utils.LayoutYYYYMMDD)
					} else if len(itinerary.AttractionBookings) > 0 {

						firstBooking := itinerary.AttractionBookings[0]

						customerName = firstBooking.CustomerName
						departureDate = firstBooking.CheckIn.Format(utils.LayoutYYYYMMDD)
					} else if len(itinerary.CarRentalBookings) > 0 {

						firstBooking := itinerary.CarRentalBookings[0]

						customerName = firstBooking.CustomerName
						departureDate = firstBooking.CheckIn.Format(utils.LayoutYYYYMMDD)
					} else if len(itinerary.MultiTourBookings) > 0 {

						firstBooking := itinerary.MultiTourBookings[0]

						customerName = firstBooking.CustomerName
						departureDate = firstBooking.CheckIn.Format(utils.LayoutYYYYMMDD)
					}

					preparedItineraryCode := utils.PrepareStatementText(itinerary.Code, strconv.Itoa(itinerary.Id))

					/// charge ennet
					response := m.PaymentAction.EnettProcessDebitRequest(&utils.EnettDebitRequest{
						TransId:       strconv.Itoa(itinerary.Id),
						PrimaryRef:    preparedItineraryCode,
						SecondaryRef:  preparedItineraryCode,
						PassengerName: customerName,
						DepartureDate: departureDate,
						Notes:         "",
						Amount:        userTransaction.ChargeAmount, //itinerary.TotalChargeAmount,
						Currency:      itinerary.ProfileCurrency,    //"AUD",
						PaymentDate:   time.Now().Format(utils.LayoutYYYYMMDD),
						AgentId:       agencySettings.EnettEcn,
						Payer:         agencySettings.EnettEcn,
					})

					if response.Successful {

						paidTime := time.Now()

						itinerary.PaymentRef = response.TransactionId

						itinerary.PaidAt.Time = time.Now()
						itinerary.PaidAt.Valid = true

						for _, booking := range itinerary.Bookings {

							booking.PaymentRef = response.TransactionId

							booking.PaidAt.Time = paidTime
							booking.PaidAt.Valid = true

							m.BookingRepository.Save(booking)
						}

						for _, booking := range itinerary.TransferBookings {

							booking.PaymentRef = response.TransactionId

							booking.PaidAt.Time = paidTime
							booking.PaidAt.Valid = true

							m.TransferBookingRepository.Save(booking)
						}

						for _, booking := range itinerary.AttractionBookings {

							booking.PaymentRef = response.TransactionId

							booking.PaidAt.Time = paidTime
							booking.PaidAt.Valid = true

							m.BookingRepository.Save(booking)
						}

						for _, booking := range itinerary.CarRentalBookings {

							booking.PaymentRef = response.TransactionId

							booking.PaidAt.Time = paidTime
							booking.PaidAt.Valid = true

							m.BookingRepository.Save(booking)
						}

						for _, booking := range itinerary.MultiTourBookings {

							booking.PaymentRef = response.TransactionId

							booking.PaidAt.Time = paidTime
							booking.PaidAt.Valid = true

							m.BookingRepository.Save(booking)
						}

						m.SaveItinerary(itinerary)
					}
				}

				if itineraryRequest.IsPayOnAccount() {
					m.SaveRefInfo(itinerary, utils.GeneratePOAPaymentReference(itinerary.Id))
				}
			}
		} else {

			m.LoyaltyFinalizeChargeFullAmount(itineraryAgency, itinerary, userTransaction)
		}
	}

	if firstConfirmed {

		chargeTransaction()
	}

	// process non refundable bookings
	if allConfirmed {

		firstNonRefundableBooking := true
		for _, booking := range itinerary.Bookings {

			if (booking.Status != repository.BookingStatusItineraryDraft && booking.Status != repository.BookingStatusItineraryCustomerSubmitedSelection) || !booking.IsNonRefundable() {
				continue
			}

			hbeBookingRequest := m.GenerateHbeBookingRequest(booking)

			var hbeResponse *models.BookingResponse

			if hbeBookingRequest != nil {

				func() {

					defer func() {

						if err := recover(); err != nil {

							m.Context.Log.LogEvent(utils.EventTypeError,
								fmt.Sprintf("Booking HBE Request Error %d", booking.BookingId),
								fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
							)

							return
						}

					}()

					if booking.ProviderId == 23 {
						//add credit card information
						hbeBookingRequest.CreditCardInfo, _ = m.CryptAction.EncryptCreditCardInfo(&models.CreditCardInfo{
							CardType:   itineraryRequest.CCType,
							Number:     itineraryRequest.CCNumber,
							ExpiryDate: itineraryRequest.CCExpMonth + "/" + itineraryRequest.CCExpYear,
							Cvc:        itineraryRequest.Cvv,
							HolderName: itineraryRequest.CCName,
						})

						//update itinerary payment_detail part
						//strPayment, _ := json.Marshal(hbeBookingRequest.CreditCardInfo)
						//itinerary.PaymentDetails = string(strPayment)

						/*
							itinerary.PaymentDetails, _ = m.EncodePayment(hbeBookingRequest.CreditCardInfo)

							m.BookingItineraryRepository.Save(itinerary)

						*/
					}

					hbeResponse = m.HbeClient.SendBookingRequest(hbeBookingRequest)
				}()
			}

			if hbeResponse == nil || hbeResponse.BookingStatus != models.BookingStatusConfirmedEnum {
				allConfirmed = false

				if !firstConfirmed {

					if firstNonRefundableBooking && hbeResponse != nil && hbeResponse.BookingStatus == models.BookingStatusFailedRestartEnum {
						if len(refundableBookingResponses) == 0 && len(itinerary.TransferBookings) == 0 && len(itinerary.MultiTourBookings) == 0 && len(itinerary.AttractionBookings) == 0 && len(itinerary.CarRentalBookings) == 0 {
							itineraryConfirmation := &model.ItineraryConfirmation{
								Id:            itinerary.Id,
								ItineraryCode: itinerary.Code,
								Bookings:      []*model.BookingConfirmation{},
								SystemStatus:  itinerary.Status,
							}

							itineraryConfirmation.Status = "Pending"
							itineraryConfirmation.ErrorMessage = BOOKING_FAILED_WITH_RESTART_MESSAGE

							m.PaymentAction.SimplePaymentIntentRelease(itinerary.ProfileId, itineraryRequest.PaymentIntentId)

							return itineraryConfirmation
						}
					}

				}

				m.ProcessNotConfirmedBooking(repository.BookingStatusNew, booking, itineraryRequest.UserId)
			} else {
				m.ProcessConfirmedBooking(bookingConfirmationStatus, booking, hbeResponse)
			}

			firstNonRefundableBooking = false
		}

		if itineraryRequest.DoNotChargeFirstNonRefundable && !firstConfirmed && allConfirmed {

			chargeTransaction()
		}
	}

	// confirm itinerary charge
	if allConfirmed {

		for _, item := range userTransaction.Items {

			if item.PointsAmount > 0 {

				m.BookingRepository.UpdatePaidByPoints(item.BookingId, item.PointsAmount)
			}
		}

		for _, booking := range itinerary.Bookings {

			m.BookingAction.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{booking.BookingId}})

			m.EventAction.RaiseEvent(
				&events.BookingConfirmationEvent{
					BookingId:         booking.BookingId,
					RequestedByUserId: itineraryRequest.UserId,
				},
			)

			if booking.ProviderId == models.DirectSupplier {
				m.EmailAction.SendEmailToArrivia(booking.BookingId)
			}
		}

		for _, transferBooking := range itinerary.TransferBookings {

			m.BookingAction.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{transferBooking.Id}})

			m.EventAction.RaiseEvent(
				&events.TransferBookingConfirmationEvent{
					TransferBookingId: transferBooking.Id,
					RequestedByUserId: itineraryRequest.UserId,
				},
			)
		}

		for _, booking := range itinerary.AttractionBookings {

			m.BookingAction.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{booking.BookingId}})

			m.EventAction.RaiseEvent(
				&events.AttractionBookingConfirmationEvent{
					AttractionBookingId: booking.BookingId,
					RequestedByUserId:   itineraryRequest.UserId,
				},
			)
		}

		for _, booking := range itinerary.CarRentalBookings {

			m.BookingAction.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{booking.BookingId}})

			m.EventAction.RaiseEvent(
				&events.CarRentalBookingConfirmationEvent{
					CarRentalBookingId: booking.BookingId,
					RequestedByUserId:  itineraryRequest.UserId,
				},
			)
		}

		for _, booking := range itinerary.MultiTourBookings {

			m.BookingAction.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{booking.BookingId}})

			m.EventAction.RaiseEvent(
				&events.MultiTourBookingConfirmationEvent{
					MultiTourBookingId: booking.BookingId,
					RequestedByUserId:  itineraryRequest.UserId,
				},
			)
		}
	} else {

		if !firstConfirmed && itineraryRequest.IsCC() {

			m.ReleaseCharge(itinerary, itineraryRequest)
		}
	}
	itinerary.TotalChargeAmount += itinerary.AgentBookingFee
	if allConfirmed {

		if itineraryRequest.DepositRequired && !itineraryRequest.IsFullPayment {
			itinerary.Status = repository.ItineraryStatusDepositTaken
		} else {
			itinerary.Status = repository.ItineraryStatusConfirmed
		}
		fmt.Printf("itinerary.AgentBookingFee%.2f\n", itinerary.AgentBookingFee)
		itinerary.AgentBookingFee = itineraryRequest.AgentBookingFee
		m.BookingItineraryRepository.Save(itinerary)

		m.UserTransactionAction.ActivateTransactions(userTransaction)

		/*
			for _, item := range userTransaction.Items {

				if item.PointsAmount > 0 {

					m.BookingRepository.UpdatePaidByPoints(item.BookingId, item.PointsAmount)
				}
			}
		*/

		//for _, booking := range itinerary.Bookings {
		//	m.BookingAction.PreserveBookingLoyaltyScope(&model.BookingScopeRequest{BookingIds: []int{booking.BookingId}})
		//}

	} else {
		itinerary.AgentBookingFee = itineraryRequest.AgentBookingFee
		itinerary.Status = repository.ItineraryStatusNew
		m.BookingItineraryRepository.Save(itinerary)
	}

	itinerary = m.LoadConfirmedItinerary(itinerary.Id)
	itineraryConfirmation := m.GenerateItineraryConfirmation(false, false, false, itinerary)

	if allConfirmed {

		if itineraryAgency.SettingsCheckGdsIntegration() {
			m.TroovoAction.SendItinerary(itinerary)
		}
	}

	return itineraryConfirmation
}

func (m *ItineraryAction) SaveRefInfo(itinerary *repository.Itinerary, paymentRef string) {
	// if response.Successful {

	paidTime := time.Now()

	itinerary.PaymentRef = paymentRef

	itinerary.PaidAt.Time = time.Now()
	itinerary.PaidAt.Valid = true

	for _, booking := range itinerary.Bookings {

		booking.PaymentRef = paymentRef

		booking.PaidAt.Time = paidTime
		booking.PaidAt.Valid = true

		m.BookingRepository.Save(booking)
	}

	for _, booking := range itinerary.TransferBookings {

		booking.PaymentRef = paymentRef

		booking.PaidAt.Time = paidTime
		booking.PaidAt.Valid = true

		m.TransferBookingRepository.Save(booking)
	}

	for _, booking := range itinerary.AttractionBookings {

		booking.PaymentRef = paymentRef

		booking.PaidAt.Time = paidTime
		booking.PaidAt.Valid = true

		m.BookingRepository.Save(booking)
	}

	for _, booking := range itinerary.CarRentalBookings {

		booking.PaymentRef = paymentRef

		booking.PaidAt.Time = paidTime
		booking.PaidAt.Valid = true

		m.BookingRepository.Save(booking)
	}

	m.SaveItinerary(itinerary)
	// }
}

func (m *ItineraryAction) GenerateHbeBookingRequest(booking *repository.Booking) *models.BookingRequest {

	//hotelMappings := m.HotelMappingRepository.ListHotelMappingByProviderAndEanHotelId(GetProviderIdForMapping(booking.ProviderId), booking.HotelId)
	hotelMappings := m.HotelMappingRepository.ListHotelMappingByProviderAndEanHotelId_EnabledOnly(utils2.GetProviderIdForMapping(booking.ProviderId), booking.HotelId)

	if len(hotelMappings) == 0 {
		return nil
	}

	bookingRequest := &models.BookingRequest{Customer: &models.Customer{}}

	bookingRequest.InternalRef = fmt.Sprintf("%d", booking.BookingId)

	bookingRequest.AgencyId = booking.AgencyId
	bookingRequest.ProviderId = booking.ProviderId
	bookingRequest.IpAddress = "172.0.0.1"
	bookingRequest.SessionId = fmt.Sprintf("%s", uuid.Must(uuid.NewV4())) //"uhuhuiwhfiuwhef"
	bookingRequest.UserAgent = "afwefegergegergerg"

	bookingRequest.CheckIn = booking.CheckIn.Format(utils.LayoutYYYYMMDD)
	bookingRequest.CheckOut = booking.CheckOut.Format(utils.LayoutYYYYMMDD)

	bookingRequest.Customer.FirstName = booking.BookingDetails.Firstname
	bookingRequest.Customer.LastName = booking.BookingDetails.Lastname
	bookingRequest.Customer.Title = booking.BookingDetails.Title
	bookingRequest.Customer.Email = "bookings@room-res.com" //"support@room-res.com"
	bookingRequest.Customer.PhoneNumber = "180000000"       // roomres phone number
	bookingRequest.Customer.PhoneAreaCode = "61"
	bookingRequest.Customer.PhoneCountryCode = "AU"

	bookingRequest.Total = booking.ProviderTotal
	bookingRequest.CancellationDeadline = booking.BookingDetails.CancellationDeadline

	bookingRequest.Hotel = &models.BookingHotel{}
	bookingRequest.Hotel.HotelId = hotelMappings[0].SupplierId

	for i, room := range booking.BookingDetails.Rooms {

		hbeBookingRoom := &models.BookingRoom{}
		bookingRequest.Hotel.Rooms = append(bookingRequest.Hotel.Rooms, hbeBookingRoom)

		hbeBookingRoom.Ref = booking.BookingDetails.RoomRateCode
		hbeBookingRoom.SpecialRequest = booking.SpecialRequest //booking.BookingDetails.SpecialRequest
		hbeBookingRoom.Count = 1
		hbeBookingRoom.Adults = 0
		hbeBookingRoom.Children = 0

		if room.BedTypeId > 0 {
			hbeBookingRoom.BedTypeId = strconv.Itoa(room.BedTypeId)
		} else {
			hbeBookingRoom.BedTypeId = room.BedTypeId2
		}

		for j, guest := range room.Guests {

			hbeGuest := &models.Guest{}

			hbeGuest.Age = guest.Age
			hbeGuest.FirstName = guest.FirstName
			hbeGuest.LastName = guest.LastName
			hbeGuest.CountryOfNationality = guest.CountryNationalityCode
			hbeGuest.CountryOfPassport = guest.CountryResidenceCode
			hbeGuest.Primary = (i == 0 && j == 0)
			hbeGuest.Title = guest.Title

			if guest.Type == GuestChildCode {
				hbeBookingRoom.Children++
				hbeGuest.IsAdult = false
			} else {
				hbeBookingRoom.Adults++
				hbeGuest.IsAdult = true
			}

			//if hbeGuest.FirstName != "" && hbeGuest.LastName != "" {
			hbeBookingRoom.Guests = append(hbeBookingRoom.Guests, hbeGuest)
			//}
		}
	}

	return bookingRequest
}
func (m *ItineraryAction) CalculateChargeBookingAmount(AgentBookingFee float32, bookingPrice float32, totalBookingPrice float32) float32 {

	// to reduce machine calculation errors
	if AgentBookingFee == 0.0 {
		return 0
	}

	chargeAmount := AgentBookingFee * (bookingPrice / totalBookingPrice)
	fmt.Printf("AgentBookingFee %.2f, BookingPrice %.2f TotalBookingPrice %.2f\n", AgentBookingFee, bookingPrice, totalBookingPrice)
	return chargeAmount
}

/*
public function getIsAuNonGstAttribute()
{
	return ($this->provider && $this->provider->id != 1 && $this->provider->id != 5 && $this->hotel && (!(bool)$this->provider->au_gst || $this->hotel->Country != 'AU'));
}


&model.BookingConfirmation{

	HotelName:    "Test HOtel 1",
	HotelAddress: "Test HOtel Address 1",
	BookingId:    1,
},

*/

/*
$numInfants = 0;

// To get the most competitive pricing, we need to include Adults first, then children in descending age order
$guests = $children = [];
foreach($room->getGuests() as $j => $guest) {
  switch($guest->type) {
    case BookingRoomGuest::TYPE_CHILD:
        $children[] = $guest;
        $genericRoom['Children'] = $genericRoom['Children'] + 1;
      break;
    default:
      $guests[] = $guest;
      $genericRoom['Adults'] = $genericRoom['Adults'] + 1;
  }

  if ($guest->firstname != "" && $guest->lastname != "") {

      $genericGuest = [];

      $genericGuest['Primary'] = $i == 0 && $j == 0;
      $genericGuest['FirstName'] = $guest->firstname;
      $genericGuest['LastName'] = $guest->lastname;
      $genericGuest['CountryOfPassport'] = $guest->country_residence_code;

      $genericRoom['Guests'][] = $genericGuest;
  }
}


*/
