package action

import (
	"fmt"
	"roomres/hbemodels/models"
	"roomres/repository"

	"roomres/utils"

	uuid "github.com/satori/go.uuid"
)

func (m *ItineraryAction) FindBookingInfo(booking *repository.Booking) *models.BookingInfoResponse {

	bookingInfoRequest := &models.FindBookingInfoRequest{}

	bookingInfoRequest.RoomResBookingId = utils.ConvertIntToString(booking.BookingId)
	bookingInfoRequest.ProviderId = booking.ProviderId
	bookingInfoRequest.AgencyId = booking.AgencyId
	bookingInfoRequest.BookingDate = booking.CreatedAt.Format(utils.LayoutYYYYMMDD)

	guid := uuid.Must(uuid.NewV4())
	bookingInfoRequest.SessionId = fmt.Sprintf("%s", guid)
	bookingInfoRequest.IpAddress = m.Context.Request.Header.Get("X-Forwarded-For")
	bookingInfoRequest.UserAgent = m.Context.Request.Header.Get("User-Agent")

	fmt.Println("findBookingInfoRequest", bookingInfoRequest)

	bookingInfoResponse := m.HbeClient.SendFindBookingInfoRequest(bookingInfoRequest)

	return bookingInfoResponse
}
