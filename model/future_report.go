package model

type FutureReportSearch struct {
	ProfileId int `json:"profileId"`
	DateId    int `json:"dateId"`
}

type FutureReport struct {
	ProfileId       int     `json:"profileId"`
	Profile         string  `json:"profile"`
	Provider        string  `json:"provider"`
	ProviderId      int     `json:"providerId"`
	NumBookings     int     `json:"numBookings"`
	NetCost         float64 `json:"netCost"`
	RrRevenue       float64 `json:"rrRevenue"`
	OtaCommission   float64 `json:"otaCommission"`
	AgentCommission float64 `json:"agentCommission"`
	Profit          float64 `json:"profit"`
}
