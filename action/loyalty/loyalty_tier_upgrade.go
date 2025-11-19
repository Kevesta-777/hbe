package loyalty

import (
	"fmt"
	"roomres/repository"
	"time"
)

func (m *LoyaltyAction) UpgradeUserTiers() {

	indexedTierLevels := m.GetIndexedTierLevels()

	userTierInfoItems := m.LoyaltyTierRepository.ListUserTierInfo()

	for _, item := range userTierInfoItems {

		m.UpgradeUserTierInfo(indexedTierLevels, item)
	}
}

func (m *LoyaltyAction) UpgradeUserTierInfo(indexedTierLevels map[string]*repository.LoyaltyTierLevel, userTierInfo *repository.UserTierInfo) {

	//currentTierLevel := indexedTierLevels[m.GetIndexedTierLevelKey(userTierInfo.ProfileId, userTierInfo.LoyaltyTierLevelId)]
	nextTierLevel, nextTierLevelOk := indexedTierLevels[m.GetIndexedTierLevelKey(userTierInfo.ProfileId, userTierInfo.LoyaltyTierLevelId+1)]

	numBookings := userTierInfo.CurrentPeriodBookings

	if numBookings < userTierInfo.PreviousPeriodBookings {
		numBookings = userTierInfo.PreviousPeriodBookings
	}

	tierLevel := userTierInfo.LoyaltyTierLevelId
	tierLevelBookingsLeft := userTierInfo.BookingsToNextTier

	if nextTierLevelOk {

		if numBookings >= nextTierLevel.BookingsPerYear {

			tierLevel = nextTierLevel.TierLevel
		}

		if userTierInfo.UserLoyaltyAnniversaryAt.After(time.Now().UTC()) {
			tierLevelBookingsLeft = nextTierLevel.BookingsPerYear - userTierInfo.PreviousPeriodBookings //numBookings
		} else {
			tierLevelBookingsLeft = nextTierLevel.BookingsPerYear - userTierInfo.CurrentPeriodBookings //numBookings
		}

	} else {
		tierLevelBookingsLeft = 0
	}

	if userTierInfo.LoyaltyTierLevelId != tierLevel {
		// update tier level

		fmt.Println("Upgrade Tier", userTierInfo.UserId, ":", userTierInfo.LoyaltyTierLevelId, "->", tierLevel, userTierInfo.PreviousPeriodBookings, userTierInfo.CurrentPeriodBookings)

		m.UserRepository.UpdateLoyaltyTierField(userTierInfo.UserId, tierLevel, time.Now().UTC())
	}

	if userTierInfo.BookingsToNextTier != tierLevelBookingsLeft {
		// update booking to next tier
		fmt.Println("Update bookings left ", userTierInfo.UserId, userTierInfo.LoyaltyTierLevelId, numBookings, ":", userTierInfo.BookingsToNextTier, "->", tierLevelBookingsLeft)

		m.UserRepository.UpdateBookingsToNextTier(userTierInfo.UserId, tierLevelBookingsLeft)
	}
}

func (m *LoyaltyAction) GetIndexedTierLevels() map[string]*repository.LoyaltyTierLevel {

	indexedItems := map[string]*repository.LoyaltyTierLevel{}

	items := m.LoyaltyTierLevelRepository.List()

	for _, item := range items {
		indexedItems[m.GetIndexedTierLevelKey(item.ProfileId, item.TierLevel)] = item
	}

	return indexedItems
}

func (m *LoyaltyAction) GetIndexedTierLevelKey(profileId, tierLevel int) string {
	return fmt.Sprintf("%d_%d", profileId, tierLevel)
}
