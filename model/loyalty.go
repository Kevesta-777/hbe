package model

import (
	"roomres/repository"
	"roomres/utils"
	"time"
)

type EarningContext struct {
	ProfileId          int `json:"profileId"`
	AffiliateProfileId int `json:"affiliateProfileId"`
	ProviderId         int `json:"providerId"`
	AgencyId           int `json:"agencyId"`
	UserId             int `json:"userId"`

	ContextDate time.Time      `json:"-"`
	CheckOut    utils.NullTime `json:"-"`

	Items []*EarningContextItem `json:"items"`

	LoyaltyTierLevel int `json:"loyaltyTierLevel"`
}

type EarningContextItem struct {
	HotelId        int     `json:"hotelId"`
	ProviderId     int     `json:"providerId"`
	AutocompleteId int     `json:"autocompleteId"`
	Commission     float32 `json:"commission"`
	BookingAmount  float32 `json:"bookingAmount"`

	Tag interface{} `json:"tag"`
}

type EarningCalculations struct {
	Context *EarningContext

	Items []*EarningCalculationItem
}

type EarningCalculationItem struct {
	ContextItem *EarningContextItem

	PromotionId      int
	PromotionMessage string

	EarningPoints float32

	//ExpirationDate time.Time

	Sections []*EarningCalculationItemSection
}

type EarningCalculationItemSectionType int

const (
	EarningCalculationItemSectionTypeBase      EarningCalculationItemSectionType = 1
	EarningCalculationItemSectionTypePromotion EarningCalculationItemSectionType = 2
)

type EarningCalculationItemSection struct {
	SectionType EarningCalculationItemSectionType

	ExpirationDate time.Time
	EarningPoints  float32
}

type LoyaltyInfoRequest struct {
	AgencyId       int  `json:"agencyId"`
	UserId         int  `json:"userId"`
	IncludeDetails bool `json:"includeDetails"`
}

type LoyaltyInfoResponse struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	PointsToAmountRatio  float32 `json:"pointsToAmountRatio"`
	LoyaltyPoints        float32 `json:"loyaltyPoints"`
	BonusPoints          float32 `json:"-"`
	RelocationPoints     float32 `json:"-"`
	PendingLoyaltyPoints float32 `json:"pendingLoyaltyPoints"`
	UserTier             int     `json:"userTier"`

	EarningDetails *EarningDetails `json:"details"`

	IsLoyaltyActive int `json:"ila"`

	LatestExpirationDate time.Time `json:"-"`

	PointsExpiringThisWeek   float32 `json:"-"`
	PointsExpiringNextWeek   float32 `json:"-"`
	PointsExpiringThisMonth  float32 `json:"-"`
	PointsExpiringNextMonth  float32 `json:"-"`
	PointsExpiringNext30Days float32 `json:"-"`
}

func (m *LoyaltyInfoResponse) SetLoyaltyActive(value bool) {

	if value {
		m.IsLoyaltyActive = 1
	} else {
		m.IsLoyaltyActive = 0
	}
}

type SegmentationHistoryItem struct {
	Id        int       `gorm:"column:id"`
	UserID    int       `gorm:"column:user_id"`
	RowNum    int       `gorm:"column:row_num"`
	ColNum    int       `gorm:"column:col_num"`
	CreatedAt time.Time `gorm:"column:signup_date"`
}
type EarningDetails struct {
	Items []*EarningDetailsItem `json:"items"`
}

type EarningDetailsItem struct {
	Description string `json:"description"`
}

type AvailableEarnings struct {
	Items []*AvailableEarning
}

type AvailableEarning struct {
	Earning *repository.LoyaltyEarning

	AvailablePoints float32
}

type EarningCalculationContext struct {
	ContextDate time.Time
}
