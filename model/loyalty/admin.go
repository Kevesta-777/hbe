package loyalty

type AdminLoyaltyRequest struct {
	AgencyId   int `json:"agencyId"`
	UserId     int `json:"userId"`
	LastRecord int `json:"lastRecord"`
}

type AdminLoyaltyResponse struct {
	AdminLoyalty *AdminLoyalty `json:"adminLoyalty"`
}
type AdminLoyalty struct {
	Settings *DashboardSettings `json:"settings"`

	UserInfo *AdminUserInfo `json:"statusInfo"`

	BalanceHistory      *BalanceHistory `json:"balanceHistory"`
	PointsActivity      *PointsActivity `json:"pointsActivity,omitempty"`
	TotalPointsActivity int             `json:"totalPointsActivity,omitempty"`
}
type AdminUserInfo struct {
	UserId    int    `json:"userId"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`

	PointsAmount        float32 `json:"pointsAmount"`
	PendingPointsAmount float32 `json:"pendingPointsAmount"`

	TierLevel       int    `json:"tierLevel"`
	TierDisplayName string `json:"tierDisplayName"`

	NextGoal      string `json:"nextGoal"`
	NextGoalNotes string `json:"nextGoalNotes"`

	AgentName                          string  `json:"agentName"`
	Profile                            string  `json:"profile"`
	AgentId                            int     `json:"agentId"`
	Agency                             string  `json:"agency"`
	AffilaiteProfile                   string  `json:"affilaiteProfile"`
	CurrentTestGroup                   string  `json:"currentTestGroup"`
	AgentStatus                        int     `json:"agentStatus"`
	TotalPointsEarnedFromAllBookings   float32 `json:"totalPointsEarnedFromAllBookings"`
	PointsEverEarnedFromMarketingBonus float32 `json:"pointsEverEarnedFromMarketingBonus"`
	PointsEverSpentBefore              float32 `json:"pointsEverSpentBefore"`
	PointsEverSpentAfter               float32 `json:"pointsEverSpentAfter"`
	MarketingPoints                    float32 `json:"marketingPoints"`
	TotalPoints                        float32 `json:"totalPoints"`

	LoyaltyActivationDate          string `json:"loyaltyActivationDate"` //DD-MMM-YYYY format
	PreviousMembershipYearBookings int    `json:"previousMembershipYearBookings"`
	CurrentMembershipYearBookings  int    `json:"currentMembershipYearBookings"`
	PromotionStatus                string `json:"promotionStatus"`
	BookingsToNextTier             int    `json:"bookingsToNextTier"`
}

type LoyaltyReport struct {
	ProfileId              int     `json:"profileId"`
	AgencyId               int     `json:"agencyId"`
	AgentId                int     `json:"agentId"`
	Status                 int     `json:"status"`
	Name                   string  `json:"name"`
	FirstName              string  `json:"firstname"`
	LastName               string  `json:"lastname"`
	Email                  string  `json:"email"`
	ActivePoints           float32 `json:"activePoints"`
	PendingPoints          float32 `json:"pendingPoints"`
	MarketingPoints        float32 `json:"marketingPoints"`
	TotalPoints            float32 `json:"totalPoints"`
	Stayed                 float32 `json:"stayed"`
	Future                 float32 `json:"future"`
	ExpiringIn30DaysPoints float32 `json:"expiringIn30DaysPoints"`
	Total                  float32 `json:"total"`
}

type LoyaltyReportPage struct {
	Total              int              `json:"total"`
	Offset             int              `json:"offset"`
	PageSize           int              `json:"pageSize"`
	LoyaltyReportList  []*LoyaltyReport `json:"loyaltyReportList"`
	LoyaltyReportTotal []*LoyaltyReport `json:"loyaltyReportTotal"`
}

type LoyaltyReportSearch struct {
	QueryList *LoyaltyReportRequest `json:"queryList"`
	Limit     int                   `json:"limit"`
	Offset    int                   `json:"offset"`
}

type LoyaltyReportRequest struct {
	ProfileId int `json:"profileId"`
	AgencyId  int `json:"agencyId"`
	AgentId   int `json:"agentId"`
}
