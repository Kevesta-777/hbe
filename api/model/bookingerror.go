package model

import "time"

type Bookingerror struct {
	BookingId       int       `json:"bookingId" gorm:"column:booking_id"`
	ResponseMessage string    `json:"responseMessage" gorm:"column:response_message"`
	CreatedAt       time.Time `json:"createdAt" gorm:"column:created_at"`
}

func (Bookingerror) TableName() string {
	return "bookingerror"
}

type BookingerrorPage struct {
	Total         int             `json:"total"`
	Bookingerrors []*Bookingerror `json:"bookingerrors"`
}

type BookingerrorSearch struct {
	Query    string `json:"query"`
	UserView bool   `json:"userView"`
}

type BookingerrorGet struct {
	BookingId int  `json:"bookingId"`
	UserView  bool `json:"userView"`
}
