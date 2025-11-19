package action

import (
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
)

func (m *ItineraryAction) CloneItineraryHotels(itinerary *repository.Itinerary, request *model.ItineraryCloneRequest, firstName, lastName string) bool {

	if request.Bookings != nil {
		for _, booking := range itinerary.Bookings {
			oldId := booking.BookingId
			var bookingContact *model.BookingContact = nil
			for _, temp := range request.Bookings {
				if temp.Id == oldId {
					bookingContact = temp
					break
				}
			}

			if bookingContact == nil {
				return false
			}

			booking.BookingId = 0
			booking.OriginalBookingId.Valid = true
			booking.OriginalBookingId.Int64 = int64(oldId)
			booking.UserId = m.Context.User.Id
			booking.AgencyId = m.Context.Agency.Id
			booking.ProfileId = m.Context.Profile.Id
			booking.AffiliateProfileId = m.Context.Agency.AffiliateProfileId
			booking.ItineraryId = itinerary.Id
			booking.BookingGroupCode = itinerary.Code
			booking.CustomerName = firstName + " " + lastName
			booking.Email = m.Context.Agency.Email
			booking.Status = 100
			booking.ProviderBookingRef = ""
			booking.ActionId = ""

			booking.PaidAt = utils.NullTime{Valid: false}
			booking.PaymentRef = ""

			//set lead contact
			booking.BookingDetails.Firstname = firstName
			booking.BookingDetails.Lastname = lastName
			// booking.BookingDetails.BookingEmail = bookingContact.Rooms[0].Guests[0].Email

			//set guests
			for idx, room := range booking.BookingDetails.Rooms {
				if len(bookingContact.Rooms) > idx {
					roomGuests := bookingContact.Rooms[idx]
					room.Phone = roomGuests.MobileNumber

					for guestIdx, guest := range room.Guests {
						if len(roomGuests.Guests) > guestIdx {
							roomGuest := roomGuests.Guests[guestIdx]
							guest.FirstName = roomGuest.FirstName
							guest.LastName = roomGuest.LastName
							guest.Age = roomGuest.Age
							guest.Title = roomGuest.Title
							guest.CountryResidenceCode = roomGuest.CountryResidenceCode
							guest.CountryNationalityCode = roomGuest.CountryCode
						}
					}
				}
			}

			//create hotel booking
			m.BookingRepository.Save(booking)
		}
	}

	return true
}
