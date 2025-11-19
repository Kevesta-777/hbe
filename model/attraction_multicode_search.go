package model

import (
	attraction2 "roomres/model/attraction"
)

type AttractionMultiCodeSearchRequest struct {
	From string `json:"from"`
	To   string `json:"to"`

	Paxes []*attraction2.Pax `json:"paxes"`

	ActivityCodes []string `json:"activityCode"`

	PageIndex int `json:"pageIndex"`
	PageSize  int `json:"pageSize"`

	Order string `json:"order"`
}
