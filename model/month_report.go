package model

import "time"

type MonthReportSearch struct {
	Month      int `json:"month"`
	ReportType int `json:"reportType"`
	ProfileId  int `json:"profileId"`
	RawData    int `json:"rawData"`
}

type RptDate struct {
	PeriodTypeId int       `json:"periodTypeId"`
	DateValue    time.Time `json:"dateValue"`
}

type RptBookingReport struct {
	ProfileId       int     `json:"profileId"`
	ReportTypeId    int     `json:"reportTypeId"`
	ReportType      string  `json:"reportType"`
	Profile         string  `json:"profile"`
	Month           string  `json:"month"`
	Provider        string  `json:"provider"`
	DateFromId      int     `json:"dateFromId"`
	DateToId        int     `json:"dateToId"`
	ProviderId      int     `json:"providerId"`
	NumBookings     int     `json:"numBookings"`
	NumRoomnights   int     `json:"numRoomnights"`
	NetCost         float64 `json:"netCost"`
	RrRevenue       float64 `json:"rrRevenue"`
	OtaCommission   float64 `json:"otaCommission"`
	AgentCommission float64 `json:"agentCommission"`
	RrCommission    float64 `json:"rrCommission"`
	RrProfit        float64 `json:"rrProfit"`
	PointsEarned    float64 `json:"pointsEarned"`
}
