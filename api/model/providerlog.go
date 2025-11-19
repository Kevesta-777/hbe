package model

import (
	"time"

	uuid "github.com/satori/go.uuid"
)

type Providerlog struct {
	Id             int             `json:"id"`
	ProviderId     int             `json:"providerId" gorm:"column:provider_id"`
	RequestTypeId  int             `json:"requestTypeId" gorm:"column:request_type_id"`
	ActionId       uuid.UUID       `json:"actionId,omitempty" gorm:"type:uuid,column:action_id"`
	BookingId      int             `json:"bookingId" gorm:"column:booking_id"`
	DetailsJson    string          `json:"requestDetails" gorm:"column:request_details"`
	RequestDetails *RequestDetails `json:"detail" gorm:"-"`
	RequestedAt    *time.Time      `json:"requestedAt" gorm:"column:requested_at"`
	CreatedAt      *time.Time      `json:"createdAt" gorm:"column:created_at"`
}

type RequestDetails struct {
	RequestBody interface{} `json:"request_body" gorm:"column:request_body"`
}

type ProviderlogSearch struct {
	BookingId int `json:"bookingId"`
}

func (Providerlog) TableName() string {
	return "providerlog"
}
