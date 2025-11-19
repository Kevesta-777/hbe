package model

import (
	"roomres/repository"
	"time"
)

type Providerlog struct {
	Id             int64                      `json:"id"`
	ProviderId     int                        `json:"providerId"`
	RequestTypeId  int                        `json:"requestTypeId"`
	ActionId       string                     `json:"actionId,omitempty"`
	BookingId      int                        `json:"bookingId"`
	DetailsJson    string                     `json:"-"`
	RequestDetails *repository.RequestDetails `json:"detail"`
	RequestedAt    time.Time                  `json:"requestedAt"`
	CreatedAt      time.Time                  `json:"createdAt"`
}

type ProviderActionlog struct {
	Id            int64  `json:"id"`
	Name          string `json:"name"`
	LogData       string `json:"logdata"`
	GeneratedDate string `json:"date"`
	LogTypeName   string `json:"logtypename"`
}

type ProviderlogSearch struct {
	BookingId int `json:"bookingId"`
}

type ProviderActionLogSearch struct {
	ActionId   string `json:"actionId"`
	ProviderId int    `json:"providerId"`
}
