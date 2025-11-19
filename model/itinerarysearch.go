package model

import "time"

const (
	ItinerarySearchStatusAll     int = 0
	ItinerarySearchStatusCurrent int = 1
	ItinerarySearchStatusExpired int = 2

	ItineraryTypeEnumHeld                    int = 1
	ItineraryTypeEnumQuota                   int = 2
	ItineraryTypeEnumTemplate                int = 3
	ItineraryTypeEnumCustom                  int = 4
	ItineraryTypeEnumHeldByMeOnly            int = 5
	ItineraryTypeEnumHeldByCustomerOnly      int = 6
	ItineraryTypeEnumItinerariesAndTemplates int = 7
	ItineraryTypeEnumItineraries             int = 8
)

type ItinerarySearchRequest struct {
	AgencyId      int    `json:"agencyId"`
	UserId        int    `json:"userId"`
	SearchText    string `json:"search"`
	Status        int    `json:"status"`
	ItineraryType int    `json:"itineraryType"`
}

type ItinerarySearchResponse struct {
	Itineraries     []*ItinerarySearchItem `json:"itineraries"`
	HeldItineraries []*ItinerarySearchItem `json:"heldItineraries"`
	TotalCount      int                    `json:"totalCount"`
	Agents          []*User                `json:"agents"`
}

type ItinerarySearchItem struct {
	ItineraryId        int      `json:"id"`
	ItineraryCode      string   `json:"code"`
	AgencyId           int      `json:"agencyId"`
	AgencyName         string   `json:"agencyName"`
	AgentName          string   `json:"agentName"`
	LeadCustomer       string   `json:"leadCustomer"`
	FirstCheckIn       string   `json:"firstCheckIn"`
	NumHotels          int      `json:"numHotels"`
	TemplateAccessType int      `json:"templateAccessType"`
	HotelNames         []string `json:"hotelNames"`
	Guid               string   `json:"guid"`
	QuotaId            int      `json:"quotaId"`
	QuotaLogo          string   `json:"quotaLogo"`
	CustomerViews      int      `json:"customerViews"`
	CustomerLikes      int      `json:"customerLikes"`
	IsCustomerHold     bool     `json:"isCustomerHold"`
	Status             int      `json:"status"`

	CreatedAt time.Time `json:"-"`
}
