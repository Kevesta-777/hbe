package multitour

import (
	"fmt"
	"roomres/bokun"
	"roomres/hbemodels/commissionprovider"
	"roomres/model"
	roomresutils "roomres/utils"
	"time"
)

func (m *MultiTourAction) PrepareBooking(requests []*bokun.ActivityBookingRequest) *model.MultiTourPrepareBookingResult {
	sessionId := fmt.Sprintf("RC%d", time.Now().UnixNano())
	for _, request := range requests {
		err, _ := m.BokunApiClient.CartAddActivity(&bokun.CartAddActivityRequest{
			SessionId: sessionId,
			Body:      request,
		})

		if err != nil {
			return &model.MultiTourPrepareBookingResult{
				Error: err,
			}
		}
	}

	return &model.MultiTourPrepareBookingResult{
		CartId: sessionId,
	}
}

func (m *MultiTourAction) GetCartDetail(cartId string) *model.MultiTourCartDetail {
	sessionId := cartId
	err, cart := m.BokunApiClient.GetCart(&bokun.GetCartQuery{
		SessionId: sessionId,
	})

	if err != nil {
		return &model.MultiTourCartDetail{
			Error: err,
		}
	}

	err, checkouts := m.BokunApiClient.GetCheckoutOptions(&bokun.GetCheckoutOptionsQuery{
		SessionId: sessionId,
	})

	if err != nil {
		return &model.MultiTourCartDetail{
			Error: err,
		}
	}

	// //filter checkouts
	// langDefaultType1 := []*bokun.AnswerOptionDto{
	// 	{
	// 		Value: "English",
	// 		Label: "English",
	// 	},
	// 	{
	// 		Value: "Spanish",
	// 		Label: "Spanish",
	// 	},
	// }
	// langDefaultType2 := []*bokun.AnswerOptionDto{
	// 	{
	// 		Value: "en",
	// 		Label: "English",
	// 	},
	// 	{
	// 		Value: "es",
	// 		Label: "Spanish",
	// 	},
	// }

	// for _, activityBooking := range checkouts.Questions.ActivityBookings {
	// 	for _, question := range activityBooking.Questions {
	// 		if len(question.AnswerOptions) > 0 {
	// 			idx := -1
	// 			for i, option := range question.AnswerOptions {
	// 				if option.Value == "English" || option.Value == "en" {
	// 					idx = i
	// 					break
	// 				}
	// 			}

	// 			if idx != -1 {
	// 				if question.AnswerOptions[idx].Value == "English" {
	// 					question.AnswerOptions = langDefaultType1
	// 				} else {
	// 					question.AnswerOptions = langDefaultType2
	// 				}
	// 			}
	// 		}
	// 	}

	// 	for _, passenger := range activityBooking.Passengers {
	// 		for _, question := range passenger.Questions {
	// 			if len(question.AnswerOptions) > 0 {
	// 				idx := -1
	// 				for i, option := range question.AnswerOptions {
	// 					if option.Value == "English" || option.Value == "en" {
	// 						idx = i
	// 						break
	// 					}
	// 				}

	// 				if idx != -1 {
	// 					if question.AnswerOptions[idx].Value == "English" {
	// 						question.AnswerOptions = langDefaultType1
	// 					} else {
	// 						question.AnswerOptions = langDefaultType2
	// 					}
	// 				}
	// 			}
	// 		}

	// 		for _, question := range passenger.PassengerDetails {
	// 			if len(question.AnswerOptions) > 0 {
	// 				idx := -1
	// 				for i, option := range question.AnswerOptions {
	// 					if option.Value == "English" || option.Value == "en" {
	// 						idx = i
	// 						break
	// 					}
	// 				}

	// 				if idx != -1 {
	// 					if question.AnswerOptions[idx].Value == "English" {
	// 						question.AnswerOptions = langDefaultType1
	// 					} else {
	// 						question.AnswerOptions = langDefaultType2
	// 					}
	// 				}
	// 			}
	// 		}
	// 	}
	// }

	//apply exchange rate
	fromCurrency := m.BokunApiClient.Settings.Currency
	toCurrency := m.Context.Profile.CurrencyCode
	exchangeRate := m.ExchangeRateRepository.GetRate(fromCurrency, toCurrency)

	if exchangeRate != nil {
		cart.OriginTotalPrice = cart.TotalPrice
		cart.TotalPrice = cart.TotalPrice * exchangeRate.ExchangeRate
	}

	//set commission
	flexibleCommissionProvider := commissionprovider.NewFlexibleCommissionProvider(
		m.Context.Agency.ProfileId,
		MultiTourProviderId,
		m.Context.Agency.AffiliateProfileId,
		m.Context.Agency.Id,
		m.Context.RepositoryFactory,
	)
	flexibleCommissionProvider.ReloadCommissions()

	amount := cart.TotalPrice

	cart.TotalPrice = roomresutils.Round(flexibleCommissionProvider.CalculateSellRate(amount), 0.05)
	//apply multitour round
	cart.TotalPrice = float32(roomresutils.RoundWithValue(float64(cart.TotalPrice), model.MULTITOUR_ROUND_AMOUNT))
	cart.Commission = roomresutils.Round(flexibleCommissionProvider.CalculateUserMargin(amount), 0.05)

	earningContext := &model.EarningContext{
		ProfileId:          m.Context.Profile.Id,
		AffiliateProfileId: m.Context.Agency.AffiliateProfileId,
		AgencyId:           m.Context.Agency.Id,
		UserId:             m.Context.User.Id,
		LoyaltyTierLevel:   m.Context.User.LoyaltyTierLevelId,
		Items:              []*model.EarningContextItem{},
	}

	earningContext.Items = append(earningContext.Items, &model.EarningContextItem{
		HotelId:        cart.ActivityBookings[0].Activity.Id,
		ProviderId:     MultiTourProviderId,
		AutocompleteId: 0,
		BookingAmount:  cart.TotalPrice,
		Tag:            "",
	})

	var hotelLoyaltyInfo *model.LoyaltyHotelInfo = nil
	var gstResponse *model.GstResponse = nil
	hotelLoyaltyInfo = m.LoyaltyAction.GetHotelLoyaltyInfo(&model.LoyaltyHotelRequest{
		Context: earningContext,
	})

	if hotelLoyaltyInfo != nil && hotelLoyaltyInfo.Items == nil {
		hotelLoyaltyInfo.Items = []*model.LoyaltyHotelInfoItem{}
	}

	startDate := time.Unix(cart.ActivityBookings[0].Date/1000, 0)

	// paymentMethods := m.PaymentAction.ListPaymentMethodCodes(m.Context.Agency.Id, m.Context.User.Id)

	return &model.MultiTourCartDetail{
		CartDetail:      cart,
		CheckoutOptions: checkouts,
		Meta: &model.Meta{
			Provider: &model.Provider{
				Id:      MultiTourProviderId,
				Package: false,
			},
			ProfileCurrency: m.Context.Profile.CurrencyCode,
			// PaymentMethods:   paymentMethods,
			HotelLoyaltyInfo: hotelLoyaltyInfo,
			GstInfo:          gstResponse,
		},
		CancellationPolicyText: m.GenerateCancellationPolicyText(startDate, cart.ActivityBookings[0].Rate.CancellationPolicy),
	}
}

func (m *MultiTourAction) ReserveAndPayBooking(request *bokun.ReservePayConfirmBookingRequest) *bokun.ReservePayConfirmBookingResponse {

	err, ret := m.BokunApiClient.ReserveAndPayBooking(request)

	return &bokun.ReservePayConfirmBookingResponse{
		Error:  err,
		Result: ret,
	}
}

func (m *MultiTourAction) ConfirmBooking(request *bokun.ConfirmBookingRequest) *bokun.ConfirmBookingResponse {

	err, ret := m.BokunApiClient.ConfirmBooking(request)

	return &bokun.ConfirmBookingResponse{
		Error:  err,
		Result: ret,
	}
}

func (m *MultiTourAction) PickupPlaces(id int) *bokun.PickupPlacesResponse {

	err, ret := m.BokunApiClient.PickupPlaces(&bokun.PickupPlacesQuery{Id: id})

	return &bokun.PickupPlacesResponse{
		Error:  err,
		Result: ret,
	}
}

func (m *MultiTourAction) GetCart(sessionId string) *bokun.GetCartResponse {

	err, ret := m.BokunApiClient.GetCart(&bokun.GetCartQuery{SessionId: sessionId})

	return &bokun.GetCartResponse{
		Error:  err,
		Result: ret,
	}
}

func (m *MultiTourAction) CartAddActivity(request *bokun.CartAddActivityRequest) *bokun.CartAddActivityResponse {

	err, ret := m.BokunApiClient.CartAddActivity(request)

	return &bokun.CartAddActivityResponse{
		Error:  err,
		Result: ret,
	}
}

func (m *MultiTourAction) GetCheckoutOptions(sessionId string) *bokun.GetCheckoutOptionsResponse {

	err, ret := m.BokunApiClient.GetCheckoutOptions(&bokun.GetCheckoutOptionsQuery{SessionId: sessionId})

	return &bokun.GetCheckoutOptionsResponse{
		Error:  err,
		Result: ret,
	}
}

func (m *MultiTourAction) GetBookingStatus(id string) *bokun.GetBookingStatusResponse {

	err, ret := m.BokunApiClient.GetBookingStatus(&bokun.GetBookingStatusQuery{Id: id})

	return &bokun.GetBookingStatusResponse{
		Error:  err,
		Result: ret,
	}
}
