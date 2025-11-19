package action

import (
	"roomres/notification"
	"roomres/repository"
	"roomres/rrcontext"
	"sync"
)

type TroovoAction struct {
	Context *rrcontext.Context

	BookingRepository repository.IBookingRepository
}

func NewTroovoAction(context *rrcontext.Context) *TroovoAction {
	return &TroovoAction{
		Context: context,

		BookingRepository: context.RepositoryFactory.CreateBookingRepository(),
	}
}

func (m *TroovoAction) SendItinerary(itinerary *repository.Itinerary) {

	if len(itinerary.Bookings) == 0 {
		return
	}

	var wg sync.WaitGroup
	wg.Add(len(itinerary.Bookings))

	for i, _ := range itinerary.Bookings {

		booking := itinerary.Bookings[i]

		func() {

			m.SendBooking(booking.BookingId)

			wg.Done()
		}()
	}

	wg.Wait()
}

func (m *TroovoAction) SendBooking(bookingId int) {

	booking := m.BookingRepository.GetExtView(bookingId)
	bookingContainer := &notification.BookingContainer{Booking: booking}

	troovoBookingNotification := notification.NewTroovoBookingNotificationSubscriberWithDefaults(m.Context.RepositoryFactory, m.Context.Log)

	troovoBookingNotification.Broadcast(bookingContainer)
}
