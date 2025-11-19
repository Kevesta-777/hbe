package loyalty

import (
	"fmt"
	"roomres/constants"
	"roomres/model"
	"roomres/model/loyalty"
	"roomres/repository"
	"roomres/utils"
	"time"
)

var tierLevels = map[int]string{
	1: "SILVER",
	2: "GOLD",
	3: "PLATINUM",
}

func (m *LoyaltyAction) GetLoyaltyDashboard(request *loyalty.DashboardRequest) *loyalty.DashboardResponse {

	response := &loyalty.DashboardResponse{}

	response.Dashboard = &loyalty.Dashboard{Settings: &loyalty.DashboardSettings{PointsAmountTemplate: "${{amount}}"}}

	user, agency := m.AuthAction.GetUserAndAgency(request.UserId, request.AgencyId)

	userInfo := m.GetUserLoyaltyInfo(&model.LoyaltyInfoRequest{
		UserId:   request.UserId,
		AgencyId: request.AgencyId,
	})

	nextGoal, nextGoalNotes := m.GenerateNextGoal(agency, user)

	response.Dashboard.UserInfo = &loyalty.DashboardUserInfo{

		FirstName: user.FirstName,
		LastName:  user.LastName,

		PointsAmount:        userInfo.LoyaltyPoints * userInfo.PointsToAmountRatio,
		PendingPointsAmount: userInfo.PendingLoyaltyPoints * userInfo.PointsToAmountRatio,

		TierLevel:       user.LoyaltyTierLevelId,
		TierDisplayName: tierLevels[user.LoyaltyTierLevelId],

		NextGoal:      nextGoal,
		NextGoalNotes: nextGoalNotes,
	}

	response.Dashboard.PointsActivity, response.Dashboard.BalanceHistory = m.GeneratePointsActivityAndBalanceHistory(request)

	m.GenerateRewardsExpirings(response.Dashboard, userInfo)

	return response
}

func (m *LoyaltyAction) GetLoyaltyDashboardByLimit(request *loyalty.DashboardRequestByLimit) *loyalty.DashboardResponse {

	response := &loyalty.DashboardResponse{}

	response.Dashboard = &loyalty.Dashboard{Settings: &loyalty.DashboardSettings{PointsAmountTemplate: "${{amount}}"}}

	user, agency := m.AuthAction.GetUserAndAgency(request.UserId, request.AgencyId)

	userInfo := m.GetUserLoyaltyInfo(&model.LoyaltyInfoRequest{
		UserId:   request.UserId,
		AgencyId: request.AgencyId,
	})

	nextGoal, nextGoalNotes := m.GenerateNextGoal(agency, user)

	response.Dashboard.UserInfo = &loyalty.DashboardUserInfo{

		FirstName: user.FirstName,
		LastName:  user.LastName,

		PointsAmount:        userInfo.LoyaltyPoints * userInfo.PointsToAmountRatio,
		PendingPointsAmount: userInfo.PendingLoyaltyPoints * userInfo.PointsToAmountRatio,

		TierLevel:       user.LoyaltyTierLevelId,
		TierDisplayName: tierLevels[user.LoyaltyTierLevelId],

		NextGoal:      nextGoal,
		NextGoalNotes: nextGoalNotes,
	}
	newReq := &loyalty.DashboardRequest{
		AgencyId: request.AgencyId,
		UserId:   request.UserId,
	}
	response.Dashboard.PointsActivity, response.Dashboard.BalanceHistory = m.GeneratePointsActivityAndBalanceHistory(newReq)

	if response.Dashboard.PointsActivity != nil {
		pointsActivity := response.Dashboard.PointsActivity
		if request.LastRecord+50 > len(pointsActivity.Items) {
			pointsActivity.Items = pointsActivity.Items[request.LastRecord:]
		} else {
			pointsActivity.Items = pointsActivity.Items[request.LastRecord : request.LastRecord+50]
		}

	}

	m.GenerateRewardsExpirings(response.Dashboard, userInfo)

	return response
}

func (m *LoyaltyAction) GenerateNextGoal(agency *repository.Agency, user *repository.User) (goal string, goalNotes string) {

	if !agency.LoyaltyActivatedAt.Valid {
		return
	}

	items := m.LoyaltyTierRepository.ListTierReportByUserId(user.Id)

	if len(items) == 0 {
		return
	}

	item := items[0]

	if check, goal, goalNotes := m.ProducePromotionTierMessage(item); check {
		return goal, goalNotes
	}

	if item.ActualStatus == constants.LOAYLTY_TIER_PLATINUM {

		return m.GenerateNextPlatinumGoal(item)
	}

	return m.GenerateNextOrdinaryGoal(item)
}

func (m *LoyaltyAction) GetActivationDates(currentDate, originalActivationDate time.Time) (prevActivation, nextActivation time.Time) {

	prevActivation = originalActivationDate

	for true {

		nextActivation = prevActivation.AddDate(1, 0, 0)

		if utils.TimeAfterOrEqual(currentDate, prevActivation) && currentDate.Before(nextActivation) {
			return
		}

		prevActivation = nextActivation
	}

	return
}

func (m *LoyaltyAction) GenerateNextPlatinumGoal(item *repository.LoyaltyTierReport) (goal string, goalNotes string) {

	if item.CurrentYearBehaviourStatus < constants.LOAYLTY_TIER_PLATINUM {
		goal = fmt.Sprintf("You will keep Platinum status until %s", item.BookingsToNextTierDeadlineTo.Format(utils.LayoutDD_Month_YYYY_NO_DEL))
		goalNotes = fmt.Sprintf("To keep Platinum status after that you need to make %d bookings between %s and %s",
			item.BookingsToKeepCurrentTier,
			item.BookingsToNextTierDeadlineFrom.Format(utils.LayoutDD_Month_YYYY_NO_DEL),
			item.BookingsToNextTierDeadlineTo.Format(utils.LayoutDD_Month_YYYY_NO_DEL))

		return
	}

	goal = fmt.Sprintf("You will keep Platinum status until %s", item.BookingsToNextTierDeadlineTo.AddDate(1, 0, 0).Format(utils.LayoutDD_Month_YYYY_NO_DEL))
	goalNotes = fmt.Sprintf("To keep Platinum status after that you need to make 120 bookings between %s and %s",
		item.BookingsToNextTierDeadlineTo.Format(utils.LayoutDD_Month_YYYY_NO_DEL),
		item.BookingsToNextTierDeadlineTo.AddDate(1, 0, 0).Format(utils.LayoutDD_Month_YYYY_NO_DEL))

	return
}

func (m *LoyaltyAction) GenerateNextOrdinaryGoal(item *repository.LoyaltyTierReport) (goal string, goalNotes string) {

	goal = fmt.Sprintf("Attain %s Status", utils.LoyaltyStatus(item.ActualStatus+1))
	goalNotes = fmt.Sprintf("Make %d bookings before %s", item.BookingsToNextTier, item.BookingsToNextTierDeadlineTo.Format(utils.LayoutDD_Month_YYYY_NO_DEL))

	return
}

func (m *LoyaltyAction) ProducePromotionTierMessage(item *repository.LoyaltyTierReport) (check bool, goal, goalNotes string) {

	if !item.PromotionToDate.Valid {
		return
	}

	if item.PromotionStatus == constants.LOYALTY_TIER_SILVER {
		return
	}

	if item.BehaviourStatus >= item.PromotionStatus {
		return
	}

	goal = fmt.Sprintf("%s Status", utils.LoyaltyStatus(item.PromotionStatus))
	goalNotes = fmt.Sprintf("You have been awarded a promotional status boost to %s until %s",
		utils.LoyaltyStatus(item.PromotionStatus),
		item.PromotionToDate.Time.Format(utils.LayoutDD_Month_YYYY_NO_DEL))
	check = true

	return
}

func (m *LoyaltyAction) GetTierLevel(profileId, tierLevel int) *repository.LoyaltyTierLevel {

	for _, v := range m.Context.LoyaltyTierLevels {

		if v.ProfileId == profileId && tierLevel == v.TierLevel {
			return v
		}
	}

	return nil
}

/*
func (m *LoyaltyAction) GenerateNextPlatinumGoal_old(agency *repository.Agency, user *repository.User) (goal string, goalNotes string) {

	currentDate := time.Now().UTC()
	currentLocalDate := utils.GetLocalProfileTime(agency.ProfileId, currentDate)

	loyaltyActivationDate := agency.LoyaltyActivatedAt.Time

	if loyaltyActivationDate.Before(user.CreatedAt) {
		loyaltyActivationDate = user.CreatedAt
	}

	loyaltyActivationDate = utils.GetLocalProfileTime(agency.ProfileId, loyaltyActivationDate)

	userTierActivationDate := utils.GetLocalProfileTime(agency.ProfileId, user.LoyaltyTierLevelDate)

	nextYearActivation := time.Date(userTierActivationDate.Year(), loyaltyActivationDate.Month(), loyaltyActivationDate.Day(), 0, 0, 0, 0, loyaltyActivationDate.Location())

	if nextYearActivation.Before(userTierActivationDate) {
		nextYearActivation = nextYearActivation.AddDate(1, 0, 0)
	}

	goal = "Platinum is our Top Tier!"

	if nextYearActivation.After(currentLocalDate) {
		goalNotes = fmt.Sprintf("Your Platinum Status is Locked In Until %s",
			nextYearActivation.AddDate(0, 0, -1).Format(utils.LayoutDD_Month_YYYY_NO_DEL))
	} else {

		lastYearActivation := time.Date(currentLocalDate.Year(), loyaltyActivationDate.Month(), loyaltyActivationDate.Day(), 0, 0, 0, 0, loyaltyActivationDate.Location())

		if lastYearActivation.After(currentLocalDate) {
			lastYearActivation = lastYearActivation.AddDate(-1, 0, 0)
		}

		tierLevel := m.GetTierLevel(agency.ProfileId, repository.LoyaltyTierLevelEnumPlatinum)

		bookingsCounter := m.BookingRepository.GetConfirmedBookingsCounter(agency.Id, user.Id, lastYearActivation)
		remainingBookings := tierLevel.BookingsPerYear - bookingsCounter

		if remainingBookings < 0 {
			remainingBookings = 0
		}

		goalNotes = fmt.Sprintf(
			"Make %d bookings before %s to maintain Platinum",
			tierLevel.BookingsPerYear,
			nextYearActivation.AddDate(1, 0, 1).Format(utils.LayoutDD_Month_YYYY_NO_DEL))
	}

	return
}

*/
