package loyalty

import (
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *LoyaltyAction) ManageTiers() {

	m.ManageUserTiersByProfile(1)
	m.ManageUserTiersByProfile(2)
	m.ManageUserTiersByProfile(3)
}

func (m *LoyaltyAction) ManageUserTiersByProfile(profileId int) {

	for _, v := range m.AgencyRepository.ListByProfileId(profileId) {

		if !v.LoyaltyActivatedAt.Valid {
			continue
		}

		m.ManageUserTiersByAgency(v)
	}
}

func (m *LoyaltyAction) ManageUserTiersByAgency(agency *repository.Agency) {

	for _, v := range m.UserRepository.ListByAgencyId(agency.Id) {

		m.ManageUserTiers(agency, v)
	}
}

func (m *LoyaltyAction) ManageUserTiersByUserId(userId int) {

	user := m.UserRepository.Get(userId)
	agency := m.AgencyRepository.Get(user.AgencyId)

	m.ManageUserTiers(agency, user)
}

func (m *LoyaltyAction) ManageUserTiers(agency *repository.Agency, user *repository.User) {

	currentDate := time.Now().UTC()
	currentLocalDate := utils.GetLocalProfileTime(agency.ProfileId, currentDate)

	loyaltyActivationDate := agency.LoyaltyActivatedAt.Time

	if loyaltyActivationDate.Before(user.CreatedAt) {
		loyaltyActivationDate = user.CreatedAt
	}

	//userTierActivationDate := utils.GetLocalProfileTime(agency.ProfileId, user.LoyaltyTierLevelDate)

	loyaltyActivationDate = utils.GetLocalProfileTime(agency.ProfileId, loyaltyActivationDate)

	nextYearActivation := time.Date(currentLocalDate.Year(), loyaltyActivationDate.Month(), loyaltyActivationDate.Day(), 0, 0, 0, 0, loyaltyActivationDate.Location())

	if nextYearActivation.Before(currentLocalDate) {
		nextYearActivation = nextYearActivation.AddDate(1, 0, 0)
	}

	prevYearActivation := nextYearActivation.AddDate(-1, 0, 0)

	tierLevel := m.GetTierLevel(agency.ProfileId, user.LoyaltyTierLevelId)
	nextTierLevel := tierLevel

	if tierLevel.TierLevel != repository.LoyaltyTierLevelEnumPlatinum {
		nextTierLevel = m.GetTierLevel(agency.ProfileId, user.LoyaltyTierLevelId+1)
	}

	bookingsCounter := m.BookingRepository.GetConfirmedBookingsCounter(agency.Id, user.Id, prevYearActivation)

	if nextTierLevel.BookingsPerYear <= bookingsCounter {

		if user.LoyaltyTierLevelId == repository.LoyaltyTierLevelEnumPlatinum {
			return
		}

		user.LoyaltyTierLevelId += 1
		user.LoyaltyTierLevelDate = currentDate

		m.UserRepository.UpdateLoyaltyTier(user)

		return
	}

}
