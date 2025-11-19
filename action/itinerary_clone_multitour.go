package action

import (
	"fmt"
	"roomres/bokun"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"time"

	. "github.com/ahmetb/go-linq"
)

func (m *ItineraryCloneAction) CloneItineraryMultiTour(itinerary *repository.Itinerary, request *model.RequestItineraryCloneStep1Confirm, firstName, lastName string, status int) bool {

	for _, booking := range itinerary.MultiTourBookings {

		oldId := booking.BookingId

		multitour := From(request.MultiTours).Where(func(i interface{}) bool {
			return i.(*model.MultiTourCloneBookingInfo).OriginalBookngId == oldId
		}).First()

		activityDb, err := model.NewMultiTourBookingDbFromBooking(booking)

		if err != nil {
			return false
		}

		booking.BookingId = 0
		booking.OriginalBookingId.Valid = true
		booking.OriginalBookingId.Int64 = int64(oldId)
		booking.BookingGroupCode = itinerary.Code
		booking.BookingDetails.Notes = ""

		if m.Context.User != nil {
			booking.UserId = m.Context.User.Id
		} else {
			booking.UserId = itinerary.UserId
		}
		if m.Context.Agency != nil {
			booking.AgencyId = m.Context.Agency.Id
			booking.AffiliateProfileId = m.Context.Agency.AffiliateProfileId
		} else {
			booking.AgencyId = itinerary.AgencyId
			agency := m.AgencyRepository.Get(itinerary.AgencyId)
			booking.AffiliateProfileId = agency.AffiliateProfileId
			booking.ProfileId = agency.ProfileId
		}
		if m.Context.Profile != nil {
			booking.ProfileId = m.Context.Profile.Id
		}
		booking.ItineraryId = itinerary.Id
		activityDb.Details.BookingRequest.ItineraryId = itinerary.Id
		booking.BookingGroupCode = itinerary.Code
		booking.CustomerName = fmt.Sprintf("%s %s", firstName, lastName)
		if m.Context.Agency != nil {
			booking.Email = m.Context.Agency.Email
		}
		booking.Status = status
		booking.ProviderBookingRef = ""

		booking.PaidAt = utils.NullTime{Valid: false}
		booking.PaymentRef = ""

		adultIdx := 0
		childrenIdx := 0
		for _, pax := range activityDb.Details.BookingRequest.Paxes {
			if pax.Type != "CHILD" {
				roomGuest := request.AdultGuests[adultIdx]
				pax.Firstname = roomGuest.FirstName
				pax.Lastname = roomGuest.LastName
				if roomGuest.Age > 0 {
					pax.Age = roomGuest.Age
				}

				adultIdx++
			} else {
				roomGuest := request.ChildGuests[childrenIdx]
				pax.Firstname = roomGuest.FirstName
				pax.Lastname = roomGuest.LastName
				if roomGuest.Age > 0 {
					pax.Age = roomGuest.Age
				}

				childrenIdx++
			}
		}

		// activityDb.Details.BookingRequest.Email = request.AdultGuests[0].Email
		// activityDb.Details.BookingRequest.Phone = request.AdultGuests[0].MobileNumber
		activityDb.Details.BookingRequest.ActivityId = multitour.(*model.MultiTourCloneBookingInfo).ActivityId
		checkoutRequest := multitour.(*model.MultiTourCloneBookingInfo).CheckoutRequest

		//reset cart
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
				return false
			}
		}

		checkoutRequest.ShoppingCart.Uuid = sessionId

		//get cart detail
		cartDetail := m.MultiTourAction.GetCartDetail(sessionId)

		if cartDetail == nil {
			fmt.Println("Error to get cart detail")
			return false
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
		checkoutOptions := m.MultiTourAction.GetCheckoutOptions(sessionId)
		if checkoutOptions == nil || checkoutOptions.Error != nil {
			fmt.Println("Error to get checkout options", checkoutOptions.Error)
			return false
		}

		for idx, activityBookingQuestion := range checkoutOptions.Result.Questions.ActivityBookings {
			checkoutRequest.ShoppingCart.BookingAnswers.ActivityBookings[idx].BookingId = activityBookingQuestion.BookingId
			for passengerIdx, passenger := range activityBookingQuestion.Passengers {
				checkoutRequest.ShoppingCart.BookingAnswers.ActivityBookings[idx].Passengers[passengerIdx].BookingId = passenger.BookingId
			}
		}
		activityDb.Details.BookingRequest.CheckoutRequest = checkoutRequest

		activityDb.Details.ConfirmationRequest = nil
		activityDb.Details.CancellationResponse = nil

		newCheckIn, _ := time.Parse("2006-01-02", multitour.(*model.MultiTourCloneBookingInfo).From)
		diff := newCheckIn.Sub(booking.CheckIn)

		booking.CheckIn = booking.CheckIn.Add(diff)
		booking.CheckOut = booking.CheckOut.Add(diff)
		activityDb.Details.BookingRequest.From = booking.CheckIn.Format("2006-01-02")
		activityDb.Details.BookingRequest.To = booking.CheckOut.Format("2006-01-02")
		activityDb.UpdateMultiTourDetailsBookingData()

		//create multitour booking
		m.BookingRepository.Save(booking)
	}

	return true
}

func (m *ItineraryCloneAction) RefreshMultiTourBookings(bookings []*repository.Booking) []*model.CloneBooking {
	responses := []*model.CloneBooking{}

	closableChannel := utils.NewClosableChannel()
	var i int = 0
	var maxBatches int = 30

	if len(bookings) < maxBatches {
		maxBatches = len(bookings)
	}

	for i < maxBatches {
		go m.RefreshMultiTourBookinglRequestChannel(closableChannel, bookings[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = 30

	for len(responses) < len(bookings) {

		remaining := float64(smartTimeout) - totalTime.Seconds()

		if remaining < 0 {
			remaining = 0
		}

		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			{
				if response != nil {
					responses = append(responses, response.(*model.CloneBooking))
				} else {
					responses = append(responses, &model.CloneBooking{Success: false})
				}
			}
		case <-time.After(time.Duration(float64(time.Second) * remaining)):
			break
		}

		time2 := time.Now()
		duration := time2.Sub(time1)

		totalTime = time.Duration(float64(time.Second) * (totalTime.Seconds() + duration.Seconds()))

		if totalTime.Seconds() >= float64(smartTimeout) {
			closableChannel.Close()
			break
		}

		if i < len(bookings) {
			go m.RefreshMultiTourBookinglRequestChannel(closableChannel, bookings[i])
			i++
		}
	}

	return responses
}

func (m *ItineraryCloneAction) RefreshMultiTourBookinglRequestChannel(closableChannel *utils.ClosableChannel, booking *repository.Booking) {
	defer func() {
		if err := recover(); err != nil {

			fmt.Println("RefreshMultiTourBookinglRequestChannel - ERROR", err)

			booking.Status = repository.BookingStatusItineraryDraftUnavailable
			m.BookingRepository.Save(booking)

			closableChannel.Execute(func(channel chan interface{}) {
				channel <- &model.CloneBooking{
					BookingId:     booking.BookingId,
					CheckIn:       booking.CheckIn,
					CheckOut:      booking.CheckOut,
					ProductTypeId: repository.ProductTypeIdMultiTour,
					Success:       false,
				}
			})
		}
	}()

	oldTotal := booking.Total
	success := m.ItineraryAction.RefreshMultiTourBooking(booking)
	priceChanged := false

	if booking.Total != oldTotal {
		priceChanged = true
	}

	result := &model.CloneBooking{
		BookingId:           booking.BookingId,
		CheckIn:             booking.CheckIn,
		CheckOut:            booking.CheckOut,
		ProductTypeId:       repository.ProductTypeIdMultiTour,
		Success:             success,
		SupplierPriceChange: priceChanged,
	}

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- result
	})
}
