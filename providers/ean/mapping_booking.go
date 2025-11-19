package ean

import (
	"fmt"
	"roomres/hbemodels/models"
	"strconv"
)

func mapping_hbe_bookingrequest(settings *EanClientSettings, hbeBookingRequest *models.BookingRequest, bookingRequest *BookingRequest) {

	//data, _ := json.Marshal(hbeBookingRequest)
	//fmt.Printf("\n HBE Booking Request   %s", string(data))

	mapping_hbe_bookingrequest_to_basehotelrequest(hbeBookingRequest, &bookingRequest.BaseHotelRequest)

	bookingRequest.CheckAvailability = false

	roomId, rateCode := UnMarshallRoomRef(hbeBookingRequest.Hotel.Rooms[0].Ref)

	bookingRequest.HotelId = hbeBookingRequest.Hotel.HotelId
	bookingRequest.SupplierType = "E"
	bookingRequest.RateKey = ""
	bookingRequest.RoomTypeCode = strconv.FormatInt(roomId, 10)
	bookingRequest.RateCode = strconv.FormatInt(rateCode, 10)
	bookingRequest.AffiliateConfirmationId = ""
	bookingRequest.ChargeableRate = fmt.Sprintf("%.3f", hbeBookingRequest.Total)
	bookingRequest.SendReservationEmail = false
	bookingRequest.Email = hbeBookingRequest.Customer.Email
	bookingRequest.FirstName = hbeBookingRequest.Customer.FirstName
	bookingRequest.LastName = hbeBookingRequest.Customer.LastName

	bookingRequest.HomePhone = hbeBookingRequest.Customer.PhoneNumber

	bookingRequest.CreditCardType = settings.CreditCardType
	bookingRequest.CreditCardNumber = settings.CreditCardNumber
	bookingRequest.CreditCardIdentifier = settings.CreditCardIdentifier
	bookingRequest.CreditCardExpirationMonth = settings.CreditCardExpirationMonth
	bookingRequest.CreditCardExpirationYear = settings.CreditCardExpirationYear
	bookingRequest.Address1 = settings.Address1
	bookingRequest.City = settings.City
	bookingRequest.StateProvinceCode = settings.StateProvinceCode
	bookingRequest.CountryCode = settings.CountryCode
	bookingRequest.PostalCode = settings.PostalCode

	for _, hbeRoom := range hbeBookingRequest.Hotel.Rooms {

		room := &BookingRoomRequest{}

		room.Adults = hbeRoom.Adults
		room.Children = hbeRoom.Children
		room.BedTypeId = hbeRoom.BedTypeId

		room.RoomGuest = &RoomGuest{FirstName: hbeRoom.Guests[0].FirstName, LastName: hbeRoom.Guests[0].LastName}

		for _, guest := range hbeRoom.Guests {

			if !guest.IsAdult {
				room.ChildAges = append(room.ChildAges, guest.Age)
			}
		}

		bookingRequest.Rooms = append(bookingRequest.Rooms, room)
	}

}

func mapping_hbe_bookingrequest_to_hotelavailabilityrequest(hbeBookingRequest *models.BookingRequest, hotelAvailabilityRequest *HotelRoomAvailabilityRequest) {

	mapping_hbe_bookingrequest_to_basehotelrequest(hbeBookingRequest, &hotelAvailabilityRequest.BaseHotelRequest)

	hotelAvailabilityRequest.HotelId = hbeBookingRequest.Hotel.HotelId
}

func mapping_hbe_bookingrequest_to_basehotelrequest(hbeBookingRequest *models.BookingRequest, baseHotelRequest *BaseHotelRequest) {

	baseHotelRequest.CheckIn, _ = GetDateFromISOString(hbeBookingRequest.CheckIn)
	baseHotelRequest.CheckOut, _ = GetDateFromISOString(hbeBookingRequest.CheckOut)
	baseHotelRequest.IsPackage = hbeBookingRequest.ProviderId == EanPackageProviderId

	baseHotelRequest.SpecificRoomRefs = []string{hbeBookingRequest.Hotel.Rooms[0].Ref}
	baseHotelRequest.CheckAvailability = true

	baseHotelRequest.MinorRev = "30"
	//searchRequest.CurrencyCode = hotelSearchRequest.CurrencyCode
	baseHotelRequest.ApiExperience = "PARTNER_AFFILIATE"

	for _, hbeRequestedRoom := range hbeBookingRequest.Hotel.Rooms {

		paxes := []int{hbeRequestedRoom.Adults}

		for _, childAge := range hbeRequestedRoom.Guests {
			paxes = append(paxes, childAge.Age)
		}

		baseHotelRequest.RequestedRooms = append(baseHotelRequest.RequestedRooms, paxes)
	}

}
