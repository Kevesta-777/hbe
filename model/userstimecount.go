package model

import (
	"time"
)

type UsersTimecount struct {
	UserId       int        `json:"userId"`
	StatDate     *time.Time `json:"statDate,omitempty"`
	ActionTypeId int        `json:"actionTypeId,omitempty"`
	StatCounter  int        `json:"statCounter"`
	FirstName    string     `json:"firstname"`
	LastName     string     `json:"lastname"`
	Email        string     `json:"email"`
}

type UsersTimecountSearchRequest struct {
	DateFrom *time.Time `json:"dateFrom"`
	DateTo   *time.Time `json:"dateTo"`
}
