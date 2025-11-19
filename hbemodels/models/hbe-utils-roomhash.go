package models

func ApplyRoomRefHash(providerId int) bool {
	return providerId == JAC ||
		providerId == DOTW ||
		providerId == DOTWPromo ||
		providerId == TeamAmerica ||
		providerId == Restel ||
		providerId == Hoteldo ||
		providerId == DerbyFlightcentre //||
	// providerId == booking.BookingProviderId ||
	//providerId == rapid.RapidOtaProviderId ||
	//providerId == rapid.RapidPkgProviderId
}
