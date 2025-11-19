package model

type PriceLogRequest struct {
	UserId       int     `json:"userId"`
	ProviderId   int     `json:"providerId"`
	TypeId       int     `json:"typeId"`
	ActionId     int     `json:"actionId"`
	OriginalRate float32 `json:"originalRate"`
	NewRate      float32 `json:"newRate"`
}
