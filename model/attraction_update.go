package model

import attraction2 "roomres/model/attraction"

type AttractionUpdateRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	BookingId int                   `json:"bookingId"`
	Email     string                `json:"email"`
	Phone     string                `json:"phone"`
	Paxes     []*PaxRequest         `json:"paxes,omitempty"`
	Answers   []*attraction2.Answer `json:"answers,omitempty"`
}
