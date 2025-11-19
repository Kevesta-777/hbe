package action

import (
	"fmt"
	"roomres/events"
	"roomres/repository"
)

func (m *ItineraryAction) ConfirmBNPLRequestedMethodPOABookings(currentDate string) error {
	ItineraryList := m.BookingItineraryRepository.GetBnplItineraryList(currentDate)
	for i, item := range ItineraryList {
		BookingList := m.BookingRepository.GetBnplBookingList(currentDate, item.Id)
		err := m.BookingItineraryRepository.UpdateBnplBookingIsNotConfirmed(currentDate, item.Id, BookingList)
		if err != nil {
			return err
		}

		fmt.Println("bookings list ", i, item.Code, len(BookingList), BookingList)

		agency := m.AgencyRepository.Get(item.AgencyId)

		if agency.SettingsAutoBNPLPOAConfirmationInvoice() {

			for _, bookingItem := range BookingList {

				fmt.Println("invocie email ", bookingItem.BookingId)

				if bookingItem.ProductTypeId == repository.ProductTypeIdHotel {
					m.EventAction.RaiseEvent(
						&events.BookingConfirmationEvent{
							BookingId:         bookingItem.BookingId,
							RequestedByUserId: bookingItem.UserId,
						},
					)
					/*if bookingItem.ProviderId == models.DirectSupplier {
						m.EmailAction.SendEmailToArrivia(bookingItem.BookingId)
					}*/
				} else if bookingItem.ProductTypeId == repository.ProductTypeIdAttraction {
					m.EventAction.RaiseEvent(
						&events.AttractionBookingConfirmationEvent{
							AttractionBookingId: bookingItem.BookingId,
							RequestedByUserId:   bookingItem.UserId,
						},
					)
				} else if bookingItem.ProductTypeId == repository.ProductTypeIdTransfer {
					m.EventAction.RaiseEvent(
						&events.TransferBookingConfirmationEvent{
							TransferBookingId: bookingItem.BookingId,
							RequestedByUserId: bookingItem.UserId,
						},
					)
				} else if bookingItem.ProductTypeId == repository.ProductTypeIdMultiTour {
					m.EventAction.RaiseEvent(
						&events.MultiTourBookingConfirmationEvent{
							MultiTourBookingId: bookingItem.BookingId,
							RequestedByUserId:  bookingItem.UserId,
						},
					)
				} else if bookingItem.ProductTypeId == repository.ProductTypeIdCarRental {
					m.EventAction.RaiseEvent(
						&events.CarRentalBookingConfirmationEvent{
							CarRentalBookingId: bookingItem.BookingId,
							RequestedByUserId:  bookingItem.UserId,
						},
					)
				}
			}
		}

		break
	}
	return nil
}
