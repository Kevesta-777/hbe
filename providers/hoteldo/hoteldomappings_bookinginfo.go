package hoteldo

import (
	"encoding/json"
	"roomres/hbemodels/models"
	roomresutils "roomres/utils"
)

func mapping_bookinginfo_to_hbe(responseData *ItineraryResponse, request *models.BookingInfoRequest, bookingInfoResponse *models.BookingInfoResponse) {
	if responseData.Itinerary == nil {
		return
	}
	response := responseData.Itinerary
	var total float32 = 0
	rooms := 0
	adults := 0
	children := 0
	infants := 0
	guests := []*models.Guest{}

	detail, _ := json.Marshal(response)
	for _, hotelService := range response.HotelService {
		for _, night := range hotelService.Nights {
			total += night.Total
		}
		rooms++
		adults += hotelService.Paxes.Adults
		children += hotelService.Paxes.Children
		infants += hotelService.Paxes.Infant
		guests = append(guests, &models.Guest{
			FirstName: hotelService.Guest.Name,
			LastName:  hotelService.Guest.LastName,
			Age:       hotelService.Guest.Age,
		})
	}

	bookingInfoResponse.BookingId = response.ReservationId
	bookingInfoResponse.Status = response.HotelService[0].Booking.Book
	bookingInfoResponse.CheckIn = roomresutils.GetCanonicDate(response.HotelService[0].Nights[0].Date).Format(roomresutils.LayoutYYYYMMDD)
	bookingInfoResponse.CheckOut = roomresutils.GetCanonicDate(response.HotelService[0].Nights[0].Date).AddDate(0, 0, response.HotelService[0].TotalNights).Format(roomresutils.LayoutYYYYMMDD)
	bookingInfoResponse.Currency = response.Currency.ISO
	bookingInfoResponse.TotalAmount = total
	bookingInfoResponse.Detail = string(detail)

	bookingInfoResponse.Guests = guests

	bookingInfoResponse.PaxInfo = &models.PaxInfo{
		RoomCount: rooms,
		Adults:    adults,
		Children:  children,
	}
}
