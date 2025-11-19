package action

import (
	"fmt"
	"roomres/model"
	"roomres/model/attraction"
	"roomres/repository"
	"roomres/utils"
)

func (m *ItineraryAction) CloneItineraryAttractions(itinerary *repository.Itinerary, request *model.ItineraryCloneRequest) bool {

	if request.Attractions != nil {

		for _, booking := range itinerary.AttractionBookings {

			oldId := booking.BookingId
			var bookingContact *model.BookingContact = nil
			for _, temp := range request.Attractions {
				if temp.Id == oldId {
					bookingContact = temp
					break
				}
			}

			if bookingContact == nil ||
				bookingContact.AttractionToClone == nil ||
				len(bookingContact.AttractionToClone.Paxes) == 0 {
				return false
			}

			activityDb, err := model.NewAttractionBookingDbFromBooking(booking)

			if err != nil {
				return false
			}

			mainPax := bookingContact.AttractionToClone.Paxes[0]

			booking.BookingId = 0
			booking.OriginalBookingId.Valid = true
			booking.OriginalBookingId.Int64 = int64(oldId)
			booking.UserId = m.Context.User.Id
			booking.AgencyId = m.Context.Agency.Id
			booking.ProfileId = m.Context.Profile.Id
			booking.AffiliateProfileId = m.Context.Agency.AffiliateProfileId
			booking.ItineraryId = itinerary.Id
			activityDb.Details.BookingRequest.ItineraryId = itinerary.Id
			booking.BookingGroupCode = itinerary.Code
			booking.CustomerName = fmt.Sprintf("%s %s", mainPax.FirstName, mainPax.LastName)
			booking.Email = m.Context.Agency.Email
			booking.Status = 100
			booking.ProviderBookingRef = ""

			booking.PaidAt = utils.NullTime{Valid: false}
			booking.PaymentRef = ""

			paxRequests := []*model.PaxRequest{}

			for _, pax := range bookingContact.AttractionToClone.Paxes {
				paxRequests = append(paxRequests, &model.PaxRequest{
					Age:       pax.Age,
					Firstname: pax.FirstName,
					Lastname:  pax.LastName,
					Type:      pax.Type,
				})
			}

			answers := []*attraction.Answer{}

			for _, question := range bookingContact.AttractionToClone.Questions {

				answers = append(answers, &attraction.Answer{
					Question: &attraction.Question{
						Code:     question.Code,
						Text:     question.Text,
						Required: true,
						Answer:   "",
					},
					Answer:   question.Answer,
				})
			}

			activityDb.Details.BookingRequest.Answers = answers
			activityDb.Details.BookingRequest.Paxes = paxRequests
			activityDb.Details.BookingRequest.Email = bookingContact.AttractionToClone.Email
			activityDb.Details.BookingRequest.Phone = bookingContact.AttractionToClone.Phone

			activityDb.Details.ConfirmationRequest = nil
			activityDb.Details.ConfirmationResponse = nil
			activityDb.Details.CancellationResponse = nil

			activityDb.UpdateAttractionDetailsBookingData()

			//create attraction booking
			m.BookingRepository.Save(booking)
		}

	}

	return true
}
