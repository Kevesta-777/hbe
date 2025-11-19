package model

import (
	"encoding/json"
	"roomres/repository"
	"roomres/utils"
	"strings"
	"time"
)

type User struct {
	Id        int       `json:"id"`
	Email     string    `json:"email"`
	Password  string    `json:"password"`
	Firstname string    `json:"firstname"`
	Lastname  string    `json:"lastname"`
	Username  string    `json:"username"`
	AgencyId  int       `json:"agencyId" gorm:"column:agency_id"`
	Status    int       `json:"status"`
	Role      string    `json:"role"`
	Phone     string    `json:"phone"`
	CreatedAt time.Time `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt time.Time `json:"updatedAt" gorm:"column:updated_at"`
	// Settings                string  `json:"settings"`
	RememeberToken          string  `json:"rememberToken" gorm:"column:remember_token"`
	ActiveCampaignContactId int     `json:"activeCampaignContactId" gorm:"column:active_campaign_contact_id"`
	LoyaltyAmountActive     float32 `json:"loyaltyAmountActive" gorm:"column:loyalty_amount_active"`
	LoyaltyAmountPending    float32 `json:"loyaltyAmountPending" gorm:"column:loyalty_amount_pending"`
	LoyaltyPointsSpent      float32 `json:"loyaltyPointsSpent" gorm:"column:loyalty_points_spent"`
	LoyaltyPointsEarned     float32 `json:"loyaltyPointsEarned" gorm:"column:loyalty_points_earned"`

	TotalBookingsSinceJoining  int     `json:"totalBookingsSinceJoining" gorm:"column:total_bookings_since_joining"`
	TotalNumberOfBookings      int     `json:"totalNumberOfBookings" gorm:"column:total_number_of_bookings"`
	TotalRevenueValue          float32 `json:"totalRevenueValue" gorm:"column:total_revenue"`
	TotalProfitValue           float32 `json:"totalProfitValue" gorm:"column:total_profit"`
	Last90DaysNumberOfBookings int     `json:"last90DaysNumberOfBookings" gorm:"column:last90days_number_of_bookings"`
	Last90DaysRevenueValue     float32 `json:"last90DaysRevenueValue" gorm:"column:last90days_revenue"`
	Last90DaysProfitValue      float32 `json:"last90DaysProfitValue" gorm:"column:last90days_profit"`
	Last7DaysNumberOfBookings  int     `json:"last7DaysNumberOfBookings" gorm:"column:last7days_number_of_bookings"`
	Last7DaysRevenueValue      float32 `json:"last7DaysRevenueValue" gorm:"column:last7days_revenue"`
	Last7DaysProfitValue       float32 `json:"last7DaysProfitValue" gorm:"column:last7days_profit"`
	DaysSinceLastBooking       int     `json:"daysSinceLastBooking" gorm:"column:days_since_last_booking"`
	// Disabled                bool    `json:"disabled" gorm:"column:disabled"`
	ProfileId  int    `json:"profileId" gorm:"column:profile_id"`
	AgencyName string `json:"agencyName" gorm:"column:agencyname"`

	UserSettingsJson string                   `gorm:"column:settings" json:"settings"`
	UserSettings     *repository.UserSettings `gorm:"-" json:"userSettings"`

	AgencyPhone         string         `json:"AgencyPhone" gorm:"column:agency_phone"`
	AgencyType          int            `json:"AgencyType" gorm:"column:agency_type_id"`
	AgencySuburb        string         `json:"AgencySuburb" gorm:"column:agency_suburb"`
	AgencyState         string         `json:"AgencyState" gorm:"column:agency_state"`
	AffiliateProfileId  string         `json:"AffiliateProfileId" gorm:"column:affiliate_profile_id"`
	AgencySettingsJson  string         `gorm:"column:agency_settings" json:"AgencySettings"`
	BookingsToNextTier  string         `gorm:"column:bookings_to_next_tier" json:"BookingsToNextTier"`
	Last90DaysSearches  int            `json:"Last90DaysSearches" gorm:"column:stats_last90days_searches"`
	Last21DaysSearches  int            `json:"Last21DaysSearches" gorm:"column:stats_last21days_searches"`
	Last7DaysSearches   int            `json:"Last7DaysSearches" gorm:"column:stats_last7days_searches"`
	LastSearchAt        utils.NullTime `json:"LastSearchAt" gorm:"column:stats_last_search_at"`
	DaysSinceLastSearch int            `json:"DaysSinceLastSearch" gorm:"column:stats_days_since_last_search"`

	// user_profile_extend
	UserTravelType        string    `json:"UserTravelType" gorm:"column:user_travel_type"`
	UserDestinationBook   string    `json:"UserDestinationBook" gorm:"column:user_destination_book"`
	UserDestinationTravel string    `json:"UserDestinationTravel" gorm:"column:user_destination_travel"`
	UserBirthday          time.Time `json:"UserBirthday" gorm:"column:user_birthday"`
	UserCountry           string    `json:"UserCountry" gorm:"column:user_country"`
	UserResidence         string    `json:"UserResidence" gorm:"column:user_residence"`
	UserState             string    `json:"UserState" gorm:"column:user_state"`
}

type UsersStats struct {
	UserId             int            `json:"userId" gorm:"column:user_id"`
	Last90DaysSearches int            `json:"last90DaysSearches" gorm:"column:last90days_searches"`
	Last21DaysSearches int            `json:"last21DaysSearches" gorm:"column:last21days_searches"`
	Last7DaysSearches  int            `json:"last7DaysSearches" gorm:"column:last7days_searches"`
	LastSearchAt       utils.NullTime `json:"lastSearchAt" gorm:"column:last_search_at"`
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

type BookingHistory struct {
	UserId string `json:"UserId" gorm:"column:user_id"`
	ResVal string `json:"ResVal" gorm:"column:res_val"`
}

type DateGroup struct {
	UserId string    `json:"UserId" gorm:"column:user_id"`
	ResVal time.Time `json:"ResVal" gorm:"column:res_val"`
}

func (m *User) IsEnettSet() int {
	var s map[string]*json.RawMessage

	err := json.Unmarshal([]byte(m.AgencySettingsJson), &s)

	if err != nil {
		return 0
	}

	if enettEcn, ok := s["enett_ecn"]; ok {
		if strings.Trim(string(*enettEcn), "\"") != "" {
			return 1
		}
	}

	return 0
}

func (m *User) GetDaysSinceLastSearch() int {
	if m.LastSearchAt.Valid == true {
		return int(time.Now().UTC().Sub(m.LastSearchAt.Time).Hours() / 24)
	} else {
		return 1000000
	}
}
