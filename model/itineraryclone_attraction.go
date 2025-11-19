package model

import attraction2 "roomres/model/attraction"

type AttractionCloneBookingInfo struct {
	OriginalBookngId int `json:"originalBookngId"`

	ActivityName string `json:"activityName"`
	Passengers   int    `json:"passengers"`

	From         string `json:"from"`
	To           string `json:"to"`
	RateKey      string `json:"rateKey"`
	ActivityCode string `json:"activityCode"`
	ModalityCode string `json:"modalityCode"`

	Answers []*attraction2.Answer `json:"answers"`
}
