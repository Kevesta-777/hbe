package action

import (
	"fmt"
	"roomres/events"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	roomresutils "roomres/utils"
	"strconv"
	"sync"
	"time"

	. "github.com/ahmetb/go-linq"

	"github.com/go-errors/errors"
)

func (m *ItineraryAction) CreateClientAttractionItinerary(itineraryRequest *model.AttractionItineraryRequest) (*repository.Itinerary, error) {

	state := repository.BookingStatusItineraryDraft
	itinerary, _ := m.CreateItineraryFirstAttraction(itineraryRequest, state)

	//TODO: apply 12% margin for itinerary and bookings
	for _, booking := range itinerary.AttractionBookings {
		oldTotal := booking.Total
		booking.Total = roomresutils.Round(booking.Total*(100+ADDITIONAL_MARKUP_FEE)/100.0, 0.05)
		booking.GuestTotalPrice = booking.Total
		booking.CommissionPayout += (booking.Total - oldTotal)

		activityDb, _ := model.NewAttractionBookingDbFromBooking(booking)

		activityDb.Details.CancellationPolicyText = m.AttractionAction.GenerateClientCancellationPolicyText(booking.ProfileCurrency, activityDb.Details.ActivityDetail.Modalities[0].Rates[0].RateDetails[0].OperationDates[0].CancellationPolicies, ADDITIONAL_MARKUP_FEE)
		activityDb.UpdateAttractionDetailsBookingData()

		m.BookingRepository.Save(booking)
	}

	itinerary.TotalChargeAmount = roomresutils.Round(itinerary.TotalChargeAmount*(100+ADDITIONAL_MARKUP_FEE)/100.0, 0.05)
	m.BookingItineraryRepository.Save(itinerary)

	return itinerary, nil
}

func (m *ItineraryAction) ConfirmClientItinerary(itineraryRequest *repository.ItineraryRequest) *model.ItineraryConfirmation {

	m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation ConfirmItinerary",
		fmt.Sprintf("Itinerary confirmation: %v \n", itineraryRequest),
	)

	itinerary := m.LoadItinerary(itineraryRequest.ItineraryId)
	// itinerary := m.PreConfirmItinerary(itineraryRequest.ItineraryId)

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

		return itineraryConfirmation
	}

	// if itinerary.Status == repository.ItineraryStatusCreated {
	// 	itineraryConfirmation := &model.ItineraryConfirmation{
	// 		ItineraryCode: itinerary.Code,
	// 		Bookings:      []*model.BookingConfirmation{},
	// 	}

	// 	itineraryConfirmation.Status = "Payment"
	// 	itineraryConfirmation.ErrorMessage = "There was a problem with processing your payment. Please try again, and contact us if the problem persists."
	// 	return itineraryConfirmation
	// }

	if len(itinerary.Bookings) == 0 && len(itinerary.TransferBookings) == 0 && len(itinerary.AttractionBookings) == 0 && len(itinerary.CarRentalBookings) == 0 && len(itinerary.MultiTourBookings) == 0 {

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

					Amount: v.Total,
				})

				m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation itinerary.Bookings",
					fmt.Sprintf("UserTransactionItem: %v \n", v),
				)
			}

			for _, v := range itinerary.TransferBookings {

				items = append(items, &model.UserTransactionItem{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   v.Id,

					Amount: v.TotalPrice,
				})

				m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation itinerary.TransferBookings",
					fmt.Sprintf("UserTransactionItem: %v \n", v),
				)
			}

			for _, v := range itinerary.AttractionBookings {

				items = append(items, &model.UserTransactionItem{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   v.BookingId,

					Amount: v.Total,
				})

				m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation itinerary.AttractionBookings",
					fmt.Sprintf("UserTransactionItem: %v \n", v),
				)
			}

			for _, v := range itinerary.CarRentalBookings {

				items = append(items, &model.UserTransactionItem{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   v.BookingId,

					Amount: v.Total,
				})

				m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation itinerary.CarRentalBookings",
					fmt.Sprintf("UserTransactionItem: %v \n", v),
				)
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

	attractionConfirmations, allAttractionsConfirmed = m.BookAttractionsWithoutCommission(itinerary, bookingConfirmationStatus)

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
		}
	}

	if firstConfirmed {

		chargeTransaction()
	}

	// process non refundable bookings
	if allConfirmed {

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

				m.ProcessNotConfirmedBooking(repository.BookingStatusNew, booking, itineraryRequest.UserId)
			} else {
				m.ProcessConfirmedBooking(bookingConfirmationStatus, booking, hbeResponse)
			}

		}

		if itineraryRequest.DoNotChargeFirstNonRefundable && !firstConfirmed && allConfirmed {

			chargeTransaction()
		}
	}

	// confirm itinerary charge
	if allConfirmed {
		for _, booking := range itinerary.Bookings {
			m.EmailAction.SendAgentConfirmation(booking.BookingId, itineraryRequest.UserId, repository.BookingStatusNew)
			m.EmailAction.SendAdminConfirmation(booking.BookingId, itineraryRequest.UserId, "", "")

			if booking.ProviderId == models.DirectSupplier {
				m.EmailAction.SendEmailToArrivia(booking.BookingId)
			}
		}

		// for _, transferBooking := range itinerary.TransferBookings {
		// 	m.EventAction.SendTransferConfirmation(transferBooking.Id, repository.BookingStatusNew)
		// }

		for _, booking := range itinerary.AttractionBookings {
			m.EmailAction.SendAgentAttractionConfirmationForUpsell(booking.BookingId, itineraryRequest.UserId, repository.BookingStatusNew)
			m.EmailAction.SendAdminAttractionConfirmation(booking.BookingId, itineraryRequest.UserId, "")
			m.EmailAction.SendAttractionConfirmationEmailToClient(booking.BookingId)
		}

		for _, booking := range itinerary.CarRentalBookings {
			m.EmailAction.SendAgentCarRentalConfirmation(booking.BookingId, itineraryRequest.UserId, repository.BookingStatusNew)
			m.EmailAction.SendAdminCarRentalConfirmation(booking.BookingId, itineraryRequest.UserId, "")
		}

		for _, booking := range itinerary.MultiTourBookings {
			m.EmailAction.SendAgentMultiTourConfirmation(booking.BookingId, itineraryRequest.UserId, repository.BookingStatusNew)
			m.EmailAction.SendAdminMultiTourConfirmation(booking.BookingId, itineraryRequest.UserId, "")
		}
	} else {

		if !firstConfirmed && itineraryRequest.IsCC() {

			m.ReleaseCharge(itinerary, itineraryRequest)
		}
	}

	if allConfirmed {

		if itineraryRequest.DepositRequired && !itineraryRequest.IsFullPayment {
			itinerary.Status = repository.ItineraryStatusDepositTaken
		} else {
			itinerary.Status = repository.ItineraryStatusConfirmed
		}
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
