package model

type UserProfileExtend struct {
	Id                int    `json:"id"`
	UserId            int    `json:"userId"`
	AgencyId          int    `json:"agencyId"`
	TravelType        string `json:"travelType"`
	DestinationBook   string `json:"destinationBook"`
	DestinationTravel string `json:"destinationTravel"`
	NumberOfBookings  int    `json:"numberOfBookings"`
	Birthday          string `json:"birthday"`
	Country           string `json:"country"`
	State             string `json:"state"`
	Residence         string `json:"residence"`
	StageOfCompletion int    `json:"stageOfCompletion"`
}

type State struct {
	Id          int    `json:"id"`
	CountryCode string `json:"countryCode"`
	State       string `json:"state"`
}

type StateRequest struct {
	CountryCode string `json:"countryCode"`
}

type UserProfileExtendRequest struct {
	UserId   int `json:"userId"`
	AgencyId int `json:"agencyId"`
}
