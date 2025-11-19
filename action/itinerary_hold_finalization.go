package action

import (
	"fmt"
	"roomres/events"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"strconv"
	"time"

	. "github.com/ahmetb/go-linq"
)

func (m *ItineraryAction) FinalizeItineraryHold(itineraryRequest *repository.ItineraryRequest) *model.ItineraryConfirmation {

	fmt.Printf("Itinerary Hold confirmation: %v \n", itineraryRequest)

	itinerary := m.LoadItinerary(itineraryRequest.ItineraryId)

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

	agency := m.AgencyRepository.Get(itinerary.AgencyId)

	// bookings
	From(itinerary.Bookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusHeld ||
			i.(*repository.Booking).Status == repository.BookingStatusDeferredConfirmed

	}).ToSlice(&itinerary.Bookings)

	//transfers
	From(itinerary.TransferBookings).Where(func(i interface{}) bool {

		return i.(*repository.TransferBooking).Status == repository.BookingStatusHeld ||
			i.(*repository.TransferBooking).Status == repository.BookingStatusDeferredConfirmed

	}).ToSlice(&itinerary.TransferBookings)

	//attractions
	From(itinerary.AttractionBookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusHeld ||
			i.(*repository.Booking).Status == repository.BookingStatusDeferredConfirmed

	}).ToSlice(&itinerary.AttractionBookings)

	//carrental
	From(itinerary.CarRentalBookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusHeld ||
			i.(*repository.Booking).Status == repository.BookingStatusDeferredConfirmed

	}).ToSlice(&itinerary.CarRentalBookings)

	//multitour
	From(itinerary.MultiTourBookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusHeld ||
			i.(*repository.Booking).Status == repository.BookingStatusDeferredConfirmed

	}).ToSlice(&itinerary.MultiTourBookings)

	itineraryAgency := m.AgencyRepository.Get(itinerary.AgencyId)

	itineraryConfirmation := &model.ItineraryConfirmation{
		ItineraryCode: itinerary.Code,
		Bookings:      []*model.BookingConfirmation{},
	}

	if !(itinerary.Status == repository.ItineraryStatusHold || itinerary.Status == repository.ItineraryStatusDeferred) {

		itineraryConfirmation.Status = "Error"

		if itinerary.Status != repository.ItineraryStatusHold && !agency.SettingsCheckDeferred() {
			itineraryConfirmation.ErrorMessage = "Itinerary is not in Hold status."
		}

		if itinerary.Status != repository.ItineraryStatusDeferred && agency.SettingsCheckDeferred() {
			itineraryConfirmation.ErrorMessage = "Itinerary is not in Deferred status."
		}

		return itineraryConfirmation
	}

	userInfo := m.LoyaltyAction.GetUserLoyaltyInfo(&model.LoyaltyInfoRequest{
		UserId:   itineraryRequest.UserId,
		AgencyId: itineraryRequest.AgencyId,
	})

	if userInfo.LoyaltyPoints+10.0 < itineraryRequest.PointsToUse {

		itineraryConfirmation.Status = "Payment"
		itineraryConfirmation.ErrorMessage = "There was a problem with processing your payment. Total Amount of Loyalty points is not sufficient."

		return itineraryConfirmation
	}

	chargeTotal := itinerary.TotalChargeAmount
	if itineraryRequest.DepositRequired && !itineraryRequest.IsFullPayment {
		chargeTotal = itinerary.DepositTotal
	}

	/// insert the charge
	userTransaction := m.UserTransactionAction.Charge(&model.UserTransactionRequest{
		AgencyId: itineraryRequest.AgencyId,
		UserId:   itineraryRequest.UserId,

		TotalAmount: chargeTotal,
		PointsToUse: itineraryRequest.PointsToUse,

		Items: func() []*model.UserTransactionItem {

			items := []*model.UserTransactionItem{}

			for _, v := range itinerary.Bookings {

				items = append(items, &model.UserTransactionItem{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   v.BookingId,

					Amount: v.Total,
				})
			}

			for _, v := range itinerary.TransferBookings {

				items = append(items, &model.UserTransactionItem{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   v.Id,

					Amount: v.TotalPrice,
				})
			}

			for _, v := range itinerary.AttractionBookings {

				items = append(items, &model.UserTransactionItem{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   v.BookingId,

					Amount: v.Total,
				})
			}

			for _, v := range itinerary.CarRentalBookings {

				items = append(items, &model.UserTransactionItem{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   v.BookingId,

					Amount: v.Total,
				})
			}

			for _, v := range itinerary.MultiTourBookings {
				items = append(items, &model.UserTransactionItem{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   v.BookingId,

					Amount: v.Total,
				})
				m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation itinerary.MultiTourBookings",
					fmt.Sprintf("UserTransactionItem: %v \n", v),
				)
			}

			return items
		}(),
	})

	// pre charge itinerary
	if userTransaction.ChargeAmount > 0.05 {

		if itineraryRequest.IsCC() {
			if !m.ChargeItinerary(itineraryAgency, itinerary, itineraryRequest, userTransaction) {

				itineraryConfirmation.Status = "Payment"
				itineraryConfirmation.ErrorMessage = "There was a problem with processing your payment. Please try again, and contact us if the problem persists."

				return itineraryConfirmation

			}

			m.ConfirmChargeItinerary(itineraryAgency, itinerary, itineraryRequest)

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

			if itineraryRequest.AcceptedEnett() {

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

					itinerary.PaidAt.Time = paidTime
					itinerary.PaidAt.Valid = true

					indexedBookings := userTransaction.GetIndexedItems()

					for _, booking := range itinerary.Bookings {

						booking.PaymentRef = response.TransactionId

						booking.PaidAt.Time = paidTime
						booking.PaidAt.Valid = true

						//booking.PaidByPoints = userTransaction.PointsAmount

						if item, ok := indexedBookings[booking.BookingId]; ok {

							booking.PaidByPoints = item.PointsAmount
						}

						m.BookingRepository.Save(booking)
					}

					for _, booking := range itinerary.TransferBookings {

						booking.PaymentRef = response.TransactionId

						booking.PaidAt.Time = paidTime
						booking.PaidAt.Valid = true

						//booking.PaidByPoints = userTransaction.PointsAmount

						if item, ok := indexedBookings[booking.Id]; ok {

							booking.PaidByPoints = item.PointsAmount
						}

						m.TransferBookingRepository.Save(booking)
					}

					for _, booking := range itinerary.AttractionBookings {

						booking.PaymentRef = response.TransactionId

						booking.PaidAt.Time = paidTime
						booking.PaidAt.Valid = true

						//booking.PaidByPoints = userTransaction.PointsAmount

						if item, ok := indexedBookings[booking.BookingId]; ok {

							booking.PaidByPoints = item.PointsAmount
						}

						m.BookingRepository.Save(booking)
					}

					for _, booking := range itinerary.CarRentalBookings {

						booking.PaymentRef = response.TransactionId

						booking.PaidAt.Time = paidTime
						booking.PaidAt.Valid = true

						//booking.PaidByPoints = userTransaction.PointsAmount

						if item, ok := indexedBookings[booking.BookingId]; ok {

							booking.PaidByPoints = item.PointsAmount
						}

						m.BookingRepository.Save(booking)
					}

					for _, booking := range itinerary.MultiTourBookings {

						booking.PaymentRef = response.TransactionId

						booking.PaidAt.Time = paidTime
						booking.PaidAt.Valid = true

						//booking.PaidByPoints = userTransaction.PointsAmount

						if item, ok := indexedBookings[booking.BookingId]; ok {

							booking.PaidByPoints = item.PointsAmount
						}

						m.BookingRepository.Save(booking)
					}

					m.SaveItinerary(itinerary)
				}
			} else {

				if itineraryRequest.IsEnett() {
					itineraryConfirmation.Status = "Payment"
					itineraryConfirmation.ErrorMessage = "Please accept Enett Terms and Conditions."
				}
				return itineraryConfirmation
			}

		} else if itineraryRequest.IsPayOnAccount() && itineraryAgency.SettingsCheckPaymentOnAccount() {

			paidTime := time.Now()

			itinerary.PaymentRef = utils.GeneratePOAPaymentReference(itinerary.Id)

			itinerary.PaidAt.Time = paidTime
			itinerary.PaidAt.Valid = true

			for _, booking := range itinerary.Bookings {

				booking.PaymentRef = itinerary.PaymentRef
				booking.PaymentType = itineraryRequest.PaymentType
				booking.PaidAt.Time = paidTime
				booking.PaidAt.Valid = true

				m.BookingRepository.Save(booking)
			}

			for _, booking := range itinerary.TransferBookings {

				booking.PaymentRef = itinerary.PaymentRef
				booking.PaymentTypeBooking = itineraryRequest.PaymentType
				booking.PaidAt.Time = paidTime
				booking.PaidAt.Valid = true

				m.TransferBookingRepository.Save(booking)
			}

			for _, booking := range itinerary.AttractionBookings {

				booking.PaymentRef = itinerary.PaymentRef
				booking.PaymentType = itineraryRequest.PaymentType
				booking.PaidAt.Time = paidTime
				booking.PaidAt.Valid = true

				m.BookingRepository.Save(booking)
			}

			for _, booking := range itinerary.CarRentalBookings {

				booking.PaymentRef = itinerary.PaymentRef
				booking.PaymentType = itineraryRequest.PaymentType
				booking.PaidAt.Time = paidTime
				booking.PaidAt.Valid = true

				m.BookingRepository.Save(booking)
			}

			for _, booking := range itinerary.MultiTourBookings {

				booking.PaymentRef = itinerary.PaymentRef
				booking.PaymentType = itineraryRequest.PaymentType
				booking.PaidAt.Time = paidTime
				booking.PaidAt.Valid = true

				m.BookingRepository.Save(booking)
			}

			m.SaveItinerary(itinerary)

		} else {

			itineraryConfirmation.Status = "Payment"
			itineraryConfirmation.ErrorMessage = "Payment is not selected."

			fmt.Printf("ZERO CHARGE INFO %v \n", *userTransaction)

			return itineraryConfirmation
		}

	} else {

		m.LoyaltyFinalizeChargeFullAmount(itineraryAgency, itinerary, userTransaction)
	}

	//fmt.Printf("user trnsaction ::   %v \n", userTransaction)

	bookingConfirmationStatus := repository.BookingStatusConfirmed
	if itineraryRequest.DepositRequired && !itineraryRequest.IsFullPayment {
		bookingConfirmationStatus = repository.BookingStatusDepositTaken
	}

	userTransactionWithLoyalty := map[int]*model.UserTransactionResponseItem{}

	for _, item := range userTransaction.Items {

		if item.PointsAmount > 0 {

			userTransactionWithLoyalty[item.BookingId] = item
			//m.BookingRepository.UpdatePaidByPoints(item.BookingId, item.PointsAmount)
		}
	}

	var getPointsAmount = func(bookingId int) float32 {

		if item, ok := userTransactionWithLoyalty[bookingId]; ok && item != nil {
			return item.PointsAmount
		}

		return 0
	}

	for _, booking := range itinerary.Bookings {

		bookingStatusBeforeConfirmation := booking.Status
		booking.Status = bookingConfirmationStatus
		booking.PaidByPoints = getPointsAmount(booking.BookingId)
		m.BookingRepository.Save(booking)

		m.BookingAction.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{booking.BookingId}})

		m.EventAction.RaiseEvent(
			&events.BookingConfirmationEvent{
				BookingId:                       booking.BookingId,
				RequestedByUserId:               itineraryRequest.UserId,
				BookingStatusBeforeConfirmation: bookingStatusBeforeConfirmation,
			},
		)

		if booking.ProviderId == models.DirectSupplier && itinerary.RequestedPaymentMethod == "" {
			m.EmailAction.SendEmailToArrivia(booking.BookingId)
		}
	}

	for _, transferBooking := range itinerary.TransferBookings {

		bookingStatusBeforeConfirmation := transferBooking.Status
		transferBooking.Status = bookingConfirmationStatus
		transferBooking.PaidByPoints = getPointsAmount(transferBooking.Id)
		m.TransferBookingRepository.Save(transferBooking)

		m.BookingAction.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{transferBooking.Id}})

		m.EventAction.RaiseEvent(
			&events.TransferBookingConfirmationEvent{
				TransferBookingId:               transferBooking.Id,
				RequestedByUserId:               itineraryRequest.UserId,
				BookingStatusBeforeConfirmation: bookingStatusBeforeConfirmation,
			},
		)
	}

	for _, booking := range itinerary.AttractionBookings {

		bookingStatusBeforeConfirmation := booking.Status
		booking.Status = bookingConfirmationStatus
		booking.PaidByPoints = getPointsAmount(booking.BookingId)
		m.BookingRepository.Save(booking)

		m.BookingAction.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{booking.BookingId}})

		m.EventAction.RaiseEvent(
			&events.AttractionBookingConfirmationEvent{
				AttractionBookingId:             booking.BookingId,
				RequestedByUserId:               itineraryRequest.UserId,
				BookingStatusBeforeConfirmation: bookingStatusBeforeConfirmation,
			},
		)
	}

	for _, booking := range itinerary.CarRentalBookings {

		bookingStatusBeforeConfirmation := booking.Status
		booking.Status = bookingConfirmationStatus
		booking.PaidByPoints = getPointsAmount(booking.BookingId)
		m.BookingRepository.Save(booking)

		m.BookingAction.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{booking.BookingId}})

		m.EventAction.RaiseEvent(
			&events.CarRentalBookingConfirmationEvent{
				CarRentalBookingId:              booking.BookingId,
				RequestedByUserId:               itineraryRequest.UserId,
				BookingStatusBeforeConfirmation: bookingStatusBeforeConfirmation,
			},
		)
	}

	for _, booking := range itinerary.MultiTourBookings {

		bookingStatusBeforeConfirmation := booking.Status
		booking.Status = bookingConfirmationStatus
		booking.PaidByPoints = getPointsAmount(booking.BookingId)
		m.BookingRepository.Save(booking)

		m.BookingAction.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{booking.BookingId}})

		m.EventAction.RaiseEvent(
			&events.MultiTourBookingConfirmationEvent{
				MultiTourBookingId:              booking.BookingId,
				RequestedByUserId:               itineraryRequest.UserId,
				BookingStatusBeforeConfirmation: bookingStatusBeforeConfirmation,
			},
		)
	}

	if itineraryRequest.DepositRequired && !itineraryRequest.IsFullPayment {
		itinerary.Status = repository.ItineraryStatusDepositTaken
	} else {
		itinerary.Status = repository.ItineraryStatusConfirmed
	}

	m.BookingItineraryRepository.Save(itinerary)

	m.UserTransactionAction.ActivateTransactions(userTransaction)

	itinerary = m.LoadConfirmedItinerary(itinerary.Id)
	itineraryConfirmation = m.GenerateItineraryConfirmation(false, true, false, itinerary)

	if itineraryAgency.SettingsCheckGdsIntegration() {
		m.TroovoAction.SendItinerary(itinerary)
	}
	//itinerary.RequestedPaymentMethod = itineraryRequest.PaymentType
	m.SaveItinerary(itinerary)
	return itineraryConfirmation
}
