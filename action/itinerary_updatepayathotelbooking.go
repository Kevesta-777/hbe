package action

import (
	"roomres/events"
	"roomres/hbemodels/models"
	"roomres/providers/booking"
	"roomres/repository"
	roomresutils "roomres/utils"
	"time"
)

/*
func (m *ItineraryAction) PayAtHotelBookingFetchProcess() {

	contextProfiles := m.Context.Profiles
	profiles := []*repository.Profile{}
	profiles = append(profiles, contextProfiles[1])

	engine := hbe.NewHotelBookingEngine(m.Context.Log, m.Context.RepositoryFactory, profiles)
	provider := engine.CreateBookingProvider(17, 1, 1, 0)

	bookings := FilterBookings(provider)

	if bookings != nil && len(bookings) > 0 {
		rrBookingIds := []int{}

		//get room res booking ids
		From(bookings).Select(func(arg1 interface{}) interface{} {
			return roomresutils.ConvertStringToInt(arg1.(*booking.Booking).AffiliateLabel)
		}).ToSlice(&rrBookingIds)

		//get new bookings from room res
		newBookings := m.GetNewPayAtHotelBookings(rrBookingIds)
		if newBookings != nil && len(newBookings) > 0 {
			for _, newBooking := range newBookings {
				providerBookingData := From(bookings).Where(func(item interface{}) bool {
					return item.(*booking.Booking).AffiliateLabel == roomresutils.ConvertIntToString(newBooking.BookingId)
				}).First()
				fmt.Println("bookingData", providerBookingData, newBooking)

				//update room res booking with provider booking information
				m.UpdateBookingWithProviderBookingInfo(newBooking, providerBookingData.(*booking.Booking))
			}
		}
	}
}

 */

func (m *ItineraryAction) UpdateBookingWithProviderBookingInfo(rrBooking *repository.Booking, providerBooking *booking.Booking) *repository.Booking {
	if providerBooking == nil || rrBooking == nil {
		return nil
	}

	//status
	if providerBooking.Status == "stayed" || providerBooking.Status == "booked" {
		rrBooking.Status = repository.BookingStatusConfirmed
	} else {
		rrBooking.Status = repository.BookingStatusCancelled
	}

	rrBooking.Email = providerBooking.BookerEmail
	rrBooking.CustomerName = providerBooking.GuestName

	//reservation_id
	if providerBooking.ReservationId > 0 {
		rrBooking.ProviderBookingRef = roomresutils.ConvertIntToString(providerBooking.ReservationId)
	}

	//rooms
	if providerBooking.Rooms != nil && len(providerBooking.Rooms) > 0 {
		rrBooking.RoomType = providerBooking.Rooms[0].Name
	}

	//prices
	rrBooking.GuestTotalPrice = providerBooking.GuestPriceLocal
	rrBooking.Total = providerBooking.PriceLocal
	rrBooking.ProviderTotal = providerBooking.PriceLocal
	rrBooking.PaidAt = roomresutils.NullTime{Time: roomresutils.ConvertStringToTimeWithFormat(providerBooking.CancellationDate, roomresutils.LayoutYYYYMMDD), Valid: true}

	//cancellation date
	if providerBooking.CancellationDate != "" {
		rrBooking.CancelledAt = roomresutils.NullTime{Time: roomresutils.ConvertStringToTimeWithFormat(providerBooking.Created, roomresutils.LayoutYYYYMMDDHHMMSS), Valid: true}
	}

	//booking details
	bookingDetails := rrBooking.BookingDetails
	bookingDetails.Firstname = providerBooking.BookerFirstname
	bookingDetails.Lastname = providerBooking.BookerLastname
	if providerBooking.Rooms != nil && len(providerBooking.Rooms) > 0 {
		bookingDetails.RoomId = roomresutils.ConvertIntToString(providerBooking.Rooms[0].Id)
		bookingDetails.RoomRateCode = roomresutils.ConvertIntToString(providerBooking.Rooms[0].RresId)
	}
	bookingDetails.BookingEmail = providerBooking.BookerEmail

	// bookingDetails.Surcharges =
	// bookingDetails.HotelFees =
	// bookingDetails.FreeCancellation = ""
	// bookingDetails.CancelReason = ""
	// bookingDetails.PendingReason = ""
	// bookingDetails.FailedReason = ""
	// bookingDetails.ProviderBooking = nil
	bookingDetails.GuestTotalPrice = providerBooking.GuestPriceLocal
	// bookingDetails.Rooms = m.GenerateBookingRooms(bookingRequest)

	rrBooking.UpdatedAt = time.Now()

	//save booking info
	rrBooking = m.BookingRepository.Save(rrBooking)

	m.EventAction.RaiseEvent(
		&events.BookingConfirmationEvent{
			BookingId:         rrBooking.BookingId,
			RequestedByUserId: rrBooking.UserId,
		},
	)

	return rrBooking
}

func (m *ItineraryAction) GetNewPayAtHotelBookings(rrBookingIds []int) []*repository.Booking {
	newBookings := m.BookingRepository.ListCreatedPayAtHotelBookingsByIds(rrBookingIds)

	return newBookings
}

func FilterBookings(provider models.IHotelBookingProvider) []*booking.Booking {
	dateFrom := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	dateTo := time.Now().AddDate(0, 0, 1).Format("2006-01-02")

	bookingClientProvider := provider.(*booking.BookingClient)
	bookings := []*booking.Booking{}
	offset := 0
	for {
		newBookings := bookingClientProvider.FindBooking(&booking.BookingDetailRequest{
			CreatedFrom:  dateFrom,
			CreatedUntil: dateTo,
			Offset:       offset,
			Rows:         1000,
		})

		if newBookings != nil {
			if len(newBookings) > 0 {
				bookings = append(bookings, newBookings...)
			}

			if len(newBookings) == 1000 {
				offset += 1000
				continue
			} else {
				break
			}
		} else {
			break
		}
	}

	return bookings
}
