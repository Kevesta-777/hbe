package model

type LoyaltyReportSearch struct {
	Month int `json:"month"`
}

type LoyaltyReport struct {
	DateId                         int     `json:"dateId"`
	ProfileId                      int     `json:"profileId"`
	Profile                        string  `json:"profile"`
	PointsPending                  float64 `json:"pointsPending"`
	PointsEarnedCurrent            float64 `json:"pointsEarnedCurrent"`
	PointsEarnedCurrentAll         float64 `json:"pointsEarnedCurrentAll"`
	PointLiveCurrent               float64 `json:"pointLiveCurrent"`
	PointUsedFutureCheckin         float64 `json:"pointUsedFutureCheckin"`
	PointCurrentUsedCurrentCheckin float64 `json:"pointCurrentUsedCurrentCheckin"`
	PointUsedCurrentCheckin        float64 `json:"pointUsedCurrentCheckin"`
	PointTotalBalanceLive          float64 `json:"pointTotalBalanceLive"`
	PointTotalBalancePending       float64 `json:"pointTotalBalancePending"`
	PointTotalBalanceAll           float64 `json:"pointTotalBalanceAll"`
	PointTotalMarketing            float64 `json:"pointTotalMarketing"`
	PointTotalUsedFuture           float64 `json:"pointTotalUsedFuture"`
	PointTotalUsedPast             float64 `json:"pointTotalUsedPast"`
}
