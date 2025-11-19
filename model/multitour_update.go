package model

import "roomres/bokun"

type MultitourUpdateRequest struct {
	AgencyId         int                       `json:"agencyId"`
	UserId           int                       `json:"userId"`
	BookingId        int                       `json:"bookingId"`
	Paxes            []*PaxRequest             `json:"paxes,omitempty"`
	ActivityBookings []*ActivityBookingAnswers `json:"activityBookings"`
}

type ActivityBookingAnswers struct {
	Answers       []*bokun.AnswerDto           `json:"answers,omitempty"`
	PickupAnswers []*bokun.AnswerDto           `json:"pickupAnswers,omitempty"`
	Passengers    []*bokun.PassengerAnswersDto `json:"passengers,omitempty"`
}
