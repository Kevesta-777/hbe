package action

import (
	"roomres/model"
	"roomres/model/cloning"
	"roomres/repository"
	// . "github.com/ahmetb/go-linq"
)

func (m *ItineraryAction) ProduceMultiTourBookingToClone(booking *repository.Booking) *cloning.MultiTourBooking {

	multiTourBooking := &cloning.MultiTourBooking{
		Booking:          *booking,
		MultiTourToClone: nil,
	}

	multiTourDb, err := model.NewMultiTourBookingDbFromBooking(booking)

	if err != nil {
		// do something
		return multiTourBooking
	}

	if multiTourDb.Details.BookingRequest == nil {
		return multiTourBooking
	}

	multiTourToClone := &cloning.MultiTourToClone{
		Title:           multiTourDb.Details.ActivityDetail.Title,
		DurationText:    multiTourDb.Details.ActivityDetail.DurationText,
		DifficultyLevel: multiTourDb.Details.ActivityDetail.DifficultyLevel,
		PrivateActivity: multiTourDb.Details.ActivityDetail.PrivateActivity,
		Excerpt:         multiTourDb.Details.ActivityDetail.Excerpt,
		Description:     multiTourDb.Details.ActivityDetail.Description,
		Included:        multiTourDb.Details.ActivityDetail.Included,
		Excluded:        multiTourDb.Details.ActivityDetail.Excluded,
		Attention:       multiTourDb.Details.ActivityDetail.Attention,
		Requirements:    multiTourDb.Details.ActivityDetail.Requirements,

		BookingAnswers: multiTourDb.Details.BookingRequest.CheckoutRequest.ShoppingCart.BookingAnswers,
	}

	multiTourBooking.MultiTourToClone = multiTourToClone

	return multiTourBooking
}
