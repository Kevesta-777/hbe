package loyalty

import "time"

type LoyaltyEarning struct {
	Id       int     `json:"id"`
	AgencyId int     `json:"agencyId"`
	UserId   int     `json:"userId"`
	Points   float32 `json:"points"`
	Details  string  `json:"details"`
	Message  string  `json:"message"`
	// LoyaltyEarningDetails *LoyaltyEarningDetails `json:"-"`
	ObjectType      int       `json:"objectType"`
	ObjectId        int       `json:"objectId"`
	SectionType     int       `json:"sectionType"`
	Status          int       `json:"status"`
	ExpireAt        time.Time `json:"expireAt"`
	CreatedAt       time.Time `json:"createdAt"`
	UserGrantedById int       `json:"userGrantedById"`
	FirstName       string    `json:"firstName"`
	LastName        string    `json:"lastName"`
}

type LoyaltyEarningReportPage struct {
	Total              int               `json:"total"`
	Offset             int               `json:"offset"`
	PageSize           int               `json:"pageSize"`
	LoyaltyEarningList []*LoyaltyEarning `json:"loyaltyEarningList"`
}

type LoyaltyEarningResponse struct {
	LoyaltyEarning *LoyaltyEarning `json:"loyaltyEarning"`
}
