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
	"time"

	. "github.com/ahmetb/go-linq"
	"github.com/go-errors/errors"
)

const (
	HoursPriorDeadline int = 24

	HoursToPay        int = 24*7 + 22 //94
	HoursToPayDisplay int = 24 * 7    //72

	HoursToHoldDeadline int = 24 * (7 + 2) //24 * 5
)

func (m *ItineraryAction) AllowBookHoldString(cancellationDeadline string) bool {
	return m.AllowBookHoldNull(utils.NullTime{
		Time:  utils.ConvertStringToTimeWithFormat(cancellationDeadline, utils.LayoutYYYYMMDD),
		Valid: cancellationDeadline != "",
	})
}

func (m *ItineraryAction) AllowBookHoldNull(cancellationDeadline utils.NullTime) bool {
	return cancellationDeadline.Valid && m.AllowBookHold(time.Now(), cancellationDeadline.Time)
}

func (m *ItineraryAction) AllowBookHold(currentTime, cancellationDeadline time.Time) bool {

	//c := cancellationDeadline.Add(-time.Hour * time.Duration(24*5))
	c := cancellationDeadline.Add(-time.Hour * time.Duration(HoursToHoldDeadline))

	if currentTime.Before(c) {
		return true
	}

	return false
}

func (m *ItineraryAction) CheckHoldDeadline(currentTime, holdAt time.Time) bool {

	h := holdAt.Add(time.Duration(HoursToPay) * time.Hour)

	if h.Before(currentTime) {
		return true
	}

	return false
}

func (m *ItineraryAction) CalculatePayDeadline(profileId int, holdAt utils.NullTime) string {

	if holdAt.Valid {

		return utils.GetLocalProfileTime(profileId, holdAt.Time.Add(time.Hour*time.Duration(HoursToPayDisplay))).Format(utils.LayoutYYYYMMDD)
	}

	return ""
}

func (m *ItineraryAction) CreateItineraryHold(itineraryRequest *repository.ItineraryCreationRequest) *model.ItineraryConfirmation {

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

	itineraryConfirmation := m.HoldItinerary(confirmationRequest)

	return itineraryConfirmation
}

func (m *ItineraryAction) AddBookingHoldToItinerary(itineraryRequest *repository.ItineraryCreationRequest) (*repository.Itinerary, error) {

	fmt.Printf("booking hold itinerary request   %v\n", *itineraryRequest)

	itineraryRecord := m.BookingItineraryRepository.Get(itineraryRequest.Itinerary.Id)

	itineraryRequest.BookingRequest.ItineraryId = itineraryRecord.Id
	itineraryRequest.BookingRequest.BookingGroupCode = itineraryRecord.Code

	booking := m.CreateBooking(itineraryRequest.BookingRequest)

	err := m.RefreshBooking(booking)

	if err != nil {

		// set booking in deleted ( or failed ) status

		return nil, err
	}

	m.RefreshItineraryByItineraryId(itineraryRequest.Itinerary.Id)

	itinerary := m.GetItinerary(itineraryRequest.Itinerary.Id)

	itinerary = m.RecalculateItinerary(itinerary)

	//itinerary.TotalChargeAmount = itinerary.Total
	m.SaveItinerary(itinerary)

	currentTime := time.Now()

	if !itinerary.CancellationDeadline.Valid {

		return nil, errors.New("Unfortunately we have been unable to hold this booking. Please try again or call us and we’ll help you out.")
	}

	if itinerary.CancellationDeadline.Time.Add(-time.Hour * time.Duration(HoursPriorDeadline)).Before(currentTime) {

		return nil, errors.New("It is too close to Cancellation Deadline.")
	}

	//itinerary = m.RecalculateItinerary(itinerary)

	hbeBookingRequest := m.GenerateHbeBookingRequest(booking)

	response := m.HbeClient.SendBookingRequest(hbeBookingRequest)

	if response != nil && response.BookingStatus == models.BookingStatusConfirmedEnum {

		m.ProcessHoldBooking(booking, response)

		m.EventAction.RaiseEvent(
			&events.BookingHoldConfirmationEvent{
				BookingId:         booking.BookingId,
				RequestedByUserId: itineraryRequest.UserId,
			},
		)

	} else {

		m.ProcessFailToHoldBooking(false, booking, itineraryRequest.UserId)
	}

	return itinerary, nil
}

func (m *ItineraryAction) HoldItinerary(itineraryRequest *repository.ItineraryRequest) *model.ItineraryConfirmation {
	m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary hold",
		fmt.Sprintf("Itinerary HoldItinerary: %v \n", itineraryRequest),
	)

	//itinerary := m.LoadItinerary(itineraryRequest.ItineraryId)
	itinerary := m.PreConfirmItinerary(itineraryRequest.ItineraryId)

	// bookings
	From(itinerary.Bookings).Where(func(i interface{}) bool {

		return (i.(*repository.Booking).Status == repository.BookingStatusItineraryDraft || i.(*repository.Booking).Status == repository.BookingStatusItineraryCustomerSubmitedSelection)

	}).ToSlice(&itinerary.Bookings)

	// sort bookings - low price first
	From(itinerary.Bookings).OrderBy(func(booking interface{}) interface{} {
		return booking.(*repository.Booking).ProviderTotal
	}).ToSlice(&itinerary.Bookings)

	//transfers
	From(itinerary.TransferBookings).Where(func(i interface{}) bool {

		return (i.(*repository.TransferBooking).Status == repository.BookingStatusItineraryDraft || i.(*repository.TransferBooking).Status == repository.BookingStatusItineraryCustomerSubmitedSelection)

	}).ToSlice(&itinerary.TransferBookings)

	//attractions
	From(itinerary.AttractionBookings).Where(func(i interface{}) bool {

		return (i.(*repository.Booking).Status == repository.BookingStatusItineraryDraft || i.(*repository.Booking).Status == repository.BookingStatusItineraryCustomerSubmitedSelection)

	}).ToSlice(&itinerary.AttractionBookings)

	//car rentals
	From(itinerary.CarRentalBookings).Where(func(i interface{}) bool {

		return (i.(*repository.Booking).Status == repository.BookingStatusItineraryDraft || i.(*repository.Booking).Status == repository.BookingStatusItineraryCustomerSubmitedSelection)

	}).ToSlice(&itinerary.CarRentalBookings)

	//multitours
	From(itinerary.MultiTourBookings).Where(func(i interface{}) bool {

		return (i.(*repository.Booking).Status == repository.BookingStatusItineraryDraft || i.(*repository.Booking).Status == repository.BookingStatusItineraryCustomerSubmitedSelection)

	}).ToSlice(&itinerary.MultiTourBookings)

	deadLine := itinerary.CancellationDeadline

	if deadLine.Valid && len(itinerary.MultiTourBookings) > 0 {
		deadLine.Time.AddDate(0, 0, MULTITOUR_DEPOSIT_DAYS)
	}

	if !m.AllowBookHoldNull(deadLine) {

		itineraryConfirmation := &model.ItineraryConfirmation{
			ItineraryCode: itinerary.Code,
			Bookings:      []*model.BookingConfirmation{},
		}

		itineraryConfirmation.Status = "Error"
		itineraryConfirmation.ErrorMessage = "Itinerary is too close to Cancellation Deadline."

		return itineraryConfirmation
	}

	var wg sync.WaitGroup
	refundableBookingResponses := []*BookingResponse{}

	for _, booking := range itinerary.Bookings {

		m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary hold A:",
			fmt.Sprintf("Itinerary hold A: %s   \n", itinerary.Code),
		)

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
						fmt.Sprintf("Booking to Hold HBE Request Error %d", bookingLocal.BookingId),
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
					repository.ProviderLogType_PriceCheckFailedHoldRequest,
					strconv.Itoa(bookingLocal.BookingId),
					refreshErr.Error())

				refundableBookingResponses[index].HbeResponse = &models.BookingResponse{
					BookingStatus: models.BookingStatusFailedRestartEnum,
				}

				return

			} else if infoText != "" {

				m.ProviderlogRepository.CreateLogRecord(
					bookingLocal.ProviderId,
					repository.ProviderLogType_PriceCheckFailedHoldRequest,
					strconv.Itoa(bookingLocal.BookingId),
					infoText)
			}

			hbeBookingRequest := m.GenerateHbeBookingRequest(refreshBooking)

			if hbeBookingRequest == nil {

				m.Context.Log.LogEvent(utils.EventTypeError,
					fmt.Sprintf("Booking to Hold HBE Request EMPTY Request Error %d", bookingLocal.BookingId),
					"",
				)

				refundableBookingResponses[index].HbeResponse = &models.BookingResponse{
					BookingStatus: models.BookingStatusFailedRestartEnum,
				}

				return
			}

			refundableBookingResponses[index].HbeResponse = m.HbeClient.SendBookingRequest(hbeBookingRequest)
			refundableBookingResponses[index].Booking = refreshBooking
		}()
	}

	var (
		transferConfirmations []*model.TransferBookingConfirmation
		allTransfersConfirmed bool = false
	)

	m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary hold T:",
		fmt.Sprintf("Itinerary hold T: %s   \n", itinerary.Code),
	)

	transferConfirmations, allTransfersConfirmed = m.BookTransfers(itinerary, repository.BookingStatusItineraryHold)

	var (
		attractionConfirmations []*model.AttractionBookingConfirmation
		allAttractionsConfirmed bool = false
	)

	attractionConfirmations, allAttractionsConfirmed = m.BookAttractions(itinerary, repository.BookingStatusItineraryHold)

	var (
		carrentalConfirmations []*model.CarRentalBookingConfirmation
		allCarRentalConfirmed  bool = false
	)

	carrentalConfirmations, allCarRentalConfirmed = m.BookCarRentals(itinerary, repository.BookingStatusItineraryHold)

	var (
		multitourConfirmations []*model.MultiTourBookingConfirmation
		allMultiToursConfirmed bool = false
	)

	multitourConfirmations, allMultiToursConfirmed = m.BookMultiTours(itinerary, repository.BookingStatusItineraryHold)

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

			m.ProcessHoldBooking(response.Booking, response.HbeResponse)

			//firstConfirmed = true
			continue

		} else {

			allConfirmed = false

			//m.ProcessFailToHoldBooking(itineraryRequest.CreateHold, response.Booking, itineraryRequest.UserId)

			failedToHoldBookingId = response.Booking.BookingId

			continue
		}
	}

	allBookingsConfirmed := allConfirmed

	/*
		var (
			transferConfirmations []*model.TransferBookingConfirmation
			allTransfersConfirmed bool = false
		)

		if allBookingsConfirmed {

			transferConfirmations, allTransfersConfirmed = m.BookTransfers(itinerary, repository.BookingStatusItineraryHold)
		}
	*/

	m.Context.Log.LogEvent(utils.EventTypeInfo1, "Itinerary hold B:",
		fmt.Sprintf("Itinerary hold B: %s   \n", itinerary.Code),
	)

	allConfirmed = allConfirmed && allTransfersConfirmed && allAttractionsConfirmed && allCarRentalConfirmed && allMultiToursConfirmed

	if allConfirmed {

		itinerary.Status = repository.ItineraryStatusHold
		itinerary.HoldAt = utils.NullTime{Valid: true, Time: time.Now().UTC()}

		if itineraryRequest.IsCustomerHold {
			itinerary.IsCustomerHold = itineraryRequest.IsCustomerHold
		}

		m.BookingItineraryRepository.Save(itinerary)

		for _, booking := range itinerary.Bookings {

			m.EventAction.RaiseEvent(
				&events.BookingHoldConfirmationEvent{
					BookingId:         booking.BookingId,
					RequestedByUserId: itineraryRequest.UserId,
				},
			)
		}

		for _, transferBooking := range itinerary.TransferBookings {
			m.EventAction.RaiseEvent(
				&events.TransferBookingHoldConfirmationEvent{
					TransferBookingId: transferBooking.Id,
					RequestedByUserId: itineraryRequest.UserId,
				},
			)
		}

		for _, booking := range itinerary.AttractionBookings {

			m.EventAction.RaiseEvent(
				&events.AttractionBookingHoldConfirmationEvent{
					AttractionBookingId: booking.BookingId,
					RequestedByUserId:   itineraryRequest.UserId,
				},
			)
		}

		for _, booking := range itinerary.CarRentalBookings {

			m.EventAction.RaiseEvent(
				&events.CarRentalBookingHoldConfirmationEvent{
					CarRentalBookingId: booking.BookingId,
					RequestedByUserId:  itineraryRequest.UserId,
				},
			)
		}

		for _, booking := range itinerary.MultiTourBookings {

			m.EventAction.RaiseEvent(
				&events.MultiTourBookingHoldConfirmationEvent{
					MultiTourBookingId: booking.BookingId,
					RequestedByUserId:  itineraryRequest.UserId,
				},
			)
		}
	} else {

		itinerary.Status = repository.ItineraryStatusNew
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

				if transferConfirmation.BookingResult != nil && transferConfirmation.BookingResult.Error != "" {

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

	{
		itinerary = m.GetItinerary(itinerary.Id)
		itinerary = m.RecalculateItinerary(itinerary)
		m.SaveItinerary(itinerary)
	}

	itinerary = m.LoadConfirmedItinerary(itinerary.Id)

	itineraryConfirmation := m.GenerateItineraryConfirmation(false, true, itineraryRequest.CreateHold, itinerary)

	return itineraryConfirmation

}

func (m *ItineraryAction) ProcessHoldBooking(booking *repository.Booking, hbeResponse *models.BookingResponse) {

	booking.Status = repository.BookingStatusItineraryHold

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

	//fmt.Printf("Processed Hold Booking loyalty scope %d /n", booking.BookingId)
	//m.BookingAction.PreserveBookingLoyaltyScope(&model.BookingScopeRequest{BookingIds: []int{booking.BookingId}})
}

func (m *ItineraryAction) ProcessFailToHoldBooking(createHold bool, booking *repository.Booking, requestedByUserId int) {

	booking.Status = repository.BookingStatusNew

	m.BookingRepository.Save(booking)

	fmt.Printf("Failed to Hold booking %d \n", booking.BookingId)

	// send email that booking hold failed and it went to NEW

	var message string

	if createHold {
		message = fmt.Sprintf("Failed to create a Held, booking %d - No Action Is Required \n", booking.BookingId)
	} else {
		message = fmt.Sprintf("Failed to Hold Itinerary, booking %d - Action Is Required \n", booking.BookingId)
	}

	//CreateHold

	m.EventAction.RaiseEvent(
		&events.BookingFailedEvent{
			BookingId:         booking.BookingId,
			RequestedByUserId: requestedByUserId,
			Message:           message,
		},
	)

	// send email to admin about booking in New
}
