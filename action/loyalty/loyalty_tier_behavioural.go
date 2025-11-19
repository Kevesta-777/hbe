package loyalty

import (
	"fmt"
)

func (m *LoyaltyAction) ApplyBehaviouralTierChanges() {

	tierUpdates := m.LoyaltyTierRepository.ListBehaviouralTierReportUpdates()

	fmt.Println("ApplyBehaviouralTierChanges -> ", len(tierUpdates))

	updateCounter := 0

	for _, tier := range tierUpdates {

		user := m.UserRepository.Get(tier.AgentId)

		if user == nil {
			fmt.Println("user ", tier.AgentId, "not found")
			continue
		}

		m.UserRepository.UpdateBehaviouralTierField(user.Id, tier.BehaviourStatus)

		updateCounter++

		fmt.Println("#", updateCounter, "user ", tier.AgentId, "tier updated from:", tier.CurrentBehaviourStatus, " to:", tier.BehaviourStatus)
	}

}
