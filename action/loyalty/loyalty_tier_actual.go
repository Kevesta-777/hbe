package loyalty

import (
	"fmt"
	"roomres/repository"
	"time"
)

func (m *LoyaltyAction) ApplyLoyaltyTierChanges() {

	tierUpdates := m.LoyaltyTierRepository.ListTierReportUpdates()

	fmt.Println("ApplyLoyaltyTierChanges -> ", len(tierUpdates))

	updateCounter := 0

	for _, tier := range tierUpdates {

		user := m.UserRepository.Get(tier.AgentId)

		if user == nil {
			fmt.Println("user ", tier.AgentId, "not found")
			continue
		}

		if user.LoyaltyTierLevelId != tier.CurrentLiveStatus {
			fmt.Println("user ", tier.AgentId, "tier mismatch", user.LoyaltyTierLevelId, tier.CurrentLiveStatus)
			continue
		}

		if user.LoyaltyTierLevelId == tier.ActualStatus {
			fmt.Println("user ", tier.AgentId, "tier update is not required", user.LoyaltyTierLevelId, tier.ActualStatus)
			continue
		}

		userLoyaltyTierUpdate := &repository.UserLoyaltyTierUpdate{
			UserId:       user.Id,
			FromTierId:   user.LoyaltyTierLevelId,
			ToTierId:     tier.ActualStatus,
			TierUpdateAt: time.Now().UTC(),
			UpdatedAt:    time.Now().UTC(),
			CreatedAt:    time.Now().UTC(),
		}

		user.LoyaltyTierLevelId = userLoyaltyTierUpdate.ToTierId
		user.LoyaltyTierLevelDate = userLoyaltyTierUpdate.TierUpdateAt

		m.UserRepository.UpdateLoyaltyTier(user)
		updateCounter++
		fmt.Println("#", updateCounter, "user ", tier.AgentId, "tier updated from:", userLoyaltyTierUpdate.FromTierId, " to:", userLoyaltyTierUpdate.ToTierId)

		m.UserLoyaltyTierUpdateRepository.Save(userLoyaltyTierUpdate)
	}

}
