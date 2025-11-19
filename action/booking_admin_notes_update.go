package action

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *BookingAction) AddBookingNote(request *model.BookingAddNoteRequest) *model.BookingAddNoteResponse {

	var booking = m.BookingRepository.Get(request.BookingId)

	if booking == nil {
		return &model.BookingAddNoteResponse{ReturnCode: 0}
	}

	userName := fmt.Sprintf("%s %s", m.Context.User.FirstName, m.Context.User.LastName)

	note := utils.GenerateBookingNote(utils.GetLocalCompanyTime(time.Now().UTC()), userName, request.Note)

	booking.BookingDetails.Notes = utils.PrependBookingNote(booking.BookingDetails.Notes, []string{note})

	err := m.BookingRepository.UpdateBookingDetails(repository.BookingDetailsUpdateFlagNotes, booking.BookingId, booking.BookingDetails)

	if err != nil {
		return &model.BookingAddNoteResponse{ReturnCode: 0}
	}

	return &model.BookingAddNoteResponse{ReturnCode: 1}
}
