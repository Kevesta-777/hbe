package attraction

import (
	"fmt"
	"roomres/model"
	"roomres/model/attraction"
	"roomres/repository"
	"roomres/utils"
)

func (m *AttractionAction) UpdateNotesAndResetCommentsByActivityCodes(activityCodes []string, notes string) {

	bookings := m.BookingRepository.ListByProductTypeStatusCreatedDate(
		[]int{repository.ProductTypeIdAttraction},
		[]int{5,109, 104}, utils.GetCanonicDate("2020-01-01"), utils.GetCanonicDate("2021-11-01"))

	for _, booking := range bookings {

		attractionBooking, err := model.NewAttractionBookingDbFromBooking(booking)

		if err != nil {

			fmt.Println("booking id ", booking.BookingId, err)

			continue
		}

		found := false
		for _, code := range activityCodes {

			if code == attractionBooking.Details.ActivityDetail.Code {
				found = true
				break
			}
		}

		if !found {
			continue
		}

		fmt.Println("found", booking.BookingId, attractionBooking.Details.ActivityDetail.Code, attractionBooking.Details.ActivityDetail.Name)

		m.UpdateNotesAndResetComments(attractionBooking, notes)

		//break
	}

}


func (m *AttractionAction) UpdateNotesAndResetComments(attractionBooking *model.AttractionBookingDb, notes string) {

	attractionBooking.Details.ActivityDetail.Content.Description = notes


	if attractionBooking.Details.ConfirmationResponse != nil && attractionBooking.Details.ConfirmationResponse.Booking != nil {

		for _, activity := range attractionBooking.Details.ConfirmationResponse.Booking.Activities {

			activity.Comments = []*attraction.Comment2{}
		}
	}

	err := attractionBooking.UpdateAttractionDetailsBookingData()

	if err != nil {
		fmt.Println("attractionBooking.Details.ActivityDetail.Content.Description", attractionBooking.Booking.BookingId)
		return
	}

	m.BookingRepository.UpdateAttractionDetails(attractionBooking.Booking)

	fmt.Println("UpdateNotesAndResetComments - DONE", attractionBooking.Booking.BookingId)
}
