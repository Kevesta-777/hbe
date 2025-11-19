package models

import "roomres/repository"

type Tax struct {
	Type   string
	Amount float32
	Name   string
}

type Surcharge struct {
	Type           string
	Amount         float32
	Name           string
	BillableAmount float32
}

type RoomType struct {
	Rate     *Rate
	ShortRef string // non-unique reference
	Ref      string

	Description            string
	Nights                 int
	Promo                  bool
	Breakfast              bool
	NonRefundable          bool
	CancellationPolicy     string
	FreeCancellationPolicy string
	CancellationDeadline   string
	Notes                  string
	ProviderPayByDate      string

	NormalBeddingOccupancy int
	MaxAdult               int
	MaxAdultWithChildren   int
	MaxChildren            int
	ExtraBeddingOccupancy  int

	SurchargeInfo string
	Inclusions    string
	Exclusions    string
	Benefits      string

	Taxes      []*Tax
	Surcharges []*Surcharge

	RemainingRooms int
	IsPackage      int

	BoardTypeText string

	BedTypes        []*BedType `json:"bedTypes"`
	SelectedBedType string     `json:"selectedBedType"`

	RoomInfo *RoomInfo `json:"roomInfo,omitempty"`

	OriginalRoomCode    string `json:"originalRoomCode"`
	PaymentOptionLink   string //used in rapid payAtHotel part
	DepositPoliciesLink string //used in rapid payAtHotel part

	DepositPolicies []*repository.DepositPolicy `json:"depositPolicies"` //for payAtHotel payment options, only avaialble at providerId = 23

	DetailedCancellationPolicy *repository.DetailedCancellationPolicy
}

type BedType struct {
	Id          string `json:"id"`
	Description string `json:"description"`
}

type RoomInfo struct {
	BeddingInfo string       `json:"beddingInfo"`
	Inclusions  []*Inclusion `json:"inclusions"`
	Promotions  []*Promotion `json:"promotions"`
	Images      []*Image     `json:"images"`
	Beds        []*Bed       `json:"beds"`
}

func (m *RoomInfo) CheckRoomImages() bool {
	return m.Images != nil && len(m.Images) > 0
}

type Bed struct {
	Description string `json:"description"`
}

type Image struct {
	Caption  string `json:"caption"`
	ImageUrl string `json:"imageUrl"`
}

type Promotion struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Remark string `json:"remark"`
}

type Inclusion struct {
	Name string `json:"name"`
}
