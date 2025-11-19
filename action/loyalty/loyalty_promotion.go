package loyalty

import (
	"roomres/model"
	"roomres/repository"
	"sort"
	"time"
)

func (m *LoyaltyAction) ListPromotionScopes(earningContext *model.EarningContext, currentDate time.Time) []*repository.LoyaltyPromotionScope {

	scopes := m.LoyaltyPromotionRepository.ListAvailableScopes(0, 0, 0, earningContext.UserId, currentDate, 1)

	if len(scopes) == 0 {
		scopes = m.LoyaltyPromotionRepository.ListAvailableScopes(earningContext.ProfileId, earningContext.AffiliateProfileId, earningContext.AgencyId, earningContext.UserId, currentDate, 1)
	}
	if len(scopes) == 0 {
		scopes = m.LoyaltyPromotionRepository.ListAvailableScopes(earningContext.ProfileId, earningContext.AffiliateProfileId, earningContext.AgencyId, 0, currentDate, 1)
	}
	if len(scopes) == 0 {
		scopes = m.LoyaltyPromotionRepository.ListAvailableScopes(earningContext.ProfileId, earningContext.AffiliateProfileId, 0, 0, currentDate, 1)
	}
	if len(scopes) == 0 {
		scopes = m.LoyaltyPromotionRepository.ListAvailableScopes(earningContext.ProfileId, 0, 0, 0, currentDate, 1)
	}

	sort.Slice(scopes, func(i, j int) bool {
		return !scopes[i].CreatedAt.Before(scopes[j].CreatedAt)
	})

	return scopes
}

func (m *LoyaltyAction) GetPromotion(promotionId int) *repository.LoyaltyPromotion {

	if promotionId == 0 {
		return nil
	}

	promotions := m.LoyaltyPromotionRepository.ListPromotionById([]int{promotionId})

	if len(promotions) == 0 {
		return nil
	}

	return promotions[0]
}
