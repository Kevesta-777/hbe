package model

type ExpediaCheckInReportSearch struct {
	Month int `json:"month"`
}

type ExpediaCheckInReport struct {
	ProfileId       int     `json:"profileId"`
	Profile         string  `json:"profile"`
	Provider        string  `json:"provider"`
	ProviderId      int     `json:"providerId"`
	NumBookings     int     `json:"numBookings"`
	NetCost         float64 `json:"netCost"`
	RrRevenue       float64 `json:"rrRevenue"`
	OtaCommission   float64 `json:"otaCommission"`
	AgentCommission float64 `json:"agentCommission"`
}
