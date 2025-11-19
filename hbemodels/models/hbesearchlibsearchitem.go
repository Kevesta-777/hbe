package models

import (
	"math"
	"roomres/repository"
)

type HotelSearchItem struct {
	SystemHotelId string
	Los           int

	Ota         *Hotel
	SelectedNet *Hotel
	PayAtHotel  *Hotel
	Net         []*Hotel
	Pkg         *Hotel

	NetChannelVariation float32

	TripAdvisorRating              float32
	NetOtaRateDiff                 float32
	NetOtaRateDiffPercentage       float32
	NetOtaCommissionDiff           float32
	NetOtaCommissionDiffPercentage float32
	NetPkgRateDiffPercentage       float32

	IsRecommendation bool
	IsSingleHotel    bool

	LowestPrice  float32
	HighestPrice float32

	SortingIndex float32

	HotelData      *repository.Hotel
	HotelBasicInfo *HotelBasicInfo

	OtaLoyaltyPoints        float32
	NetLoyaltyPoints        float32
	PayAtHotelLoyaltyPoints float32

	LeadPriceSearchIndex      float64
	StarRatingSearchIndex     float64
	SupplierSearchIndex       float64
	NumTimesBookedSearchIndex float64
	RevenueSearchIndex        float64
	NumAgentsBookedIndex      float64
	NumTimesDraftIndex        float64
}

func (m *HotelSearchItem) GetMinMaxNetRate() (minRate, maxRate float32) {

	minRate, maxRate = math.MaxFloat32, 0.0

	for i, _ := range m.Net {

		netRate := m.Net[i]

		if netRate != nil {

			totalNet := netRate.CheapestRoom.Rate.Total + netRate.CheapestRoom.Rate.SurchargeTotal

			if minRate > totalNet {
				minRate = totalNet
			}

			if maxRate < totalNet {
				maxRate = totalNet
			}
		}
	}

	if minRate == math.MaxFloat32 {
		minRate = 0.0
	}

	return minRate, maxRate
}

type HotelSearchItems struct {
	ProfileId          int
	AffiliateProfileId int
	Items              []*HotelSearchItem
	ActionId           string
}
