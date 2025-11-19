package model

import "roomres/bokun"

type MultiTourCloneBookingInfo struct {
	OriginalBookngId int    `json:"originalBookngId"`
	ActivityName     string `json:"activityName"`
	Passengers       int    `json:"passengers"`
	From             string `json:"from"`
	To               string `json:"to"`
	Currency         string `json:"currency"`
	RateId           int    `json:"rateId"`
	ActivityId       int    `json:"activityId"`

	Paxes           []*PaxRequest          `json:"paxes"`
	CheckoutRequest *bokun.CheckoutRequest `json:"checkoutRequest"`
}
