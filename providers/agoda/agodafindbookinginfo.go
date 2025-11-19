package agoda

import (
	"fmt"
	"roomres/hbemodels/models"
	roomresutils "roomres/utils"
	"time"

	. "github.com/ahmetb/go-linq"
)

func (m *AgodaClient) FindBookingInfo(request *models.FindBookingInfoRequest) *models.BookingInfoResponse {
	//search bookings with booking dates
	bookingListRequest := m.NewBookingListRequest()
	bookingDate, _ := time.Parse(roomresutils.LayoutYYYYMMDD, request.BookingDate)
	fromDate := bookingDate.AddDate(0, 0, -2)
	toDate := bookingDate.AddDate(0, 0, 2)
	bookingListRequest.DateRange = &BookingListDateRange{
		FromDate: fromDate.Format(roomresutils.LayoutYYYYMMDD),
		ToDate:   toDate.Format(roomresutils.LayoutYYYYMMDD),
	}

	response := m.SendBookingList(bookingListRequest)
	fmt.Printf("bookings = %d\n", len(response.Bookings))

	var bookings []*BookingListItem
	//find a booking by tag
	From(response.Bookings).WhereT(func(booking *BookingListItem) bool {
		return booking.Tag == request.RoomResBookingId
	}).ToSlice(&bookings)

	// if len(bookings) > 0 {
	// 	booking := bookings[0]
	// 	bookingDetailsRequest := m.NewBookingDetailsRequestMulti()

	// 	bookingDetailsRequest.BookingIds = append(bookingDetailsRequest.BookingIds, booking.Id)

	// 	bookingDetailsResponse := m.ListBookingsDetailsMulti(bookingDetailsRequest)

	// 	if len(bookingDetailsResponse.Bookings) > 0 {

	// 		booking := bookingDetailsResponse.Bookings[0]
	// 		detail, _ := json.Marshal(booking)
	// 		paidCurrency := ""
	// 		paidAmount := float32(0)

	// 		if booking.PaymentRateInclusive != nil {
	// 			paidCurrency = booking.PaymentRateInclusive.Currency
	// 			paidAmount = booking.PaymentRateInclusive.Amount
	// 		}
	// 		guests := []*models.Guest{}
	// 		if booking.Guests != nil && len(booking.Guests) > 0 {
	// 			for _, guest := range booking.Guests {
	// 				guests = append(guests, &models.Guest{
	// 					Primary:           guest.Primary,
	// 					Title:             guest.Title,
	// 					FirstName:         guest.FirstName,
	// 					LastName:          guest.LastName,
	// 					CountryOfPassport: guest.CountryOfPassport,
	// 				})
	// 			}
	// 		}
	// 		return &models.BookingInfoResponse{
	// 			BookingUrl:   booking.SelfServiceURL,
	// 			BookingId:    booking.BookingId,
	// 			Status:       booking.Status,
	// 			Country:      booking.Country,
	// 			City:         booking.City,
	// 			Hotel:        booking.Hotel,
	// 			CheckIn:      booking.CheckInDate,
	// 			CheckOut:     booking.CheckOutDate,
	// 			RoomType:     booking.RoomType,
	// 			RoomsNo:      booking.RoomsBooked,
	// 			RatePlan:     booking.TotalRateUSD.RatePlan,
	// 			Currency:     "USD",
	// 			RateType:     booking.TotalRateUSD.RateType,
	// 			NetAmount:    roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Exclusive),
	// 			Tax:          roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Tax),
	// 			Fee:          roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Fees),
	// 			TotalAmount:  roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Inclusive),
	// 			Detail:       string(detail),
	// 			PaidCurrency: paidCurrency,
	// 			PaidAmount:   paidAmount,
	// 			Guests:       guests,
	// 		}
	// 	} else {
	// 		//fetch from local repository
	// 		supplierBooking := m.RepositoryFactory.CreateSupplierBookingRepository().GetByReference(6, booking.Id)
	// 		if supplierBooking != nil {
	// 			bookingDetail := supplierBooking.Detail

	// 			booking := &BookingDetailsItem{}
	// 			err := json.Unmarshal([]byte(bookingDetail), booking)
	// 			if err == nil {
	// 				paidCurrency := ""
	// 				paidAmount := float32(0)
	// 				if booking.PaymentRateInclusive != nil {
	// 					paidCurrency = booking.PaymentRateInclusive.Currency
	// 					paidAmount = booking.PaymentRateInclusive.Amount
	// 				}
	// 				guests := []*models.Guest{}
	// 				if booking.Guests != nil && len(booking.Guests) > 0 {
	// 					for _, guest := range booking.Guests {
	// 						guests = append(guests, &models.Guest{
	// 							Primary:           guest.Primary,
	// 							Title:             guest.Title,
	// 							FirstName:         guest.FirstName,
	// 							LastName:          guest.LastName,
	// 							CountryOfPassport: guest.CountryOfPassport,
	// 						})
	// 					}
	// 				}
	// 				return &models.BookingInfoResponse{
	// 					BookingUrl:   booking.SelfServiceURL,
	// 					BookingId:    booking.BookingId,
	// 					Status:       booking.Status,
	// 					Country:      booking.Country,
	// 					City:         booking.City,
	// 					Hotel:        booking.Hotel,
	// 					CheckIn:      booking.CheckInDate,
	// 					CheckOut:     booking.CheckOutDate,
	// 					RoomType:     booking.RoomType,
	// 					RoomsNo:      booking.RoomsBooked,
	// 					RatePlan:     booking.TotalRateUSD.RatePlan,
	// 					Currency:     "USD",
	// 					RateType:     booking.TotalRateUSD.RateType,
	// 					NetAmount:    roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Exclusive),
	// 					Tax:          roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Tax),
	// 					Fee:          roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Fees),
	// 					TotalAmount:  roomresutils.ConvertStringToFloat32(booking.TotalRateUSD.Inclusive),
	// 					Detail:       bookingDetail,
	// 					PaidCurrency: paidCurrency,
	// 					PaidAmount:   paidAmount,
	// 					Guests:       guests,
	// 				}
	// 			}
	// 		}
	// 	}
	// }

	return &models.BookingInfoResponse{HotelPhoneNumber: ""}
}
