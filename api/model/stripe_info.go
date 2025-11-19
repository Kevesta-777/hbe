package model

type StripeInfo struct {
	Id             string `json:"id"`
	Amount         int    `json:"amount"`
	AmountCaptured int    `json:"amount_captured"`
	AmountRefunded int    `json:"amount_refunded"`
	Captured       bool   `json:"captured"`
	Paid           bool   `json:"paid"`
	Currency       string `json:"currency"`
}
