package strategy

import "time"

type StrategyGroupRequest struct {
	StrategyGroupId int `json:"strategyGroupId"`

	RequestDate time.Time `json:"requestDate"`

	AgencyId       int `json:"agencyId"`
	UserId         int `json:"userId"`
	StrategyTypeId int `json:"strategyTypeId"`
}

type StrategyGroupResponse struct {
	StrategyGroupId int `json:"strategyGroupId"`

	MarginRules *StrategyGroupMarginRules `json:"marginRules"`
	SearchRules *StrategyGroupSearchRules `json:"searchRules"`
	Parameters  *StrategyGroupParameters  `json:"parameters"`
}

func (m *StrategyGroupResponse) GetParameters() *StrategyGroupParameters {

	if m == nil {
		return nil
	}

	return m.Parameters
}