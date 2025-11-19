package model

type Agency struct {
	Id        int    `json:"id"`
	ProfileId int    `json:"profileId"`
	Name      string `json:"name"`
	Status    int    `json:"status"`
}

type AgencySearchRequest struct {
	ProfileId int   `json:"profileId"`
	Statuses  []int `json:"statuses"`
}

type AgencySearchResponse struct {
	Agencies []*Agency `json:"agencies"`
}

type ProfileActivationRequest struct {
	AgencyId int `json:"agencyId"`
}
