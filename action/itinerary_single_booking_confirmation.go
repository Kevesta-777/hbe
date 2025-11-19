package action

import (
	"fmt"
	"roomres/hbemodels/models"
	"roomres/repository"
	"roomres/utils"
	"sync"

	"github.com/go-errors/errors"
)

func (m *ItineraryAction) ConfirmSingleBooking(bookingRequest *repository.ConfirmSingleBookingRequest) *models.BookingResponse {

	fmt.Printf("Booking confirmation: %v \n", bookingRequest)
	booking := m.BookingRepository.Get(bookingRequest.BookingId)
	m.PopulateProfileCurrency(booking)
	if booking.ProviderBookingRef != "" {
		//already booked
		return nil
	}
	// if booking.Status != repository.BookingStatusItineraryDraft && booking.Status != repository.BookingStatusNew {
	// 	return nil
	// }

	var hbeResponse *models.BookingResponse
	if !booking.IsNonRefundable() {
		var wg sync.WaitGroup
		wg.Add(1)

		hbeBookingRequest := m.GenerateHbeBookingRequest(booking)

		if hbeBookingRequest == nil {
			return nil
		}

		go func() {

			bookingLocal := booking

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

			hbeResponse = m.HbeClient.SendBookingRequest(hbeBookingRequest)
		}()

		wg.Wait()

		if hbeResponse != nil && hbeResponse.BookingStatus == models.BookingStatusConfirmedEnum {
			m.ProcessConfirmedBooking(repository.BookingStatusConfirmed, booking, hbeResponse)
		} else {
			m.ProcessNotConfirmedBooking(repository.BookingStatusNew, booking, bookingRequest.UserId)
		}
	} else {
		hbeBookingRequest := m.GenerateHbeBookingRequest(booking)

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

				hbeResponse = m.HbeClient.SendBookingRequest(hbeBookingRequest)
			}()
		}

		if hbeResponse == nil || hbeResponse.BookingStatus != models.BookingStatusConfirmedEnum {
			m.ProcessNotConfirmedBooking(repository.BookingStatusNew, booking, bookingRequest.UserId)
		} else {
			m.ProcessConfirmedBooking(repository.BookingStatusConfirmed, booking, hbeResponse)
		}
	}

	// if hbeResponse == nil || hbeResponse.BookingStatus != common.BookingStatusConfirmedEnum {
	// 	m.EventAction.RaiseEvent(
	// 		&events.BookingConfirmationEvent{
	// 			BookingId:         booking.BookingId,
	// 			RequestedByUserId: bookingRequest.UserId,
	// 		},
	// 	)
	// }

	//check bookings and update itinerary status
	allConfirmed := true
	allCancelled := true
	itinerary := m.GetItinerary(bookingRequest.ItineraryId)
	for _, booking := range itinerary.Bookings {
		if booking.Status != repository.BookingStatusConfirmed {
			allConfirmed = false
		}
		if booking.Status != repository.BookingStatusCancelled {
			allCancelled = false
		}
	}

	for _, booking := range itinerary.TransferBookings {
		if booking.Status != repository.BookingStatusConfirmed {
			allConfirmed = false
		}
		if booking.Status != repository.BookingStatusCancelled {
			allCancelled = false
		}
	}

	for _, booking := range itinerary.AttractionBookings {
		if booking.Status != repository.BookingStatusConfirmed {
			allConfirmed = false
		}
		if booking.Status != repository.BookingStatusCancelled {
			allCancelled = false
		}
	}

	for _, booking := range itinerary.CarRentalBookings {
		if booking.Status != repository.BookingStatusConfirmed {
			allConfirmed = false
		}
		if booking.Status != repository.BookingStatusCancelled {
			allCancelled = false
		}
	}

	if allConfirmed {
		itinerary.Status = repository.ItineraryStatusConfirmed
		m.BookingItineraryRepository.Save(itinerary)
	} else if allCancelled {
		itinerary.Status = repository.ItineraryStatusCancelled
		m.BookingItineraryRepository.Save(itinerary)
	}

	return hbeResponse
}
