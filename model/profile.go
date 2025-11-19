package model

type Profile struct {
	Id           int    `json:"id"`
	Name         string `json:"name"`
	CurrencyCode string `json:"currencyCode"`
}

type ProfilelistPage struct {
	Total       int        `json:"total"`
	Offset      int        `json:"offset"`
	PageSize    int        `json:"pageSize"`
	ProfileList []*Profile `json:"proileList"`
}
