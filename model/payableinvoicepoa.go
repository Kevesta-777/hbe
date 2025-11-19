package model

type PoaReportRequest struct {
	AgencyId  int  `json:"agencyId"`
	PoaDateId int  `json:"poaDateId"`
	Paid      bool `json:"paid"`
}
