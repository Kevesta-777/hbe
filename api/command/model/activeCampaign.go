package model

import "time"

type OrganizationResponse struct {
	Organizations []*Organization `json:"organizations"`
	Meta          *Meta           `json:"meta"`
}

type OrganizationRequest struct {
	Organization *Organization `json:"organization"`
}

type Organization struct {
	Id   string `json:"id,omitempty"`
	Name string `json:"name"`
}

type ContactResponse struct {
	Contacts []*Contact `json:"contacts"`
	Meta     *Meta      `json:"meta"`
}

type ContactRequest struct {
	Contact *Contact `json:"contact"`
}

type Contact struct {
	Id        string `json:"id,omitempty"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	OrgId     string `json:"orgid"`
	Deleted   string `json:"deleted"`
}

type CustomField struct {
	Id         string `json:"id,omitempty"`
	Type       string `json:"type"`
	Title      string `json:"title"`
	Descript   string `json:"descript"`
	Perstag    string `json:"perstag"`
	IsRequired string `json:"isrequired"`
	Defval     string `json:"defval"`
	Visible    string `json:"visible"`
}

type CustomFieldRequest struct {
	Field *CustomField `json:"field"`
}

type CustomFieldResponse struct {
	Fields []*CustomField `json:"fields"`
	Meta   *Meta          `json:"meta"`
}

type CustomFieldValue struct {
	Id      string `json:"id,omitempty"`
	Contact string `json:"contact"`
	Field   string `json:"field"`
	Value   string `json:"value"`
}

type CustomFieldValueRequest struct {
	FieldValue *CustomFieldValue `json:"fieldValue"`
}

type CustomFieldValueResponse struct {
	FieldValues []*CustomFieldValue `json:"fieldValues"`
	Meta        *Meta               `json:"meta"`
}

type Meta struct {
	Total     string     `json:"total"`
	PageInput *PageInput `json:"page_input"`
}

type PageInput struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type HoldItinerary struct {
	UserId                     int       `json:"UserId" gorm:"column:user_id"`
	AgencyId                   int       `json:"AgencyId" gorm:"column:agency_id"`
	ProfileId                  int       `json:"ProfileId" gorm:"column:profile_id"`
	Email                      string    `json:"Email" gorm:"column:email"`
	ItineraryHoldCode          string    `json:"ItineraryHoldCode" gorm:"column:ItineraryHoldCode"`
	ItineraryHoldGuestName     string    `json:"ItineraryHoldGuestName" gorm:"column:ItineraryHoldGuestName"`
	ItineraryHoldFirstCheckIn  time.Time `json:"ItineraryHoldFirstCheckIn" gorm:"column:ItineraryHoldFirstCheckIn"`
	ItineraryHoldHotelNumber   int       `json:"ItineraryHoldHotelNumber" gorm:"column:ItineraryHoldHotelNumber"`
	ItineraryHoldHotelNames    string    `json:"ItineraryHoldHotelNames" gorm:"column:ItineraryHoldHotelNames"`
	ItineraryHoldTill          time.Time `json:"loyaltyAmountPending" gorm:"column:ItineraryHoldTill"`
	ItineraryHoldHotelPictures string    `json:"ItineraryHoldHotelPictures" gorm:"column:ItineraryHoldHotelPictures"`
}

type NextTier struct {
	UserId             int    `json:"userId" gorm:"column:user_id"`
	Tier               string `json:"tier" gorm:"column:Tier"`
	NextTier           string `json:"nextTier" gorm:"column:NextTier"`
	Email              string `json:"email" gorm:"column:email"`
	BookingsToNextTier int    `json:"bookingsToNextTier" gorm:"column:BookingsToNextTier"`
}
