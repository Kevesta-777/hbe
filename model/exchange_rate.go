package model

import "time"

type ExchangeRate struct {
	Id           int       `json:"id"`
	CurrencyFrom string    `json:"currencyFrom"`
	CurrencyTo   string    `json:"currencyTo"`
	ExchangeRate float32   `json:"exchangeRate"`
	UpdatedAt    time.Time `json:"updatedAt,omitempty"`
}
