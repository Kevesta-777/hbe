package loyalty

import (
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
)

func (m *LoyaltyAction) GenerateBookingEarningContext(booking *repository.Booking) *model.EarningContext {

	earningContext := &model.EarningContext{}

	earningContext.AgencyId = booking.AgencyId
	earningContext.UserId = booking.UserId
	earningContext.ProfileId = booking.ProfileId
	earningContext.AffiliateProfileId = booking.AffiliateProfileId
	earningContext.ProviderId = booking.ProviderId

	if booking.PaidAt.Valid {
		earningContext.ContextDate = booking.PaidAt.Time
	} else {
		earningContext.ContextDate = booking.CreatedAt
	}

	if utils.ConvertDateToString2(booking.CheckOut) != "0001-01-01" {
		earningContext.CheckOut = utils.NullTime{
			Time:  booking.CheckOut,
			Valid: true,
		}
	} else {
		earningContext.CheckOut = utils.NullTime{
			Valid: false,
		}
	}

	earningContext.Items = []*model.EarningContextItem{
		{
			HotelId:        booking.HotelId,
			ProviderId:     booking.ProviderId,
			AutocompleteId: 0,
			BookingAmount:  booking.Total,
		},
	}

	return earningContext
}

func (m *LoyaltyAction) GenerateScope(earningContext *model.EarningContext) *repository.LoyaltyScope {

	loyaltyScope := &repository.LoyaltyScope{}

	agent := m.UserRepository.Get(earningContext.UserId)

	contextLoyaltyTierLevel := agent.LoyaltyTierLevelId

	if earningContext.LoyaltyTierLevel > 0 {
		contextLoyaltyTierLevel = earningContext.LoyaltyTierLevel
	}

	//fmt.Printf("TIER  %v , %d \n", *earningContext, contextLoyaltyTierLevel)

	agentTier := m.GetUserTier(earningContext.ProfileId, earningContext.AgencyId, contextLoyaltyTierLevel, earningContext.ProviderId, earningContext.ContextDate)
	if agentTier == nil {

		return nil
	}
	scopes := m.ListPromotionScopes(earningContext, earningContext.ContextDate)
	var scope *repository.LoyaltyPromotionScope

	if len(scopes) > 0 {
		scope = scopes[0]

	}

	var promotion *repository.LoyaltyPromotion

	if scope != nil {
		var promotionId int
		if scope.RequireOptIn != 0 {

			// check opt in
			promoOptIn := m.LoyaltyPromotionRepository.GetPromotionOptIn(scope.Id)
			if promoOptIn != nil {
				promotionId = promoOptIn.LoyaltyPromotionScopeId
			}
		} else {

			promotionId = scope.LoyaltyPromotionId
		}

		if promotionId > 0 {

			promotions := m.LoyaltyPromotionRepository.ListPromotionById([]int{promotionId})

			if len(promotions) > 0 {
				promotion = promotions[0]
			}
		}
	}

	if promotion != nil {
		loyaltyScope.PromotionId = promotion.Id
	}

	loyaltyScope.TierLevel = agentTier.TierLevel
	loyaltyScope.EarningRate = agentTier.EarningRate
	loyaltyScope.TopHotelsMultipler = agentTier.TopHotelsMultipler

	if agentTier.ExpirationDate.Valid {
		loyaltyScope.ExpirationType = repository.LoyaltyPromotionExpirationTypeFixed
		loyaltyScope.ExpirationDate = agentTier.ExpirationDate.Time
	} else if agentTier.ExpirationDays.Valid {
		loyaltyScope.ExpirationType = repository.LoyaltyPromotionExpirationTypeFloat
		loyaltyScope.ExpirationDays = int(agentTier.ExpirationDays.Int64)
	} else {
		loyaltyScope.ExpirationType = repository.LoyaltyPromotionExpirationTypeFixed
		loyaltyScope.ExpirationDate = earningContext.ContextDate
	}

	if agent.UserDetails != nil && agent.UserDetails.LoyaltyDetails != nil {
		loyaltyScope.TopHotelIds = agent.UserDetails.LoyaltyDetails.TopHotelIds
	}

	return loyaltyScope
}
