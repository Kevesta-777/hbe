package action

import (
	"fmt"
	"roomres/action/deferred"
	"roomres/events"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"strconv"
	"sync"
	"time"

	"github.com/go-errors/errors"

	. "github.com/ahmetb/go-linq"
)

func (m *ItineraryAction) CreateItineraryDefer(itineraryRequest *repository.ItineraryCreationRequest) *model.ItineraryConfirmation {

	//validationResult := m.ValidateBookingRequest(itineraryRequest.BookingRequest)

	//if !validationResult.Success {
	//	return nil, errors.New("Validation Error")
	//}

	// check if hold is requested but agency is not allowed or booking does not meet th eholding rqiremenrts

	itinerary, _ := m.CreateItineraryFirstBooking(itineraryRequest)

	confirmationRequest := &repository.ItineraryRequest{
		AgencyId:    itineraryRequest.AgencyId,
		UserId:      itineraryRequest.UserId,
		ItineraryId: itinerary.Id,
		CreateHold:  true,
	}

	itineraryConfirmation := m.DeferItinerary(confirmationRequest)

	return itineraryConfirmation
}

func (m *ItineraryAction) DeferItinerary(itineraryRequest *repository.ItineraryRequest) *model.ItineraryConfirmation {

	fmt.Printf("Itinerary defer: %v \n", itineraryRequest)

	itinerary := m.LoadItinerary(itineraryRequest.ItineraryId)

	itinerary.AgentBookingFee = itineraryRequest.AgentBookingFee

	if !m.CheckDeferredCreditLimit(itinerary) {
		itineraryConfirmation := &model.ItineraryConfirmation{
			ItineraryCode: itinerary.Code,
			Bookings:      []*model.BookingConfirmation{},
		}

		itineraryConfirmation.Status = "Error"
		itineraryConfirmation.ErrorMessage = "You won't be able to confirm this itinerary using Payment on Account because your agency reached the credit limit.  Please, pay the outstanding invoices to enable Payment on Account payment option or use a credit card payment. "

		return itineraryConfirmation
	}

	// bookings
	From(itinerary.Bookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusItineraryDraft

	}).ToSlice(&itinerary.Bookings)

	//transfers
	From(itinerary.TransferBookings).Where(func(i interface{}) bool {

		return i.(*repository.TransferBooking).Status == repository.BookingStatusItineraryDraft

	}).ToSlice(&itinerary.TransferBookings)

	//attractions
	From(itinerary.AttractionBookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusItineraryDraft

	}).ToSlice(&itinerary.AttractionBookings)

	//car rental
	From(itinerary.CarRentalBookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusItineraryDraft

	}).ToSlice(&itinerary.CarRentalBookings)

	//multitours
	From(itinerary.MultiTourBookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusItineraryDraft

	}).ToSlice(&itinerary.MultiTourBookings)

	if itineraryRequest.PaymentType == "" && !deferred.AllowDeferNull(itinerary.CancellationDeadline, m.Context.Agency.DeferDays) {

		itineraryConfirmation := &model.ItineraryConfirmation{
			ItineraryCode: itinerary.Code,
			Bookings:      []*model.BookingConfirmation{},
		}

		itineraryConfirmation.Status = "Error"
		itineraryConfirmation.ErrorMessage = "Itinerary is too close to Cancellation Deadline."

		return itineraryConfirmation
	}

	if itineraryRequest.PaymentType != "" && !itinerary.PayByDate.Valid {

		itineraryConfirmation := &model.ItineraryConfirmation{
			ItineraryCode: itinerary.Code,
			Bookings:      []*model.BookingConfirmation{},
		}

		itineraryConfirmation.Status = "Error"
		itineraryConfirmation.ErrorMessage = "Itinerary is non-refundable. Book Now & Pay later feature is not allowed."

		return itineraryConfirmation
	}

	var wg sync.WaitGroup
	refundableBookingResponses := []*BookingResponse{}

	for _, booking := range itinerary.Bookings {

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

			defer func() {

				wg.Done()

				if err := recover(); err != nil {

					m.Context.Log.LogEvent(utils.EventTypeError,
						fmt.Sprintf("Booking to Defer 0 HBE Request Error %d", bookingLocal.BookingId),
						fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
					)

					return
				}
			}()

			refreshErr, refreshBooking, infoText := m.RefreshBooking_PriceCheck(itineraryRequest, bookingLocal, bookingLocal.Status)

			if refreshErr != nil {

				m.Context.Log.LogEvent(utils.EventTypeError,
					fmt.Sprintf("Booking to Defer 1 HBE Request Refresh Error %d", bookingLocal.BookingId),
					fmt.Sprintf("%s", refreshErr),
				)

				m.ProviderlogRepository.CreateLogRecord(
					bookingLocal.ProviderId,
					repository.ProviderLogType_PriceCheckFailedDeferRequest,
					strconv.Itoa(bookingLocal.BookingId),
					refreshErr.Error())

				refundableBookingResponses[index].HbeResponse = &models.BookingResponse{
					BookingStatus: models.BookingStatusFailedRestartEnum,
				}

				return

			} else if infoText != "" {

				m.ProviderlogRepository.CreateLogRecord(
					bookingLocal.ProviderId,
					repository.ProviderLogType_PriceCheckFailedDeferRequest,
					strconv.Itoa(bookingLocal.BookingId),
					infoText)
			}

			hbeBookingRequest := m.GenerateHbeBookingRequest(refreshBooking)

			if hbeBookingRequest == nil {

				m.Context.Log.LogEvent(utils.EventTypeError,
					fmt.Sprintf("Booking to Defer HBE Request EMPTY Request Error %d", bookingLocal.BookingId),
					"",
				)

				refundableBookingResponses[index].HbeResponse = &models.BookingResponse{
					BookingStatus: models.BookingStatusFailedRestartEnum,
				}

				return
			}

			refundableBookingResponses[index].HbeResponse = m.HbeClient.SendBookingRequest(hbeBookingRequest)
		}()
	}

	var (
		transferConfirmations []*model.TransferBookingConfirmation
		allTransfersConfirmed bool = false
	)

	m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary deferred T:",
		fmt.Sprintf("Itinerary deferred T: %s   \n", itinerary.Code),
	)

	transferConfirmations, allTransfersConfirmed = m.BookTransfers(itinerary, repository.BookingStatusItineraryDeferred)

	var (
		attractionConfirmations []*model.AttractionBookingConfirmation
		allAttractionsConfirmed bool = false
	)

	attractionConfirmations, allAttractionsConfirmed = m.BookAttractions(itinerary, repository.BookingStatusItineraryDeferred)

	var (
		carrentalConfirmations []*model.CarRentalBookingConfirmation
		allCarRentalConfirmed  bool = false
	)

	carrentalConfirmations, allCarRentalConfirmed = m.BookCarRentals(itinerary, repository.BookingStatusItineraryDeferred)

	var (
		multitourConfirmations []*model.MultiTourBookingConfirmation
		allMultiToursConfirmed bool = false
	)

	multitourConfirmations, allMultiToursConfirmed = m.BookMultiTours(itinerary, repository.BookingStatusItineraryDeferred)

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
		return itineraryConfirmation
	}

	allConfirmed := true
	failedToHoldBookingId := 0
	//firstConfirmed := false

	for _, response := range refundableBookingResponses {

		if response.HbeResponse != nil && response.HbeResponse.BookingStatus == models.BookingStatusConfirmedEnum {
			response.Booking.AgentBookingFee = m.CalculateChargeBookingAmount(itinerary.AgentBookingFee, response.Booking.Total, itinerary.TotalChargeAmount)
			response.Booking.Total += m.CalculateChargeBookingAmount(itinerary.AgentBookingFee, response.Booking.Total, itinerary.TotalChargeAmount)
			m.ProcessConfirmedBooking(repository.BookingStatusItineraryDeferred, response.Booking, response.HbeResponse)

			//firstConfirmed = true
			continue

		} else {

			allConfirmed = false

			m.ProcessNotConfirmedDeferredBooking(repository.BookingStatusItineraryDeferredNew, response.Booking, itineraryRequest.UserId)

			failedToHoldBookingId = response.Booking.BookingId

			continue
		}
	}
	itinerary.TotalChargeAmount += itinerary.AgentBookingFee
	allBookingsConfirmed := allConfirmed

	/*
		var (
			transferConfirmations []*model.TransferBookingConfirmation
			allTransfersConfirmed bool = false
		)

		if allBookingsConfirmed {

			transferConfirmations, allTransfersConfirmed = m.BookTransfers(itinerary, repository.BookingStatusItineraryDeferred)
		}
	*/

	m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary deferred B:",
		fmt.Sprintf("Itinerary deferred B: %s   \n", itinerary.Code),
	)

	// set requested itinerary payment method
	itinerary.RequestedPaymentMethod = itineraryRequest.PaymentType

	if itinerary.RequestedPaymentMethod == "" {

		itinerary.RequestedPaymentMethod = repository.PaymentTypeCc

		m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary deferred B1:",
			fmt.Sprintf("Itinerary Requested Payment method set to CC: %s   \n", itinerary.Code),
		)
	}

	allConfirmed = allConfirmed && allTransfersConfirmed && allAttractionsConfirmed && allCarRentalConfirmed && allMultiToursConfirmed
	if allConfirmed {

		itinerary.Status = repository.ItineraryStatusDeferred

		itinerary.HoldAt = utils.NullTime{Valid: true, Time: time.Now().UTC()}

		m.BookingItineraryRepository.Save(itinerary)

		for _, booking := range itinerary.Bookings {

			m.BookingAction.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{booking.BookingId}})

			m.EventAction.RaiseEvent(
				&events.BookingDeferConfirmationEvent{
					BookingId:         booking.BookingId,
					RequestedByUserId: itineraryRequest.UserId,
				},
			)

			if booking.ProviderId == models.DirectSupplier && itinerary.RequestedPaymentMethod != "" {
				m.EmailAction.SendEmailToArrivia(booking.BookingId)
			}
		}

		for _, transferBooking := range itinerary.TransferBookings {

			m.BookingAction.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{transferBooking.Id}})

			m.EventAction.RaiseEvent(
				&events.TransferBookingDeferConfirmationEvent{
					TransferBookingId: transferBooking.Id,
					RequestedByUserId: itineraryRequest.UserId,
				},
			)
		}

		for _, attractionBooking := range itinerary.AttractionBookings {

			m.BookingAction.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{attractionBooking.BookingId}})

			m.EventAction.RaiseEvent(
				&events.AttractionBookingDeferConfirmationEvent{
					AttractionBookingId: attractionBooking.BookingId,
					RequestedByUserId:   itineraryRequest.UserId,
				},
			)
		}

		for _, carRentalBooking := range itinerary.CarRentalBookings {

			m.BookingAction.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{carRentalBooking.BookingId}})

			m.EventAction.RaiseEvent(
				&events.CarRentalBookingDeferConfirmationEvent{
					CarRentalBookingId: carRentalBooking.BookingId,
					RequestedByUserId:  itineraryRequest.UserId,
				},
			)
		}

		for _, multiTourBooking := range itinerary.MultiTourBookings {

			m.BookingAction.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{multiTourBooking.BookingId}})

			m.EventAction.RaiseEvent(
				&events.MultiTourBookingDeferConfirmationEvent{
					MultiTourBookingId: multiTourBooking.BookingId,
					RequestedByUserId:  itineraryRequest.UserId,
				},
			)
		}

	} else {

		itinerary.Status = repository.ItineraryStatusNewDeferred

		itinerary.HoldAt = utils.NullTime{Valid: true, Time: time.Now().UTC()}
		m.BookingItineraryRepository.Save(itinerary)

		if !allBookingsConfirmed {
			m.EventAction.RaiseEvent(
				&events.ItineraryFailureEvent{
					ItineraryId:       itinerary.Id,
					BookingId:         failedToHoldBookingId,
					RequestedByUserId: itineraryRequest.UserId,

					ItineraryFailureType: func() events.ItineraryFailureType {

						if itineraryRequest.CreateHold {
							return events.ItineraryFailureTypeBookingHoldEnum
						}

						return events.ItineraryFailureTypeItineraryHoldEnum
					}(),
				},
			)

		} else if !allTransfersConfirmed {

			failedTransferBookingId := 0

			for _, transferConfirmation := range transferConfirmations {

				if transferConfirmation.BookingResult.Error != "" {

					failedTransferBookingId = transferConfirmation.Booking.Id

					m.EventAction.RaiseEvent(
						&events.ItineraryFailureEvent{
							ItineraryId:       itinerary.Id,
							BookingId:         0,
							TransferBookingId: failedTransferBookingId,
							RequestedByUserId: itineraryRequest.UserId,

							ItineraryFailureType: func() events.ItineraryFailureType {

								if itineraryRequest.CreateHold {
									return events.ItineraryFailureTypeBookingHoldEnum
								}

								return events.ItineraryFailureTypeItineraryHoldEnum
							}(),
						},
					)

				}
			}

		} else if !allAttractionsConfirmed {

			failedAttractionBookingId := 0

			for _, attractionConfirmation := range attractionConfirmations {

				if !attractionConfirmation.Booking.Details.IsConfirmed() {

					failedAttractionBookingId = attractionConfirmation.Booking.Booking.BookingId
				}
			}

			m.EventAction.RaiseEvent(
				&events.ItineraryFailureEvent{
					ItineraryId:         itinerary.Id,
					BookingId:           0,
					AttractionBookingId: failedAttractionBookingId,
					RequestedByUserId:   itineraryRequest.UserId,

					ItineraryFailureType: func() events.ItineraryFailureType {

						if itineraryRequest.CreateHold {
							return events.ItineraryFailureTypeBookingHoldEnum
						}

						return events.ItineraryFailureTypeItineraryHoldEnum
					}(),
				},
			)
		} else if !allCarRentalConfirmed {

			failedCarRentalBookingId := 0

			for _, carrentalConfirmation := range carrentalConfirmations {

				if !carrentalConfirmation.Booking.Details.IsConfirmed() {

					failedCarRentalBookingId = carrentalConfirmation.Booking.Booking.BookingId
				}
			}

			m.EventAction.RaiseEvent(
				&events.ItineraryFailureEvent{
					ItineraryId:        itinerary.Id,
					BookingId:          0,
					CarRentalBookingId: failedCarRentalBookingId,
					RequestedByUserId:  itineraryRequest.UserId,

					ItineraryFailureType: func() events.ItineraryFailureType {

						if itineraryRequest.CreateHold {
							return events.ItineraryFailureTypeBookingHoldEnum
						}

						return events.ItineraryFailureTypeItineraryHoldEnum
					}(),
				},
			)
		} else if !allMultiToursConfirmed {

			failedMultiTourBookingId := 0

			for _, multitourConfirmation := range multitourConfirmations {

				if !multitourConfirmation.Booking.Details.IsConfirmed() {

					failedMultiTourBookingId = multitourConfirmation.Booking.Booking.BookingId
				}
			}

			m.EventAction.RaiseEvent(
				&events.ItineraryFailureEvent{
					ItineraryId:        itinerary.Id,
					BookingId:          0,
					MultiTourBookingId: failedMultiTourBookingId,
					RequestedByUserId:  itineraryRequest.UserId,

					ItineraryFailureType: func() events.ItineraryFailureType {

						if itineraryRequest.CreateHold {
							return events.ItineraryFailureTypeBookingHoldEnum
						}

						return events.ItineraryFailureTypeItineraryHoldEnum
					}(),
				},
			)
		}

	}
	fmt.Printf("itinerary.AgentBookingFee%.2f itineraryRequest.AgentBookingFee%.2f", itineraryRequest.AgentBookingFee, itineraryRequest.AgentBookingFee)
	{
		itinerary = m.GetItinerary(itinerary.Id)
		itinerary = m.RecalculateItinerary(itinerary)
		//itinerary.RequestedPaymentMethod = itineraryRequest.PaymentType
		m.SaveItinerary(itinerary)
	}

	itinerary = m.LoadConfirmedItinerary(itinerary.Id)

	itineraryConfirmation := m.GenerateItineraryConfirmation(true, true, itineraryRequest.CreateHold, itinerary)

	return itineraryConfirmation

}

func (m *ItineraryAction) ProcessNotConfirmedDeferredBooking(bookingStatus int, booking *repository.Booking, requestedByUserId int) {
	booking.Status = bookingStatus

	m.BookingRepository.Save(booking)

	fmt.Printf("Failed to Hold booking %d \n", booking.BookingId)

	// send email that booking hold failed and it went to NEW

	var message string

	message = fmt.Sprintf("Failed to Defer Itinerary, booking %d - Action Is Required \n", booking.BookingId)

	m.EventAction.RaiseEvent(
		&events.BookingFailedEvent{
			BookingId:         booking.BookingId,
			RequestedByUserId: requestedByUserId,
			Message:           message,
			Subject:           "ACTION REQUIRED: ",
		},
	)

}
