package loyalty

import (
	"roomres/repository"
	"time"
)

func (m *LoyaltyAction) ListLoyaltyTiers(profileId, agencyId, providerId int) []*repository.LoyaltyTier {

	tiers := m.LoyaltyTierRepository.ListByProfileAndAgency(profileId, agencyId, providerId)

	if len(tiers) == 0 {

		tiers = m.LoyaltyTierRepository.ListByProfileAndAgency(profileId, 0, providerId)

		if len(tiers) == 0 {

			tiers = m.LoyaltyTierRepository.ListByProfileAndAgency(profileId, agencyId, 0)
		}
	}

	return tiers
}

func (m *LoyaltyAction) GetUserTier(profileId, agencyId, tierLevelId, providerId int, bookingDate time.Time) *repository.LoyaltyTier {

	tiers := m.ListLoyaltyTiers(profileId, agencyId, providerId)

	for _, tier := range tiers {

		if tier.TierLevel == tierLevelId &&
			bookingDate.After(tier.StartEarningDate) &&
			bookingDate.Before(tier.EndEarningDate) {

			return tier
		}
	}

	return nil
}
