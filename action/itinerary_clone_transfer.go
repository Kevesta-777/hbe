package action

import (
	"encoding/json"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *ItineraryAction) CloneItineraryTransfers(itinerary *repository.Itinerary, request *model.ItineraryCloneRequest) bool {

	if request.Transfers != nil {
		for _, transferBooking := range itinerary.TransferBookings {
			oldId := transferBooking.Id
			var bookingContact *model.BookingContact = nil
			for _, temp := range request.Transfers {
				if temp.Id == oldId {
					bookingContact = temp
					break
				}
			}

			if bookingContact == nil {
				return false
			}

			transferBooking.Id = 0
			transferBooking.OriginalBookingId.Valid = true
			transferBooking.OriginalBookingId.Int64 = int64(oldId)
			transferBooking.UserId = m.Context.User.Id
			transferBooking.AgencyId = m.Context.Agency.Id
			transferBooking.ProfileId = m.Context.Profile.Id
			transferBooking.AffiliateProfileId = m.Context.Agency.AffiliateProfileId
			transferBooking.ItineraryId = itinerary.Id
			transferBooking.ItineraryCode = itinerary.Code
			transferBooking.Status = 100
			transferBooking.Firstname = bookingContact.Guests[0].FirstName
			transferBooking.Lastname = bookingContact.Guests[0].LastName
			transferBooking.Telephone = bookingContact.Guests[0].MobileNumber
			transferBooking.Email = bookingContact.Guests[0].Email
			transferBooking.BookingReference = ""

			transferBooking.PaidAt = utils.NullTime{Valid: false}
			transferBooking.PaymentRef = ""

			pickupOneway, _ := time.Parse("2006-01-02T15:04:05", bookingContact.PickupOneway)
			transferBooking.PickupOneway = pickupOneway

			transferBookingDetail := &model.TransferDetails{}
			err := json.Unmarshal([]byte(transferBooking.DetailsJson), &transferBookingDetail)
			if err == nil {

				transferBookingDetail.BookingRequest.PickupOneway = bookingContact.PickupOneway

				contact := transferBookingDetail.BookingRequest.Request.Contact
				contact.Firstname = bookingContact.Guests[0].FirstName
				contact.Lastname = bookingContact.Guests[0].LastName
				contact.Telephone = bookingContact.Guests[0].MobileNumber
				contact.Email = bookingContact.Guests[0].Email
				transfer := transferBookingDetail.BookingRequest.Request.Transfers[0]
				if transfer.FromDetails.Flight != nil {
					transfer.FromDetails.Flight.ArrivalDateTime = bookingContact.PickupTime
					if bookingContact.FlightNumber != "" {
						transfer.FromDetails.Flight.FlightNumber = bookingContact.FlightNumber
					}
				} else if transfer.FromDetails.Cruise != nil {
					transfer.FromDetails.Cruise.ArrivalDateTime = bookingContact.PickupTime
				} else if transfer.FromDetails.Accommodation != nil {
					transfer.FromDetails.Accommodation.PickupDateTime = bookingContact.PickupTime
				}

				if transfer.ToDetails.Flight != nil {
					if bookingContact.FlightNumber != "" {
						transfer.ToDetails.Flight.FlightNumber = bookingContact.FlightNumber
					}

					if bookingContact.DepartureTime != "" {
						transfer.ToDetails.Flight.DepartureDateTime = bookingContact.DepartureTime
					} else {
						transfer.ToDetails.Flight.DepartureDateTime = pickupOneway.Add(time.Duration(transfer.TransferTime+150) * time.Minute).Format("2006-01-02T15:04:05")
					}
				} else if transfer.ToDetails.Cruise != nil {
					if bookingContact.DepartureTime != "" {
						transfer.ToDetails.Cruise.DepartureDateTime = bookingContact.DepartureTime
					} else {
						transfer.ToDetails.Cruise.DepartureDateTime = pickupOneway.Add(time.Duration(transfer.TransferTime+150) * time.Minute).Format("2006-01-02T15:04:05")
					}
				}
				detailsJson, _ := json.Marshal(transferBookingDetail)
				transferBooking.DetailsJson = string(detailsJson)
			}

			//create transfer booking
			m.TransferBookingRepository.Save(transferBooking)
		}
	}

	return true
}
