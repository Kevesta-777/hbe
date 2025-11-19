package loyalty

import (
	"fmt"
)

func (m *LoyaltyAction) ApplyBookingsToNextTierChanges() {

	tierUpdates := m.LoyaltyTierRepository.ListBookingsToNextTierReportUpdates()

	fmt.Println("ApplyBookingsToNextTierChanges -> ", len(tierUpdates))

	updateCounter := 0

	for _, tier := range tierUpdates {

		user := m.UserRepository.Get(tier.AgentId)

		if user == nil {
			fmt.Println("user ", tier.AgentId, "not found")
			continue
		}

		if user.BookingsToNextTier != tier.CurrentBookingsToNextTier {
			fmt.Println("user ", tier.AgentId, "bookings to next tier mismatch", user.BookingsToNextTier, tier.CurrentBookingsToNextTier)
			//continue
		}

		if user.BookingsToNextTier == tier.BookingsToNextTier {
			fmt.Println("user ", tier.AgentId, "bookings to next tier update is not required", user.BookingsToNextTier, tier.BookingsToNextTier)
			continue
		}

		m.UserRepository.UpdateBookingsToNextTier(user.Id, tier.BookingsToNextTier)
		updateCounter++
		fmt.Println("#", updateCounter, "user ", tier.AgentId, "bookings to next tier updated from:", user.BookingsToNextTier, " to:", tier.BookingsToNextTier)
	}

}
