package repository

type CreditLimit struct {
	PoaCreditLimit            float32 `json:"poaCreditLimit"`
	PoaCurrent                float32 `json:"poaCurrent"`
	PoaCurrentWithItinerary   float32 `json:"poaCurrentWithItinerary"`
	PoaCreditOk               bool    `json:"poaCreditOk"`
	DeferCreditLimit          float32 `json:"deferCreditLimit"`
	DeferCurrent              float32 `json:"deferCurrent"`
	DeferCurrentWithItinerary float32 `json:"deferCurrentWithItinerary"`
	DeferCreditOk             bool    `json:"deferCreditOk"`
}
