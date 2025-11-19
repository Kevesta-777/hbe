package loyalty

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
)

func (m *LoyaltyAction) RefreshLoyaltyStatus() {
	m.RefreshLoyaltyStatusByProfile(1)
	m.RefreshLoyaltyStatusByProfile(2)
	m.RefreshLoyaltyStatusByProfile(3)
	m.RefreshLoyaltyStatusByProfile(4)
}

func (m LoyaltyAction) RefreshLoyaltyStatusByProfile(profileId int) {

	agencies := m.AgencyRepository.ListByProfileId(profileId)

	for _, v := range agencies {
		m.RefreshUserLoyaltyByAgency(v)
	}
}

func (m *LoyaltyAction) RefreshUserLoyaltyByAgency(agency *repository.Agency) {

	users := m.UserRepository.ListByAgencyId(agency.Id)

	for _, v := range users {

		m.RefreshUserLoyalty(v)

	}
}

func (m *LoyaltyAction) RefreshUserLoyalty(user *repository.User) {

	fmt.Printf("user %d to update \n", user.Id)

	info := m.GetUserLoyaltyInfo(&model.LoyaltyInfoRequest{AgencyId: user.AgencyId, UserId: user.Id})

	if info == nil {

		fmt.Printf("user %d NO DATA \n", user.Id)
		return
	}

	loyaltyAmountActive := float32(info.LoyaltyPoints * info.PointsToAmountRatio)
	loyaltyAmountBonus := float32(info.BonusPoints * info.PointsToAmountRatio)
	loyaltyAmountRelocation := float32(info.RelocationPoints * info.PointsToAmountRatio)
	loyaltyAmountPending := float32(info.PendingLoyaltyPoints * info.PointsToAmountRatio)
	loyaltyPointsExpiringNext30Days := int(info.PointsExpiringNext30Days)

	if loyaltyAmountActive != user.LoyaltyAmountActive ||
		loyaltyAmountPending != user.LoyaltyAmountPending ||
		user.LoyaltyAmountBonusActive != loyaltyAmountBonus ||
		user.LoyaltyAmountRelocationActive != loyaltyAmountRelocation ||
		user.LoyaltyPointsExpireIn30Days != loyaltyPointsExpiringNext30Days {

		user.LoyaltyAmountActive = loyaltyAmountActive
		user.LoyaltyAmountBonusActive = loyaltyAmountBonus
		user.LoyaltyAmountRelocationActive = loyaltyAmountRelocation
		user.LoyaltyAmountPending = loyaltyAmountPending
		user.LoyaltyPointsExpireIn30Days = loyaltyPointsExpiringNext30Days

		m.UserRepository.UpdateLoyaltyAmounts(user)

		fmt.Printf("user %d updated \n", user.Id)
	} else {

		fmt.Printf("user %d NO CHANGES \n", user.Id)
	}
}
