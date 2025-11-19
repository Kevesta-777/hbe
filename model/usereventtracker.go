package model

type UserEventTracker struct {
	Id           int                          `json:"id,omitempty"`
	AgencyId     int                          `json:"agencyId"`
	UserId       int                          `json:"userId"`
	EventTypeId  int                          `json:"eventTypeId"`
	EventDetails *UserEventTrackerEventDetail `json:"eventDetails"`
}

type UserEventTrackerEventDetail struct {
	AdId  int `json:"adId"`
	CbiId int `json:"cbiId"`
}
