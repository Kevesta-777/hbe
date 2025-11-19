package model

import "time"

type SegmentationReportItem struct {
	ColNum                int     `json:"colNum"`
	RowNum                int     `json:"rowNum"`
	NumAgents             int     `json:"numAgents"`
	NumBookings           int     `json:"numBookings"`
	NumAgentsBooked       int     `json:"numAgentsBooked"`
	NumAgentsDidNotBooked int     `json:"numAgentsDidNotBooked"`
	TotalTtvP30d          float64 `json:"totalTtvP30d"`
	TotalProfitP30d       float64 `json:"totalProfitP30d"`
}

type SegmentationMatrixRequest struct {
	ProfileId int `json:"profileId"`
	Status    int `json:"status"`
}

type SegmentationAgentsListsData struct {
	ProfileId int    `json:"profileId"`
	Status    int    `json:"status"`
	RowNum    int    `json:"rowNum"`
	ColNum    int    `json:"colNum"`
	AgentType string `json:"agentType"`
}

type SegmentationListsItem struct {
	AgentId          int       `json:"agentId"`
	Name             string    `json:"name"`
	AgencyName       string    `json:"agencyName"`
	SignUpDate       time.Time `json:"signUpDate"`
	LoyaltyTierLevel string    `json:"loyaltyTierLevel"`
	Status           bool      `json:"status"`
}
type SegmentationAgentsLists struct {
	AgentLists *[]SegmentationListsItem `json:"agentLists"`
}
type AgentsListsSearch struct {
	QueryList *SegmentationAgentsListsData `json:"query"`
	Limit     int                          `json:"limit"`
	Offset    int                          `json:"offset"`
}
type AgentsListsReportPage struct {
	Total             int                      `json:"total"`
	Offset            int                      `json:"offset"`
	PageSize          int                      `json:"pageSize"`
	LoyaltyReportList []*SegmentationListsItem `json:"loyaltyReportList"`
}

// type SegmentationReport struct {
// 	HighSearchNeverBooked   *SegmentationReportItem `json:"highSearchNeverBooked"`
// 	NormalSearchNeverBooked *SegmentationReportItem `json:"normalSearchNeverBooked"`
// 	NoSearchNeverBooked     *SegmentationReportItem `json:"noSearchNeverBooked"`
// 	HighSearchSilver        *SegmentationReportItem `json:"highSearchSilver"`
// 	NormalSearchSilver      *SegmentationReportItem `json:"normalSearchSilver"`
// 	NoSearchSilver          *SegmentationReportItem `json:"noSearchSilver"`
// 	HighSearchGold          *SegmentationReportItem `json:"highSearchGold"`
// 	NormalSearchGold        *SegmentationReportItem `json:"normalSearchGold"`
// 	NoSearchGold            *SegmentationReportItem `json:"noSearchGold"`
// 	HighSearchPlatinum      *SegmentationReportItem `json:"highSerachPlatinum"`
// 	NormalSearchPlatinum    *SegmentationReportItem `json:"normalSerachPlatinum"`
// 	NoSearchPlatinum        *SegmentationReportItem `json:"noSerachPlatinum"`
// }
