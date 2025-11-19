package action

import (
	"fmt"
	"roomres/events"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"strconv"
	"sync"

	. "github.com/ahmetb/go-linq"
	"github.com/go-errors/errors"
)

func (m *ItineraryAction) ConfirmItineraryWithPayment(itineraryRequest *repository.ItineraryRequest, bookingRequest *repository.BookingRequest) *model.ItineraryConfirmation {

	m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation ConfirmItinerary",
		fmt.Sprintf("Itinerary confirmation: %v \n", itineraryRequest),
	)

	itinerary := m.LoadItinerary(itineraryRequest.ItineraryId)

	itineraryAgency := m.AgencyRepository.Get(itinerary.AgencyId)

	From(itinerary.Bookings).Where(func(i interface{}) bool {

		return (i.(*repository.Booking).Status == repository.BookingStatusItineraryDraft || i.(*repository.Booking).Status == repository.BookingStatusItineraryCustomerSubmitedSelection)

	}).ToSlice(&itinerary.Bookings)

	// sort bookings - low price first
	From(itinerary.Bookings).OrderBy(func(booking interface{}) interface{} {
		return booking.(*repository.Booking).ProviderTotal
	}).ToSlice(&itinerary.Bookings)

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

			if bookingRequest.ProviderId == 23 {
				//add credit card information
				hbeBookingRequest.CreditCardInfo, _ = m.CryptAction.EncryptCreditCardInfo(&models.CreditCardInfo{
					CardType:   bookingRequest.CCType,
					Number:     bookingRequest.CCNumber,
					ExpiryDate: bookingRequest.CCExpMonth + "/" + bookingRequest.CCExpYear,
					Cvc:        bookingRequest.Cvv,
					HolderName: bookingRequest.CCName,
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

	wg.Wait()

	allConfirmed := true
	firstConfirmed := false

	for _, response := range refundableBookingResponses {

		if response.HbeResponse != nil && response.HbeResponse.BookingStatus == models.BookingStatusConfirmedEnum {

			m.ProcessConfirmedBooking(repository.BookingStatusConfirmed, response.Booking, response.HbeResponse)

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

	m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary confirmation B:",
		fmt.Sprintf("Itinerary confirmation B: %s, %d, %s  \n",
			itinerary.Code,
			len(refundableBookingResponses),
			strconv.FormatBool(firstConfirmed),
		),
	)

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

					if bookingRequest.ProviderId == 23 {
						//add credit card information
						hbeBookingRequest.CreditCardInfo, _ = m.CryptAction.EncryptCreditCardInfo(&models.CreditCardInfo{
							CardType:   bookingRequest.CCType,
							Number:     bookingRequest.CCNumber,
							ExpiryDate: bookingRequest.CCExpMonth + "/" + bookingRequest.CCExpYear,
							Cvc:        bookingRequest.Cvv,
							HolderName: bookingRequest.CCName,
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

				m.ProcessConfirmedBooking(repository.BookingStatusConfirmed, booking, hbeResponse)
			}

		}
	}

	// confirm itinerary charge
	if allConfirmed {

		for _, booking := range itinerary.Bookings {

			m.BookingAction.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{booking.BookingId}})

			m.EventAction.RaiseEvent(
				&events.BookingConfirmationEvent{
					BookingId:         booking.BookingId,
					RequestedByUserId: itineraryRequest.UserId,
				},
			)
		}

	} else {

		if !firstConfirmed && itineraryRequest.IsCC() {

			m.ReleaseCharge(itinerary, itineraryRequest)
		}
	}

	if allConfirmed {

		itinerary.Status = repository.ItineraryStatusConfirmed
		m.BookingItineraryRepository.Save(itinerary)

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
