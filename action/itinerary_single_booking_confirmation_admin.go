package action

import (
	"fmt"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"sync"

	"github.com/go-errors/errors"
)

func (m *ItineraryAction) ConfirmSingleHotelBooking(bookingRequest *repository.ConfirmSingleBookingRequest, booking *repository.Booking) {
	m.PopulateProfileCurrency(booking)
	if booking.ProviderBookingRef != "" {
		//already booked
		return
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
			return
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
}

func (m *ItineraryAction) ConfirmSingleTransferBooking(bookingRequest *repository.ConfirmSingleBookingRequest) {
	fmt.Printf("Booking confirmation: %v \n", bookingRequest)
	booking := m.TransferBookingRepository.Get(bookingRequest.BookingId)
	bookingData := m.BookingRepository.Get(bookingRequest.BookingId)

	if booking.BookingReference != "" {
		return
	}

	if bookingData.ProviderBookingRef != "" {
		return
	}

	m.TransferAction.ConfirmTransfer(booking)
}

func (m *ItineraryAction) ConfirmSingleAttractionBooking(bookingRequest *repository.ConfirmSingleBookingRequest, booking *repository.Booking) {
	fmt.Printf("Booking confirmation: %v \n", bookingRequest)

	if booking.Status != repository.BookingStatusItineraryDraft && booking.Status != repository.BookingStatusNew {
		return
	}

	if booking.ProviderBookingRef != "" {
		return
	}

	attractionBookingDb, err := model.NewAttractionBookingDbFromBooking(booking)

	if err != nil || attractionBookingDb.Details.BookingRequest == nil {
		return
	}

	m.AttractionAction.ConfirmAttraction(attractionBookingDb)
}

func (m *ItineraryAction) ConfirmSingleCarRentalBooking(bookingRequest *repository.ConfirmSingleBookingRequest, booking *repository.Booking) {
	fmt.Printf("Booking confirmation: %v \n", bookingRequest)

	if booking.Status != repository.BookingStatusItineraryDraft && booking.Status != repository.BookingStatusNew {
		return
	}

	if booking.ProviderBookingRef != "" {
		return
	}

	carRentalBookingDb, err := model.NewCarRentalBookingDbFromBooking(booking)

	if err != nil || carRentalBookingDb.Details.BookingRequest == nil {
		return
	}

	m.CarRentalAction.ConfirmCarRental(carRentalBookingDb)
}

func (m *ItineraryAction) ConfirmSingleBookingByAdmin(bookingRequest *repository.ConfirmSingleBookingRequest) *models.BookingResponse {

	fmt.Printf("Booking confirmation: %v \n", bookingRequest)

	booking := m.BookingRepository.Get(bookingRequest.BookingId)
	if booking.ProductTypeId == 1 {
		m.ConfirmSingleHotelBooking(bookingRequest, booking)
	} else if booking.ProductTypeId == 2 {
		m.ConfirmSingleTransferBooking(bookingRequest)
	} else if booking.ProductTypeId == 3 {
		m.ConfirmSingleAttractionBooking(bookingRequest, booking)
	} else if booking.ProductTypeId == 4 {
		m.ConfirmSingleCarRentalBooking(bookingRequest, booking)
	}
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

	booking = m.BookingRepository.Get(bookingRequest.BookingId)

	return &models.BookingResponse{
		BookingStatus: booking.Status,
	}
}
