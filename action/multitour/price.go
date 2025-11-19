package multitour

import (
	"fmt"
	"roomres/bokun"
	"roomres/hbemodels/commissionprovider"
	"roomres/hoteldataimport/utils"
	"roomres/model"
	"roomres/repository"
	roomresutils "roomres/utils"
	"time"
)

func (m *MultiTourAction) GetPrice(request *model.MultiTourPriceRequest) *model.MultitourPriceResponse {
	var availabilities []*bokun.Availability
	var err error
	result := &model.MultitourPriceResponse{}

	err, availabilities = m.BokunApiClient.GetAvailabilities(&bokun.AvailabilitiesQuery{
		Id:    request.ActivityId,
		Start: request.From,
		End:   request.From,
	})

	if err != nil {
		fmt.Println("Error", err)
		return &model.MultitourPriceResponse{
			Error: err,
		}
	}

	if len(availabilities) == 0 {
		return &model.MultitourPriceResponse{
			Error: fmt.Sprintf("Not available"),
		}
	}

	availability := availabilities[0]

	//apply exchange rate
	fromCurrency := m.BokunApiClient.Settings.Currency
	toCurrency := m.Context.Profile.CurrencyCode
	exchangeRate := m.ExchangeRateRepository.GetRate(fromCurrency, toCurrency)

	var cancellationPolicy *bokun.CancellationPolicyDto = nil
	for _, rate := range availability.Rates {
		if rate.Id == request.RateId {
			cancellationPolicy = rate.CancellationPolicy
		}
	}

	if cancellationPolicy != nil {
		checkIn, _ := time.Parse(utils.LayoutYYYYMMDD, request.From)
		result.CancellationPolicyText = m.GenerateCancellationPolicyText(checkIn, cancellationPolicy)
	}

	providerTotal := availability.DefaultPrice
	var adultPrice float32 = 0
	var childPrice float32 = 0
	for _, priceByRange := range availability.PricesByRate {
		if priceByRange.ActivityRateId == request.RateId {
			if priceByRange.PricePerBooking != nil && priceByRange.PricePerBooking.Amount > 0 {
				providerTotal = priceByRange.PricePerBooking.Amount
			} else {

				adultUnitPrice := priceByRange.PricePerCategoryUnit[0].Amount.Amount
				childUnitPrice := adultUnitPrice
				if len(priceByRange.PricePerCategoryUnit) > 1 {
					childUnitPrice = priceByRange.PricePerCategoryUnit[1].Amount.Amount
				}
				adultPrice = adultUnitPrice * float32(request.Adults)
				childPrice = childUnitPrice * float32(request.Children)
				providerTotal = adultPrice + childPrice
			}
		}
	}

	total := providerTotal * exchangeRate.ExchangeRate

	flexibleCommissionProvider := commissionprovider.NewFlexibleCommissionProvider(
		m.Context.Agency.ProfileId,
		MultiTourProviderId,
		m.Context.Agency.AffiliateProfileId,
		m.Context.Agency.Id,
		m.Context.RepositoryFactory,
	)
	flexibleCommissionProvider.ReloadCommissions()

	result.Total = roomresutils.Round(flexibleCommissionProvider.CalculateSellRate(total), 0.05)
	result.Total = float32(roomresutils.RoundWithValue(float64(result.Total), model.MULTITOUR_ROUND_AMOUNT))

	conversionRate := result.Total / providerTotal
	result.AdultPrice = adultPrice * conversionRate
	result.ChildPrice = childPrice * conversionRate
	result.Commission = roomresutils.Round(flexibleCommissionProvider.CalculateUserMargin(total), 0.05)

	earningContext := &model.EarningContext{
		ProfileId:          m.Context.Profile.Id,
		AffiliateProfileId: m.Context.Agency.AffiliateProfileId,
		AgencyId:           m.Context.Agency.Id,
		UserId:             m.Context.User.Id,
		LoyaltyTierLevel:   m.Context.User.LoyaltyTierLevelId,
		Items:              []*model.EarningContextItem{},
	}

	earningContext.Items = append(earningContext.Items, &model.EarningContextItem{
		HotelId:        repository.HotelId_MultiTour,
		ProviderId:     MultitourProviderId,
		AutocompleteId: 0,
		BookingAmount:  result.Total,
		Tag:            "",
	})

	loyaltyInfo := m.LoyaltyAction.GetHotelLoyaltyInfo(&model.LoyaltyHotelRequest{
		Context: earningContext,
	})

	if len(loyaltyInfo.Items) > 0 {
		result.LoyaltyPoints = loyaltyInfo.Items[0].LoyaltyPoints
		result.PromotionMessage = loyaltyInfo.Items[0].PromotionMessage
	}

	return result
}
