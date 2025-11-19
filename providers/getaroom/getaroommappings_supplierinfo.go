package getaroom

import (
	"roomres/hbemodels/models"
	"roomres/utils"
)

func mapping_bookinginfo_to_hbe(itineraryInfo *ItineraryInfo, hbeBookingInfo *models.BookingInfoResponse) {

	if len(itineraryInfo.Reservations) == 0 {
		return
	}

	reservation := itineraryInfo.Reservations[0]

	hbeBookingInfo.HotelSupplierId = reservation.PropertyUuid
	hbeBookingInfo.Hotel = reservation.PropertyName

	if reservation.PropertyAddress != nil {

		hbeBookingInfo.Country = reservation.PropertyAddress.CountryCode
		hbeBookingInfo.City = reservation.PropertyAddress.Locality
	}

	hbeBookingInfo.BookingId = reservation.ReservationToken

	if itineraryInfo.CustomFields != nil {
		//where is internal booking id
		//itineraryInfo.CustomFields.Confirmation
	}

	hbeBookingInfo.BookingUrl = GenerateBookingUrl(reservation.ReservationToken)

	hbeBookingInfo.CancellationId = reservation.CancellationCode
	hbeBookingInfo.Status = reservation.Status
	hbeBookingInfo.CheckIn = reservation.CheckIn
	hbeBookingInfo.CheckOut = reservation.CheckOut

	hbeBookingInfo.RoomType = reservation.RoomTypeTitle
	hbeBookingInfo.RoomsNo = len(reservation.Rooms)

	hbeBookingInfo.RatePlan = reservation.RatePlanCode

	if reservation.Status == "cancelled" {
		hbeBookingInfo.TotalAmount = reservation.CancellationFee
	} else {
		hbeBookingInfo.TotalAmount = utils.ConvertStringToFloat32(reservation.Total)
	}

	hbeBookingInfo.Fee = utils.ConvertStringToFloat32(reservation.Fees)
	hbeBookingInfo.Tax = utils.ConvertStringToFloat32(reservation.Tax)

	if len(reservation.Rooms) > 0 {

		for i, room := range reservation.Rooms {

			hbeBookingInfo.Guests = append(hbeBookingInfo.Guests, &models.Guest{
				FirstName:          room.FirstName,
				LastName:           room.LastName,
				IsAdult:            true,
				Primary:            true,
				OriginalOrderIndex: i,
			})
		}

		hbeBookingInfo.Contact = hbeBookingInfo.Guests[0]

		hbeBookingInfo.PaxInfo = &models.PaxInfo{
			RoomCount: len(reservation.Rooms),
			Adults:    reservation.Rooms[0].Adults,
			Children:  reservation.Rooms[0].Children,
		}

	}
}
