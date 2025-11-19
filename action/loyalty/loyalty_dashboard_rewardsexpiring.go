package loyalty

import (
	"roomres/model"
	"roomres/model/loyalty"
)

func (m *LoyaltyAction) GenerateRewardsExpirings(request *loyalty.Dashboard, userInfo *model.LoyaltyInfoResponse) {
	request.RewardsExpirings = []*loyalty.RewardsExpiring{
		{
			Type:   "this-week",
			Title:  "Rewards to expire this week",
			Amount: userInfo.PointsExpiringThisWeek * userInfo.PointsToAmountRatio,
		},
		{
			Type:   "next-week",
			Title:  "Rewards to expire next week",
			Amount: userInfo.PointsExpiringNextWeek * userInfo.PointsToAmountRatio,
		},
		{
			Type:   "this-month",
			Title:  "Rewards to expire this month",
			Amount: userInfo.PointsExpiringThisMonth * userInfo.PointsToAmountRatio,
		},
		{
			Type:   "next-month",
			Title:  "Rewards to expire next month",
			Amount: userInfo.PointsExpiringNextMonth * userInfo.PointsToAmountRatio,
		},
	}
}
