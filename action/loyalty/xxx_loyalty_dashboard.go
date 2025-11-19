package loyalty

import (
	"fmt"
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *LoyaltyAction) GenerateNextPlatinumGoal_xxx(agency *repository.Agency, user *repository.User) (goal string, goalNotes string) {

	currentDate := time.Now().UTC()
	currentLocalDate := utils.GetLocalProfileTime(agency.ProfileId, currentDate)

	/*loyaltyActivationDate := agency.LoyaltyActivatedAt.Time

	if loyaltyActivationDate.Before(user.CreatedAt) {
		loyaltyActivationDate = user.CreatedAt
	}*/
	items := m.LoyaltyTierRepository.ListUserLoyaltyActivation(user.Id)
	if len(items) == 0 {
		return
	}
	loyaltyActivationDate := items[0].LoyaltyActivationAt

	loyaltyActivationDate = utils.GetLocalProfileTime(agency.ProfileId, loyaltyActivationDate)

	userTierActivationDate := utils.GetLocalProfileTime(agency.ProfileId, user.LoyaltyTierLevelDate)

	prevActivation, nextActivation := m.GetActivationDates(currentLocalDate, loyaltyActivationDate)

	isThisYearTierActivation := utils.TimeBetween(userTierActivationDate, prevActivation, nextActivation)

	goal = "Congratulations, you have achieved Platinum Status."

	/*
		tierLevel := m.GetTierLevel(agency.ProfileId, repository.LoyaltyTierLevelEnumPlatinum)

		bookingsCounter := m.BookingRepository.GetConfirmedBookingsCounter(agency.Id, user.Id, prevActivation)
		remainingBookings := tierLevel.BookingsPerYear - bookingsCounter

		if remainingBookings < 0 {
			remainingBookings = 0
		}
	*/

	remainingBookings := user.BookingsToNextTier

	if isThisYearTierActivation || remainingBookings == 0 {

		//nextActivation.AddDate(1, 0, -1)  ,  used to be before the new logic ( + 1 year )
		goalNotes = fmt.Sprintf("You will keep Platinum status until %s.", nextActivation.AddDate(0, 0, -1).Format(utils.LayoutDD_Month_YYYY_NO_DEL))
		goalNotes += fmt.Sprintf(" To keep platinum status after that you need to make 120 bookings between %s and %s.",
			nextActivation.Format(utils.LayoutDD_Month_YYYY_NO_DEL),
			nextActivation.AddDate(1, 0, -1).Format(utils.LayoutDD_Month_YYYY_NO_DEL))
	} else {

		goalNotes = fmt.Sprintf("You will keep Platinum status until %s.", nextActivation.AddDate(0, 0, -1).Format(utils.LayoutDD_Month_YYYY_NO_DEL))
		goalNotes += fmt.Sprintf(" To keep platinum status after that you need to make %d bookings between %s and %s.",
			remainingBookings,
			prevActivation.Format(utils.LayoutDD_Month_YYYY_NO_DEL),
			nextActivation.AddDate(0, 0, -1).Format(utils.LayoutDD_Month_YYYY_NO_DEL))
	}

	return
}

func (m *LoyaltyAction) GenerateNextOrdinaryGoal_xxx(agency *repository.Agency, user *repository.User) (goal string, goalNotes string) {

	currentDate := time.Now().UTC()
	currentLocalDate := utils.GetLocalProfileTime(agency.ProfileId, currentDate)

	/*loyaltyActivationDate := agency.LoyaltyActivatedAt.Time

	if loyaltyActivationDate.Before(user.CreatedAt) {
		loyaltyActivationDate = user.CreatedAt
	}
	*/
	items := m.LoyaltyTierRepository.ListUserLoyaltyActivation(user.Id)
	if len(items) == 0 {
		return
	}
	loyaltyActivationDate := items[0].LoyaltyActivationAt

	loyaltyActivationDate = utils.GetLocalProfileTime(agency.ProfileId, loyaltyActivationDate)

	lastYearActivation := time.Date(currentLocalDate.Year(), loyaltyActivationDate.Month(), loyaltyActivationDate.Day(), 0, 0, 0, 0, loyaltyActivationDate.Location())

	if lastYearActivation.After(currentLocalDate) {
		lastYearActivation = lastYearActivation.AddDate(-1, 0, 0)
	}

	nextYearActivation := lastYearActivation.AddDate(1, 0, 0)

	nextTierLevel := m.GetTierLevel(agency.ProfileId, user.LoyaltyTierLevelId+1)

	if nextTierLevel == nil {
		return
	}

	//bookingsCounter := m.BookingRepository.GetConfirmedBookingsCounter(agency.Id, user.Id, lastYearActivation)
	//remainingBookings := nextTierLevel.BookingsPerYear - bookingsCounter

	/*if remainingBookings < 0 {
		remainingBookings = 0
	}*/
	remainingBookings := user.BookingsToNextTier

	goal = fmt.Sprintf("Attain %s Status", nextTierLevel.DisplayName)
	goalNotes = fmt.Sprintf("Make %d bookings before %s", remainingBookings, nextYearActivation.Format(utils.LayoutDD_Month_YYYY_NO_DEL))

	return
}
