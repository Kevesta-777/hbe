package loyalty

import (
	"roomres/model"
	"roomres/model/loyalty"
	"roomres/utils"
)

func (m *LoyaltyAction) GetAdminLoyalty(request *loyalty.AdminLoyaltyRequest) *loyalty.AdminLoyaltyResponse {

	response := &loyalty.AdminLoyaltyResponse{}

	response.AdminLoyalty = &loyalty.AdminLoyalty{Settings: &loyalty.DashboardSettings{PointsAmountTemplate: "${{amount}}"}}

	user, agency := m.AuthAction.GetUserAndAgency(request.UserId, request.AgencyId)

	userInfo := m.GetUserLoyaltyInfo(&model.LoyaltyInfoRequest{
		UserId:   request.UserId,
		AgencyId: request.AgencyId,
	})

	nextGoal, nextGoalNotes := m.GenerateNextGoal(agency, user)

	loyaltyReportBookingMarket := m.LoyaltyReportRepository.GetLoyaltyReportBookingMarket(request.UserId, request.AgencyId)

	response.AdminLoyalty.UserInfo = &loyalty.AdminUserInfo{

		FirstName: user.FirstName,
		LastName:  user.LastName,

		PointsAmount:        userInfo.LoyaltyPoints * userInfo.PointsToAmountRatio,
		PendingPointsAmount: userInfo.PendingLoyaltyPoints * userInfo.PointsToAmountRatio,

		TierLevel:       user.LoyaltyTierLevelId,
		TierDisplayName: tierLevels[user.LoyaltyTierLevelId],

		NextGoal:      nextGoal,
		NextGoalNotes: nextGoalNotes,

		TotalPointsEarnedFromAllBookings:   loyaltyReportBookingMarket.TotalPointsEarnedFromAllBookings,
		PointsEverEarnedFromMarketingBonus: loyaltyReportBookingMarket.PointsEverEarnedFromMarketingBonus,
		PointsEverSpentBefore:              loyaltyReportBookingMarket.PointsEverSpentBefore,
		PointsEverSpentAfter:               loyaltyReportBookingMarket.PointsEverSpentAfter,
		MarketingPoints:                    loyaltyReportBookingMarket.MarketingPoints,
		AffilaiteProfile:                   loyaltyReportBookingMarket.AffilaiteProfile,
		CurrentTestGroup:                   loyaltyReportBookingMarket.CurrentTestGroup,
	}

	//add extra fields
	loyaltyTierReports := m.LoyaltyTierRepository.ListTierReportByUserId(request.UserId)
	if len(loyaltyTierReports) > 0 {
		loyaltyTierReport := loyaltyTierReports[0]
		response.AdminLoyalty.UserInfo.LoyaltyActivationDate = loyaltyTierReport.UserLoyaltyActivationAt.Format(utils.LayoutDD_Month_YYYY)
		response.AdminLoyalty.UserInfo.PreviousMembershipYearBookings = loyaltyTierReport.PreviousMembershipYearBookings
		response.AdminLoyalty.UserInfo.CurrentMembershipYearBookings = loyaltyTierReport.CurrentMembershipYearBookings
		response.AdminLoyalty.UserInfo.PromotionStatus = utils.LoyaltyStatus(loyaltyTierReport.PromotionStatus)
		response.AdminLoyalty.UserInfo.BookingsToNextTier = loyaltyTierReport.BookingsToNextTier
	}

	newReq := &loyalty.DashboardRequest{
		AgencyId: request.AgencyId,
		UserId:   request.UserId,
	}
	response.AdminLoyalty.PointsActivity, response.AdminLoyalty.BalanceHistory = m.GeneratePointsActivityAndBalanceHistory(newReq)

	if response.AdminLoyalty.PointsActivity != nil && response.AdminLoyalty.PointsActivity.Items != nil {
		pointsActivity := response.AdminLoyalty.PointsActivity

		response.AdminLoyalty.TotalPointsActivity = len(pointsActivity.Items)

		if request.LastRecord+10 > len(pointsActivity.Items) {
			pointsActivity.Items = pointsActivity.Items[request.LastRecord:]
		} else {
			pointsActivity.Items = pointsActivity.Items[request.LastRecord : request.LastRecord+10]
		}

	} else {
		response.AdminLoyalty.TotalPointsActivity = 0
	}

	return response
}

func (m *LoyaltyAction) ListLoyaltyReport(request *loyalty.LoyaltyReportSearch) ([]*loyalty.LoyaltyReport, []*loyalty.LoyaltyReport, int, error) {

	var profileId, agencyId, agentId int

	loyaltys := []*loyalty.LoyaltyReport{}
	loyaltysTotal := []*loyalty.LoyaltyReport{}

	if request.QueryList != nil {
		profileId = request.QueryList.ProfileId
		agencyId = request.QueryList.AgencyId
		agentId = request.QueryList.AgentId
	} else {
		profileId = 0
		agencyId = 0
		agentId = 0
	}
	res, count, err := m.LoyaltyReportRepository.ListLoyaltyReport(profileId, agencyId, agentId, request.Limit, request.Offset)

	for _, item := range res {
		loyalty := &loyalty.LoyaltyReport{}

		loyalty.ProfileId = item.ProfileId
		loyalty.AgencyId = item.AgencyId
		loyalty.AgentId = item.AgentId
		loyalty.Status = item.Status
		loyalty.Name = item.Name
		loyalty.FirstName = item.FirstName
		loyalty.LastName = item.LastName
		loyalty.Email = item.Email
		loyalty.ActivePoints = item.ActivePoints
		loyalty.PendingPoints = item.PendingPoints
		loyalty.MarketingPoints = item.MarketingPoints
		loyalty.TotalPoints = item.TotalPoints
		loyalty.Stayed = item.Stayed
		loyalty.Total = item.Total
		loyalty.ExpiringIn30DaysPoints = item.PointsExpireIn30Days
		loyalty.Future = item.Future

		loyaltys = append(loyaltys, loyalty)
	}

	totalRes, _, _ := m.LoyaltyReportRepository.ListLoyaltyReportTotal(profileId, agencyId, agentId)

	for _, item := range totalRes {
		loyalty := &loyalty.LoyaltyReport{}

		loyalty.ProfileId = item.ProfileId
		loyalty.AgencyId = item.AgencyId
		loyalty.AgentId = item.AgentId
		loyalty.Status = item.Status
		if item.Status == 1 {
			loyalty.Name = "Live Agents"
		} else {
			loyalty.Name = "Non-Live Agents"
		}
		loyalty.FirstName = item.FirstName
		loyalty.LastName = item.LastName
		loyalty.Email = item.Email
		loyalty.ActivePoints = item.ActivePoints
		loyalty.PendingPoints = item.PendingPoints
		loyalty.MarketingPoints = item.MarketingPoints
		loyalty.TotalPoints = item.TotalPoints
		loyalty.Stayed = item.Stayed
		loyalty.Total = item.Total
		loyalty.ExpiringIn30DaysPoints = item.PointsExpireIn30Days
		loyalty.Future = item.Future

		loyaltysTotal = append(loyaltysTotal, loyalty)
	}

	return loyaltys, loyaltysTotal, count, err
}
