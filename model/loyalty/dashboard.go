package loyalty

import (
	"roomres/model"
	"time"
)

type DashboardRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`
}

type DashboardRequestByLimit struct {
	AgencyId   int `json:"agencyId"`
	UserId     int `json:"userId"`
	LastRecord int `json:"lastRecord"`
}

type DashboardResponse struct {
	Dashboard *Dashboard `json:"dashboard"`
}

type Dashboard struct {
	Settings *DashboardSettings `json:"settings"`

	UserInfo *DashboardUserInfo `json:"statusInfo"`

	BalanceHistory   *BalanceHistory    `json:"balanceHistory"`
	PointsActivity   *PointsActivity    `json:"pointsActivity"`
	RewardsExpirings []*RewardsExpiring `json:"rewardsExpirings"`
}

type DashboardSettings struct {
	PointsAmountTemplate string `json:"pointsAmountTemplate"`
}

type DashboardUserInfo struct {
	UserId    int    `json:"userId"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`

	PointsAmount        float32 `json:"pointsAmount"`
	PendingPointsAmount float32 `json:"pendingPointsAmount"`

	TierLevel       int    `json:"tierLevel"`
	TierDisplayName string `json:"tierDisplayName"`

	NextGoal      string `json:"nextGoal"`
	NextGoalNotes string `json:"nextGoalNotes"`
}

type BalanceHistory struct {
	Items []*BalanceHistoryItem `json:"items"`
}

type BalanceHistoryItem struct {
	PointsAmount float32                          `json:"pointsAmount"`
	BalanceDate  string                           `json:"balanceDate"`
	Items        []*BalanceHistoryItemTransaction `json:"items"`

	CreatedAt time.Time `json:"-"`
}
type RewardsExpiring struct {
	Type   string  `json:"type"`
	Title  string  `json:"title"`
	Amount float32 `json:"amount"`
}

type BalanceHistoryItemTransaction struct {
	TransactionType int     `json:"transactionType"`
	Description     string  `json:"description"`
	Ref             string  `json:"ref"`
	PointsAmount    float32 `json:"pointsAmount"`

	CreatedAt time.Time `json:"-"`
}

type PointsActivity struct {
	Items                    []*PointActivityItem       `json:"items"`
	HeldBookingActivityItems []*HeldBookingActivityItem `json:"heldBookingActivityItem"`
}

type HeldBookingActivityItem struct {
	Id                 int     `json:"id"`
	BookingId          string  `json:"bookingId"`
	CustomerName       string  `json:"customerName"`
	HotelName          string  `json:"hotelName"`
	HoldDate           string  `json:"holdDate"`
	Total              float32 `json:"total"`
	CheckIn            string  `json:"checkIn"`
	CheckOut           string  `json:"checkOut"`
	EarnedPointsAmount float32 `json:"earnedPointsAmount"`
	Status             string  `json:"status"`
	UserSaleTierId     int     `json:"userSaleTierId"`

	BookingDetails *PointActivityItemBookingDetails `json:"bookingDetails"`

	CreatedAt time.Time `json:"-"`
}

type PointActivityItem struct {
	Id                 int     `json:"id"`
	BookingId          string  `json:"bookingId"`
	CustomerName       string  `json:"customerName"`
	HotelName          string  `json:"hotelName"`
	BookingDate        string  `json:"bookingDate"`
	Total              float32 `json:"total"`
	CheckIn            string  `json:"checkIn"`
	CheckOut           string  `json:"checkOut"`
	EarnedPointsAmount float32 `json:"earnedPointsAmount"`
	Status             string  `json:"status"`
	StatusComment      string  `json:"statusComment"`

	BookingDetails *PointActivityItemBookingDetails `json:"bookingDetails"`

	CreatedAt time.Time `json:"-"`
}

type PointActivityItemBookingDetails struct {
	Hotel *model.Hotel `json:"hotel"`
	Room  *model.Room  `json:"room"`

	NumOfRooms  int `json:"numOfRooms"`
	NumOfGuests int `json:"numOfGuests"`
}
