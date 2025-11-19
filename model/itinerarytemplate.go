package model

type ItineraryTemplateRequest struct {
	ItineraryId  int    `json:"itineraryId"`
	TemplateName string `json:"templateName"`
	AgencyId     int    `json:"agencyId"`
	UserId       int    `json:"userId"`
}

type RequestTemplateNameCheck struct {
	TemplateName string `json:"templateName"`
	AgencyId     int    `json:"agencyId"`
	UserId       int    `json:"userId"`
}

type TemplateAccessDetail struct {
	Profiles          []int `json:"profiles"`
	IncludedAgencies  []int `json:"includedAgencies"`
	ExcludedAgencies  []int `json:"excludedAgencies"`
	ShareDefaultQuote int   `json:"shareDefaultQuote"`
}

type SetTemplateRequest struct {
	Id                   int                   `json:"id"`
	TemplateAccessType   int                   `json:"templateAccessType"`
	TemplateAccessDetail *TemplateAccessDetail `json:"templateAccessDetail"`
}
