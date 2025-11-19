package loyalty

import (
	"roomres/model"
	"roomres/repository"
	"sort"
	"time"
)

func (m *LoyaltyAction) CalculateLoyaltyEarning(earningContext *model.EarningContext, loyaltyScope *repository.LoyaltyScope) *model.EarningCalculations {

	//fmt.Printf("CalculateLoyaltyEarning  %v , %v \n", *earningContext, loyaltyScope)

	if loyaltyScope == nil {
		return nil
	}

	//fmt.Printf("CalculateLoyaltyEarning FINE  %v , %v \n", *earningContext, loyaltyScope)

	earningCalculations := &model.EarningCalculations{Context: earningContext}

	agent := m.UserRepository.Get(earningContext.UserId)

	var promotion *repository.LoyaltyPromotion

	if loyaltyScope.PromotionId > 0 {

		promotions := m.LoyaltyPromotionRepository.ListPromotionById([]int{loyaltyScope.PromotionId})

		if len(promotions) > 0 {
			promotion = promotions[0]
		}
	}

	for _, earningContextItem := range earningContext.Items {

		// add active promotion

		item := m.CalculateLoyaltyEarningItem(
			agent,
			loyaltyScope,
			promotion,
			earningContext,
			earningContextItem,
		)

		earningCalculations.Items = append(earningCalculations.Items, item)
	}

	return earningCalculations
}

func (m *LoyaltyAction) CalculateLoyaltyEarningItem(
	agent *repository.User,
	loyaltyScope *repository.LoyaltyScope,
	promotion *repository.LoyaltyPromotion,
	earningContext *model.EarningContext,
	earningContextItem *model.EarningContextItem) *model.EarningCalculationItem {

	item := &model.EarningCalculationItem{
		ContextItem: earningContextItem,
		Sections:    []*model.EarningCalculationItemSection{},
	}

	baseSection := &model.EarningCalculationItemSection{SectionType: model.EarningCalculationItemSectionTypeBase}
	item.Sections = append(item.Sections, baseSection)

	item.EarningPoints = earningContextItem.BookingAmount * loyaltyScope.EarningRate
	baseSection.EarningPoints = item.EarningPoints

	if loyaltyScope.ExpirationType == repository.LoyaltyPromotionExpirationTypeFixed {
		baseSection.ExpirationDate = loyaltyScope.ExpirationDate
	} else if loyaltyScope.ExpirationType == repository.LoyaltyPromotionExpirationTypeFloat {
		if earningContext.CheckOut.Valid {
			baseSection.ExpirationDate = earningContext.CheckOut.Time.Add(time.Hour * 24 * time.Duration(loyaltyScope.ExpirationDays))
		} else {
			baseSection.ExpirationDate = earningContext.ContextDate.Add(time.Hour * 24 * time.Duration(loyaltyScope.ExpirationDays))
		}
	} else {

		// to expire immediately
		baseSection.ExpirationDate = earningContext.ContextDate
	}

	foundHotelId := 0

	for _, v := range loyaltyScope.TopHotelIds {

		if v == earningContextItem.HotelId {

			foundHotelId = v
			break
		}
	}

	if foundHotelId > 0 {

		item.EarningPoints *= loyaltyScope.TopHotelsMultipler
	}

	if promotion != nil && promotion.LoyaltyPromotionDetails != nil {

		promoSection := &model.EarningCalculationItemSection{SectionType: model.EarningCalculationItemSectionTypePromotion}
		item.Sections = append(item.Sections, promoSection)

		item.PromotionId = promotion.Id
		item.PromotionMessage = promotion.LoyaltyPromotionDetails.Message

		promoSection.EarningPoints = item.EarningPoints

		if promotion.LoyaltyPromotionDetails.ProviderRule != nil {

			item.EarningPoints *= m.ApplyProviderRule(earningContextItem, promotion.LoyaltyPromotionDetails.ProviderRule)

		} else if promotion.LoyaltyPromotionDetails.BookingRule != nil {

			item.EarningPoints *= m.ApplyBookingRule(earningContextItem, promotion.LoyaltyPromotionDetails.BookingRule)

		} else if promotion.LoyaltyPromotionDetails.DestinationRule != nil {

			item.EarningPoints *= m.ApplyDestinationRule(earningContextItem, promotion.LoyaltyPromotionDetails.DestinationRule)

		} else if promotion.LoyaltyPromotionDetails.FlatRule != nil {

			item.EarningPoints *= m.ApplyFlatRule(earningContextItem, promotion.LoyaltyPromotionDetails.FlatRule)
		}

		promoSection.EarningPoints = item.EarningPoints - promoSection.EarningPoints

		if promotion.LoyaltyPromotionDetails.PromotionExpirationRule != nil {

			if promotion.LoyaltyPromotionDetails.PromotionExpirationRule.ExpirationType == repository.LoyaltyPromotionExpirationTypeFixed {

				promoSection.ExpirationDate = promotion.LoyaltyPromotionDetails.PromotionExpirationRule.ExpirationDate
			} else if promotion.LoyaltyPromotionDetails.PromotionExpirationRule.ExpirationType == repository.LoyaltyPromotionExpirationTypeFloat {

				promoSection.ExpirationDate = earningContext.ContextDate.Add(
					time.Hour * 24 * time.Duration(promotion.LoyaltyPromotionDetails.PromotionExpirationRule.ExpirationDays))
			} else {

				// to expire immediately
				//promoSection.ExpirationDate = earningContext.ContextDate
				promoSection.ExpirationDate = baseSection.ExpirationDate
			}
		} else {

			// to expire immediately
			//promoSection.ExpirationDate = earningContext.ContextDate
			promoSection.ExpirationDate = baseSection.ExpirationDate
		}
	}

	return item
}

/*

func (m *LoyaltyAction) CalculateLoyaltyEarning1(earningContext *model.EarningContext) *model.EarningCalculations {

	earningCalculations := &model.EarningCalculations{Context: earningContext}

	agent := m.UserRepository.Get(earningContext.UserId)

	agentTier := m.GetUserTier(earningContext.ProfileId, earningContext.AgencyId, agent.LoyaltyTierLevelId, earningContext.ContextDate)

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
		if scope.RequireOptIn {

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


	for _, earningContextItem := range earningContext.Items {

		// add active promotion

		item := m.CalculateLoyaltyEarningItem(
			agent,
			agentTier,
			promotion,
			earningContext,
			earningContextItem,
		)

		earningCalculations.Items = append(earningCalculations.Items, item)
	}

	return earningCalculations
}

func (m *LoyaltyAction) CalculateLoyaltyEarningItem1(
	agent *repository.User,
	tier *repository.LoyaltyTier,
	promotion *repository.LoyaltyPromotion,
	earningContext *model.EarningContext,
	earningContextItem *model.EarningContextItem) *model.EarningCalculationItem {

	item := &model.EarningCalculationItem{
		ContextItem: earningContextItem,
		Sections: []*model.EarningCalculationItemSection{},
	}


	baseSection := &model.EarningCalculationItemSection{ SectionType: model.EarningCalculationItemSectionTypeBase }
	item.Sections = append(item.Sections, baseSection)

	item.EarningPoints = earningContextItem.BookingAmount * tier.EarningRate
	baseSection.EarningPoints = item.EarningPoints


	if tier.ExpirationDate.Valid {

		baseSection.ExpirationDate = tier.ExpirationDate.Time
	} else if tier.ExpirationDays.Valid {

		baseSection.ExpirationDate = earningContext.ContextDate.Add(time.Hour * 24 * time.Duration(tier.ExpirationDays.Int64))
	} else {

		// to expire immediately
		baseSection.ExpirationDate = earningContext.ContextDate
	}



	foundHotelId := 0

	if agent.UserDetails != nil && agent.UserDetails.LoyaltyDetails != nil {

		for _, v := range agent.UserDetails.LoyaltyDetails.TopHotelIds {

			if v == earningContextItem.HotelId {

				foundHotelId = v
				break
			}
		}
	}

	if foundHotelId > 0 {

		item.EarningPoints *= tier.TopHotelsMultipler
	}

	if promotion != nil && promotion.LoyaltyPromotionDetails != nil {

		promoSection := &model.EarningCalculationItemSection{ SectionType: model.EarningCalculationItemSectionTypePromotion }
		item.Sections = append(item.Sections, promoSection)


		promoSection.EarningPoints = item.EarningPoints

		if promotion.LoyaltyPromotionDetails.ProviderRule != nil {

			item.EarningPoints *= m.ApplyProviderRule(earningContextItem, promotion.LoyaltyPromotionDetails.ProviderRule)

		} else if promotion.LoyaltyPromotionDetails.BookingRule != nil {

			item.EarningPoints *= m.ApplyBookingRule(earningContextItem, promotion.LoyaltyPromotionDetails.BookingRule)

		} else if promotion.LoyaltyPromotionDetails.DestinationRule != nil {

			item.EarningPoints *= m.ApplyDestinationRule(earningContextItem, promotion.LoyaltyPromotionDetails.DestinationRule)

		} else if promotion.LoyaltyPromotionDetails.FlatRule != nil {

			item.EarningPoints *= m.ApplyFlatRule(earningContextItem, promotion.LoyaltyPromotionDetails.FlatRule)
		}

		promoSection.EarningPoints = item.EarningPoints - promoSection.EarningPoints

		if promotion.LoyaltyPromotionDetails.PromotionExpirationRule != nil {

			if promotion.LoyaltyPromotionDetails.PromotionExpirationRule.ExpirationType == repository.LoyaltyPromotionExpirationTypeFixed {

				promoSection.ExpirationDate = promotion.LoyaltyPromotionDetails.PromotionExpirationRule.ExpirationDate
			} else if promotion.LoyaltyPromotionDetails.PromotionExpirationRule.ExpirationType == repository.LoyaltyPromotionExpirationTypeFloat {

				promoSection.ExpirationDate = earningContext.ContextDate.Add(
					time.Hour * 24 * time.Duration(promotion.LoyaltyPromotionDetails.PromotionExpirationRule.ExpirationDays))
			} else {

				// to expire immediately
				promoSection.ExpirationDate = earningContext.ContextDate
			}
		} else {

			// to expire immediately
			promoSection.ExpirationDate = earningContext.ContextDate
		}
	}


	return item
}
*/

func (m *LoyaltyAction) ApplyFlatRule(earningContextItem *model.EarningContextItem, flatRule *repository.FlatRule) float32 {

	return flatRule.Multiplier
}

func (m *LoyaltyAction) ApplyProviderRule(earningContextItem *model.EarningContextItem, providerRule *repository.ProviderRule) float32 {

	var valueMultiplier float32 = 1.0

	for _, v := range providerRule.Multipliers {

		if v.ProviderId == earningContextItem.ProviderId {

			valueMultiplier = v.Multiplier
			break
		}
	}

	return valueMultiplier
}

func (m *LoyaltyAction) ApplyDestinationRule(earningContextItem *model.EarningContextItem, destinationRule *repository.DestinationRule) float32 {

	var valueMultiplier float32 = 1.0

	for _, v := range destinationRule.Multipliers {

		for _, d := range v.Destinations {

			if d == earningContextItem.AutocompleteId {

				valueMultiplier = v.Multiplier
				break
			}
		}
	}

	return valueMultiplier
}

func (m *LoyaltyAction) ApplyBookingRule(earningContextItem *model.EarningContextItem, bookingRule *repository.BookingRule) float32 {

	sort.Slice(bookingRule.ValueMultipliers, func(i, j int) bool {

		return bookingRule.ValueMultipliers[i].Value < bookingRule.ValueMultipliers[j].Value
	})

	var (
		prevLevel       float32 = 0.0
		valueMultiplier float32 = 1.0
	)

	for _, v := range bookingRule.ValueMultipliers {

		if earningContextItem.BookingAmount > prevLevel && earningContextItem.BookingAmount <= v.Value {

			valueMultiplier = v.Multiplier
			break
		}

		prevLevel = v.Value
	}

	return valueMultiplier
}
