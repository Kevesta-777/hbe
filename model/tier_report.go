package model

type TierReportSearch struct {
	AgentId int `json:"agentId"`
}

type TierReport struct {
	ProfileId                     int    `json:"profileId"`
	AgentId                       int    `json:"agentId"`
	AgentEmail                    string `json:"agentEmail"`
	AgencyId                      int    `json:"agencyId"`
	PreviousMembershipYearBooking int    `json:"previousMembershipYearBooking"`
	CurrentMembershipYearBooking  int    `json:"currentMembershipYearBooking"`
	PromotionStatus               string `json:"promotionStatus"`
	ActualStatus                  string `json:"actualStatus"`
	BehaviourStatus               string `json:"behaviourStatus"`
	CurrentLiveStatus             string `json:"currentLiveStatus"`
}
