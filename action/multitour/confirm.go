package multitour

import (
	"fmt"
	"roomres/action/margin"
	"roomres/bokun"
	"roomres/model"
	"time"
)

func (m *MultiTourAction) ConfirmMultiTour(multitourBookingDb *model.MultiTourBookingDb) *model.MultiTourBookingDb {
	checkoutRequest := multitourBookingDb.Details.BookingRequest.CheckoutRequest

	//check if cart id is still valid
	cartDetailCheck := m.GetCartDetail(checkoutRequest.ShoppingCart.Uuid)

	if cartDetailCheck == nil || len(cartDetailCheck.CartDetail.ActivityBookings) == 0 {
		//renew cart and related informations
		activityBookings := checkoutRequest.ShoppingCart.BookingAnswers.ActivityBookings
		sessionId := fmt.Sprintf("RC%d", time.Now().UnixNano())
		for _, activityBooking := range activityBookings {
			passengers := []*bokun.PassengerBookingRequest{}
			for _, passenger := range activityBooking.Passengers {
				passengers = append(passengers, &bokun.PassengerBookingRequest{
					PricingCategoryId: passenger.PricingCategoryId,
				})
			}

			err, _ := m.BokunApiClient.CartAddActivity(&bokun.CartAddActivityRequest{
				SessionId: sessionId,
				Body: &bokun.ActivityBookingRequest{
					ActivityId:     activityBooking.ActivityId,
					RateId:         activityBooking.RateId,
					StartTimeId:    activityBooking.StartTimeId,
					Date:           activityBooking.Date,
					Pickup:         activityBooking.Pickup,
					PickupPlaceId:  activityBooking.PickupPlaceId,
					Dropoff:        activityBooking.Dropoff,
					DropoffPlaceId: activityBooking.DropoffPlaceId,
					Passengers:     passengers,
				},
			})

			if err != nil {
				fmt.Println("Error to renew cart", err)
				return multitourBookingDb
			}
		}

		checkoutRequest.ShoppingCart.Uuid = sessionId

		//get cart detail
		cartDetail := m.GetCartDetail(sessionId)

		if cartDetail == nil {
			fmt.Println("Error to get cart detail")
			return multitourBookingDb
		}

		for idx, cartActivityBooking := range cartDetail.CartDetail.ActivityBookings {
			checkoutRequest.ShoppingCart.BookingAnswers.ActivityBookings[idx].StartTimeId = cartActivityBooking.StartTime.Id
			checkoutRequest.ShoppingCart.BookingAnswers.ActivityBookings[idx].Pickup = cartActivityBooking.Pickup
			checkoutRequest.ShoppingCart.BookingAnswers.ActivityBookings[idx].Dropoff = cartActivityBooking.Dropoff
			if cartActivityBooking.PickupPlace != nil {
				checkoutRequest.ShoppingCart.BookingAnswers.ActivityBookings[idx].PickupPlaceId = cartActivityBooking.PickupPlace.Id
			}
			if cartActivityBooking.DropoffPlace != nil {
				checkoutRequest.ShoppingCart.BookingAnswers.ActivityBookings[idx].DropoffPlaceId = cartActivityBooking.DropoffPlace.Id
			}
		}

		//get checkout options
		checkoutOptions := m.GetCheckoutOptions(sessionId)
		if checkoutOptions == nil || checkoutOptions.Error != nil {
			fmt.Println("Error to get checkout options", checkoutOptions.Error)
			return multitourBookingDb
		}

		for idx, activityBookingQuestion := range checkoutOptions.Result.Questions.ActivityBookings {
			checkoutRequest.ShoppingCart.BookingAnswers.ActivityBookings[idx].BookingId = activityBookingQuestion.BookingId
			for passengerIdx, passenger := range activityBookingQuestion.Passengers {
				checkoutRequest.ShoppingCart.BookingAnswers.ActivityBookings[idx].Passengers[passengerIdx].BookingId = passenger.BookingId
			}
		}
	}

	confirmResponse := m.BokunApiClient.MakeBooking(checkoutRequest, multitourBookingDb.Booking.BookingId)

	if confirmResponse.Error != nil {
		return multitourBookingDb
	}

	marginOutput := m.MarginAction.CalculateMargins(&margin.MarginInput{
		ProfileId:          multitourBookingDb.Booking.ProfileId,
		ProviderId:         multitourBookingDb.Booking.ProviderId,
		AffiliateProfileId: multitourBookingDb.Booking.AffiliateProfileId,
		AgencyId:           multitourBookingDb.Booking.AgencyId,
		UserId:             multitourBookingDb.Booking.UserId,
		StrategyGroupId:    multitourBookingDb.Booking.StrategyGroupId,
		ProviderCost:       confirmResponse.Result.Booking.TotalPrice,
		GrossProfitOnline:  0.0,
	})

	multitourBookingDb.Booking.ProviderBookingRef = confirmResponse.Result.Booking.ConfirmationCode

	//multitourBookingDb.Booking.ProviderTotal = confirmResponse.Booking.Total  - uncomment once api fixed
	//multitourBookingDb.Booking.Total = marginOutput.SellRate - uncomment once api fixed
	multitourBookingDb.Booking.Commission = marginOutput.Commission
	multitourBookingDb.Booking.CommissionPayout = marginOutput.CommissionPayout
	multitourBookingDb.Booking.CommissionRr = marginOutput.CommissionCompany

	multitourBookingDb.Booking.UpdatedAt = time.Now().UTC()

	multitourBookingDb.Details.BookingDetail = confirmResponse.Result.Booking

	multitourBookingDb.UpdateMultiTourDetailsBookingData()

	m.BookingRepository.Save(multitourBookingDb.Booking)

	return multitourBookingDb
}
