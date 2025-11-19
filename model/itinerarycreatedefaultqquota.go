package model

type RequestItineraryDefaultQuota struct {
	ItineraryId int `json:"itineraryId"`
	UserId      int `json:"userId"`
	AgencyId    int `json:"agencyId"`
}
