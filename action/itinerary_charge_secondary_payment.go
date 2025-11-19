package action

import (
	"fmt"
	"roomres/action/deferred"
	"roomres/events"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"strconv"
	"time"

	. "github.com/ahmetb/go-linq"
)

func (m *ItineraryAction) ChargeSecondaryPayment(itineraryRequest *repository.ItineraryRequest) *model.ItineraryConfirmation {

	m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation ConfirmItinerary",
		fmt.Sprintf("Itinerary confirmation: %v \n", itineraryRequest),
	)

	itinerary := m.LoadItinerary(itineraryRequest.ItineraryId)

	if itinerary.Status != repository.ItineraryStatusDepositTaken {

		itineraryConfirmation := &model.ItineraryConfirmation{
			ItineraryCode: itinerary.Code,
			Bookings:      []*model.BookingConfirmation{},
		}

		itineraryConfirmation.Status = "Payment"

		itineraryConfirmation.ErrorMessage = "Itinerary not in Deposit Taken status, please refresh the page."

		return itineraryConfirmation
	}

	itineraryAgency := m.AgencyRepository.Get(itinerary.AgencyId)

	From(itinerary.Bookings).Where(func(i interface{}) bool {

		return (i.(*repository.Booking).Status == repository.BookingStatusDepositTaken)

	}).ToSlice(&itinerary.Bookings)

	From(itinerary.TransferBookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusDepositTaken

	}).ToSlice(&itinerary.TransferBookings)

	From(itinerary.AttractionBookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusDepositTaken

	}).ToSlice(&itinerary.AttractionBookings)

	From(itinerary.CarRentalBookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusDepositTaken

	}).ToSlice(&itinerary.CarRentalBookings)

	From(itinerary.MultiTourBookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusDepositTaken

	}).ToSlice(&itinerary.MultiTourBookings)

	if len(itinerary.MultiTourBookings) == 0 {

		itineraryConfirmation := &model.ItineraryConfirmation{
			ItineraryCode: itinerary.Code,
			Bookings:      []*model.BookingConfirmation{},
		}

		itineraryConfirmation.Status = "Payment"
		itineraryConfirmation.ErrorMessage = "Itinerary does not have bookings to confirm, please refresh the page."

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

		return itineraryConfirmation
	}

	m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation itinerary",
		fmt.Sprintf("itinerary: %v \n", itinerary),
	)

	chargeTotal := itinerary.TotalChargeAmount - itinerary.DepositTotal

	userTransaction := m.UserTransactionAction.Charge(&model.UserTransactionRequest{
		AgencyId: itineraryRequest.AgencyId,
		UserId:   itineraryRequest.UserId,

		//ObjectType: repository.UserTransactionObjectTypeItinerary,
		//ObjectId:   itinerary.Id,

		TotalAmount: chargeTotal,
		PointsToUse: itineraryRequest.PointsToUse,

		Items: func() []*model.UserTransactionItem {

			items := []*model.UserTransactionItem{}

			for _, v := range itinerary.MultiTourBookings {
				items = append(items, &model.UserTransactionItem{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   v.BookingId,

					Amount: v.Total - v.DepositTotal, //changed from total to depositTotal in confirmation
				})

				m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation itinerary.MultiTourBookings",
					fmt.Sprintf("UserTransactionItem: %v \n", v),
				)
			}

			return items
		}(),
	})

	if userTransaction.ChargeAmount > 0.05 {

		// pre charge itinerary
		if itineraryRequest.IsCC() {
			if !m.ChargeItinerary(itineraryAgency, itinerary, itineraryRequest, userTransaction) {

				itineraryConfirmation := &model.ItineraryConfirmation{
					ItineraryCode: itinerary.Code,
					Bookings:      []*model.BookingConfirmation{},
				}

				itineraryConfirmation.Status = "Payment"
				itineraryConfirmation.ErrorMessage = "There was a problem with processing your payment. Please try again, and contact us if the problem persists."

				return itineraryConfirmation

			}
		} else if itineraryRequest.IsEnett() {
			for _, booking := range itinerary.MultiTourBookings {

				booking.PaymentType = itineraryRequest.PaymentType

				m.BookingRepository.Save(booking)
			}
		} else if itineraryRequest.IsPayOnAccount() && itineraryAgency.SettingsCheckPaymentOnAccount() {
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

	var chargeTransaction = func() {

		if userTransaction.ChargeAmount > 0.05 {
			if itineraryRequest.IsCC() {
				m.ConfirmChargeItinerary(itineraryAgency, itinerary, itineraryRequest)
			} else {
				if itineraryRequest.IsEnett() && itineraryRequest.AcceptedEnett() {

					agencySettings := m.AgencyRepository.GetSettings(itinerary.AgencyId)

					customerName := "tbd"
					departureDate := utils.GetCurrentLocalCompanyTime().Format(utils.LayoutYYYYMMDD)

					if len(itinerary.MultiTourBookings) > 0 {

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

						itinerary.SecondaryPaymentRef = response.TransactionId

						itinerary.SecondaryPaidAt.Time = time.Now()
						itinerary.SecondaryPaidAt.Valid = true

						for _, booking := range itinerary.MultiTourBookings {

							booking.SecondaryPaymentRef = response.TransactionId

							booking.SecondaryPaidAt.Time = paidTime
							booking.SecondaryPaidAt.Valid = true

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

	chargeTransaction()

	//change booking status to confirmed
	for _, booking := range itinerary.Bookings {
		booking.Status = repository.BookingStatusConfirmed
		m.BookingRepository.Save(booking)
	}
	for _, booking := range itinerary.TransferBookings {
		booking.Status = repository.BookingStatusConfirmed
		m.TransferBookingRepository.Save(booking)
	}
	for _, booking := range itinerary.AttractionBookings {
		booking.Status = repository.BookingStatusConfirmed
		m.BookingRepository.Save(booking)
	}
	for _, booking := range itinerary.CarRentalBookings {
		booking.Status = repository.BookingStatusConfirmed
		m.BookingRepository.Save(booking)
	}
	for _, booking := range itinerary.MultiTourBookings {
		booking.Status = repository.BookingStatusConfirmed
		m.BookingRepository.Save(booking)
	}

	// confirm itinerary charge
	for _, item := range userTransaction.Items {

		if item.PointsAmount > 0 {
			m.BookingRepository.UpdatePaidByPoints(item.BookingId, item.PointsAmount)
		}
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

	itinerary.Status = repository.ItineraryStatusConfirmed

	m.BookingItineraryRepository.Save(itinerary)

	m.UserTransactionAction.ActivateTransactions(userTransaction)

	itinerary = m.LoadConfirmedItinerary(itinerary.Id)
	itineraryConfirmation := m.GenerateItineraryConfirmationForSecondaryPayment(false, false, false, itinerary)

	if itineraryAgency.SettingsCheckGdsIntegration() {
		m.TroovoAction.SendItinerary(itinerary)
	}

	return itineraryConfirmation
}

func (m *ItineraryAction) GenerateItineraryConfirmationForSecondaryPayment(payLater, hold, createHold bool, itinerary *repository.Itinerary) *model.ItineraryConfirmation {

	itineraryConfirmation := &model.ItineraryConfirmation{
		Id:            itinerary.Id,
		ItineraryCode: itinerary.Code,
		Bookings:      []*model.BookingConfirmation{},
		SystemStatus:  itinerary.Status,
	}

	itineraryConfirmation.Status = "Confirmed"

	agency := m.AgencyRepository.Get(itinerary.AgencyId)

	//default
	itineraryConfirmation.IsAu = true
	itineraryConfirmation.DeferPaymentDate = deferred.DeferPaymentDate(itinerary.CancellationDeadline, agency.DeferDays)

	for i, booking := range itinerary.MultiTourBookings {

		if i == 0 {
			itineraryConfirmation.CompanyInfo = m.EmailAction.GenerateCompanyInfo(booking.ProfileId, booking.AffiliateProfileId)
			itineraryConfirmation.IsAu = booking.ProfileId == 1
		}

		isAu := true
		isAuNonGst := true

		multitourBookingDb, err := model.NewMultiTourBookingDbFromBooking(booking)

		if err != nil {

			m.Context.Log.LogEvent(utils.EventTypeError,
				fmt.Sprintf("GenerateItineraryConfirmation Error %v", *booking),
				fmt.Sprintf("%s", err),
			)
		}

		itineraryBooking := &model.MultiTourConfirmation{}

		itineraryBooking.Status = "Confirmed"
		itineraryBooking.ProductTypeId = repository.ProductTypeIdMultiTour
		itineraryBooking.IsAu = isAu
		itineraryBooking.IsAuNonGst = isAuNonGst
		itineraryBooking.BookingId = booking.BookingId
		itineraryBooking.CheckInDate = booking.CheckIn
		itineraryBooking.CheckIn = booking.CheckIn.Format(utils.LayoutYYYYMMDD)
		itineraryBooking.CheckOut = booking.CheckOut.Format(utils.LayoutYYYYMMDD)
		itineraryBooking.ProviderId = booking.ProviderId
		itineraryBooking.CommissionPayout = booking.CommissionPayout
		itineraryBooking.Total = booking.Total
		itineraryBooking.DepositTotal = booking.DepositTotal
		itineraryBooking.PointsEarned = booking.PointsEarned
		itineraryBooking.PaidByPoints = booking.PaidByPoints
		itineraryBooking.PaymentType = booking.PaymentType
		itineraryBooking.FullName = booking.CustomerName
		itineraryBooking.BookingGroupCode = booking.BookingGroupCode
		itineraryBooking.SpecialRequest = booking.SpecialRequest
		itineraryBooking.BookingRef = booking.ProviderBookingRef
		itineraryBooking.CancelPolicies = multitourBookingDb.Details.GetCancelPolicies()
		itineraryBooking.FreeCancellation = ""
		itineraryBooking.NonRefundable = false

		itineraryBooking.Nights = booking.GetLos()
		itineraryBooking.ProfileCurrency = m.ProfileAction.GetProfileCurrencyCode(booking.ProfileId)

		itineraryBooking.ProviderInfo = m.EmailAction.GenerateBookingProviderInfo(booking)

		itineraryBooking.DisplayGstMessage, itineraryBooking.GstMessage = m.GstAction.GenerateGstMessage(booking.GstType, booking.GstValue, booking.ProfileId)

		itineraryBooking.ActivityName = multitourBookingDb.Details.GetNameBasic()
		itineraryBooking.PaxDistribution = multitourBookingDb.Details.GetPaxInfo()
		// itineraryBooking.Phone = multitourBookingDb.Details.BookingRequest.CheckoutRequest

		itineraryConfirmation.MultiTours = append(itineraryConfirmation.MultiTours, itineraryBooking)
	}

	itineraryConfirmation.SortBookings()

	return itineraryConfirmation
}
