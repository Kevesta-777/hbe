package action

import (
	"fmt"
	"roomres/model"
)

func (m *BookingAction) UpdateAttractionCustomerInfo(request *model.AttractionCustomerInfoUpdateRequest) *model.AttractionCustomerInfoUpdateResponse {

	bookingId := request.BookingId
	guests := request.Paxes
	booking := m.BookingRepository.Get(bookingId)

	firstName := guests[0].Firstname
	lastName := guests[0].Lastname
	email := request.Email
	mobileNumber := request.Phone

	activityDb, _ := model.NewAttractionBookingDbFromBooking(booking)

	booking.CustomerName = fmt.Sprintf("%s %s", firstName, lastName)
	bookingRequest := activityDb.Details.BookingRequest
	bookingRequest.Email = email
	bookingRequest.Phone = mobileNumber
	bookingRequest.Paxes = request.Paxes

	for _, oldAnswer := range bookingRequest.Answers {
		var newAnswer *model.Answer = nil
		for _, answer := range request.Answers {
			if answer.Question == oldAnswer.Question.Text {
				newAnswer = answer
				break
			}
		}

		if newAnswer != nil {
			oldAnswer.Answer = newAnswer.Answer
			oldAnswer.Question.Answer = newAnswer.Answer
		}
	}

	activityDb.Details.BookingRequest.Email = email
	activityDb.Details.BookingRequest.Phone = mobileNumber

	activityDb.UpdateAttractionDetailsBookingData()

	m.BookingRepository.Save(booking)
	return &model.AttractionCustomerInfoUpdateResponse{
		ReturnCode: 1,
	}
}
