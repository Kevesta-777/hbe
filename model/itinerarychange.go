package model

type ItineraryChangeRequest struct {
	Id       int    `json:"id"`
	Code     string `json:"code"`
	AgencyId int    `json:"agencyId"`
	UserId   int    `json:"userId"`
}

type ItineraryChangeResponse struct {
	Id int `json:"id"`
}
