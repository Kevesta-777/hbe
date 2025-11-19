package model

import (
	"roomres/repository"
)

type User struct {
	Id               int    `json:"id"`
	Email            string `json:"email"`
	Password         string `json:"password"`
	Firstname        string `json:"firstname"`
	Lastname         string `json:"lastname"`
	Username         string `json:"username"`
	AgencyId         int    `json:"agencyId" gorm:"column:agency_id"`
	Status           int    `json:"status" gorm:"column:status"`
	Role             string `json:"role" gorm:"column:role"`
	Phone            string `json:"phone"`
	UserSaleTierId   int    `json:"userSaleTierId" gorm:"column:user_sale_tier_id"`
	UserSaleTierName string `json:"userSaleTierName" gorm:"column:user_sale_tier_name"`
	// Settings                string  `json:"settings"`
	RememeberToken          string  `json:"rememberToken" gorm:"column:remember_token"`
	ActiveCampaignContactId int     `json:"activeCampaignContactId" gorm:"column:active_campaign_contact_id"`
	LoyaltyAmountActive     float32 `json:"loyaltyAmountActive" gorm:"column:loyalty_amount_active"`
	LoyaltyAmountPending    float32 `json:"loyaltyAmountPending" gorm:"column:loyalty_amount_pending"`
	// Disabled                bool    `json:"disabled" gorm:"column:disabled"`
	ProfileId  int    `json:"profileId" gorm:"column:profile_id"`
	AgencyName string `json:"agencyName" gorm:"column:agencyname"`

	UserSettingsJson string                   `gorm:"column:settings" json:"settings"`
	UserSettings     *repository.UserSettings `gorm:"-" json:"userSettings"`
	UserDetails      *repository.UserDetails  `gorm:"-" json:"userDetails"`
}

type UserPage struct {
	Total    int     `json:"total"`
	Offset   int     `json:"offset"`
	PageSize int     `json:"pageSize"`
	UserList []*User `json:"userList"`
}

type UserSearch struct {
	Query      string      `json:"query"`
	Limit      int         `json:"limit"`
	Offset     int         `json:"offset"`
	Field      string      `json:"field"`
	FilterList *UserFilter `json:"filterList"`
}

type UserFilter struct {
	AgencyId int `json:"agencyId"`
	Status   int `json:"status"`
}

type LoginResult struct {
	Token string `json:"token"`
	User  *User  `json:"user"`
}
