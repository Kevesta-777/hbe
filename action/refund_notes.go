package action

import (
	"fmt"
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *RefundAction) AddRefundNotes(bookingId int, note string) {

	booking := m.BookingRepository.Get(bookingId)

	userName := fmt.Sprintf("%s %s", m.Context.User.FirstName, m.Context.User.LastName)

	bookingNote := utils.GenerateBookingNote(utils.GetLocalCompanyTime(time.Now().UTC()), userName, note)

	booking.BookingDetails.Notes = utils.AppendBookingNote(booking.BookingDetails.Notes, []string{bookingNote})

	m.BookingRepository.UpdateBookingDetails(repository.BookingDetailsUpdateFlagNotes, bookingId, booking.BookingDetails)
}
