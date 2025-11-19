package model

import (
	"encoding/json"
	"fmt"
	"roomres/repository"
	"roomres/utils"
	"time"
)

type DsRoomsRequest struct {
	HotelId int `json:"hotelId"`
}

type DsSelectedAvailabilityRow struct {
	AvailabilityId int       `json:"availability_id"`
	RateId         int       `json:"rate_id"`
	DateFrom       time.Time `json:"date_from"`
	Id             int       `json:"id"` // Room ID
}

type DsUpdateRow struct {
}
type DsAvailabilityBatchUpdateRequest struct {
	SelectedRows            []*DsSelectedAvailabilityRow `json:"selectedRows"`
	Allocation              int                          `json:"allocation"`
	Meal                    bool                         `json:"meal"`
	Flexible                bool                         `json:"flexible"`
	MealPremium             float32                      `json:"meal_premium"`
	FlexiblePremium         float32                      `json:"flexible_premium"`
	Rate                    float32                      `json:"rate"`
	AllocationSelected      bool                         `json:"allocation_selected"`
	RateSelected            bool                         `json:"rate_selected"`
	MealSelected            bool                         `json:"meal_selected"`
	MealPremiumSelected     bool                         `json:"meal_premium_selected"`
	FlexiblePremiumSelected bool                         `json:"flexible_premium_selected"`
	FlexibleSelected        bool                         `json:"flexible_selected"`
	MinStay                 int                          `json:"min_stay"`
}

type UpdatHcnRequest struct {
	BookingId int    `json:"booking_id"`
	Hcn       string `json:"hcn"`
}

type DsHotelsSearchRequest struct {
	SearchWord string `json:"search_word"`
}

type DsRoomView struct {
	Id                            int           `json:"id"`
	PartnerId                     int           `json:"partner_id"`
	HotelId                       int           `json:"hotel_id"`
	Code                          string        `json:"code"`
	Name                          string        `json:"name"`
	MaxOccupancy                  int           `json:"max_occupancy"`
	MaxAdults                     int           `json:"max_adults"`
	MaxChildren                   int           `json:"max_children"`
	MealName                      string        `json:"meal_name"`
	CancellationDeadlineThreshold int           `json:"cancellation_deadline_threshold"`
	ChildAgePolicy                int           `json:"child_age_policy"`
	RoomDetails                   *DsRoomDetail `json:"room_details"`
	MinStay                       int           `json:"min_stay"`
	LongStayDiscount              int           `json:"long_stay_discount"`
	RoomNote                      string        `json:"room_note"`
}

type DsRoomImage struct {
	PreviewUrl string `json:"previewUrl"`
	Url        string `json:"url"`
}

type DsRoomDetails struct {
	RoomDetails *DsRoomDetail `json:"room_details"`
}

type DsRoomRateItem struct {
	Id              int       `json:"id"`
	Date            time.Time `json:"date_from"`
	Allocation      int       `json:"allocation"`
	Sold            int       `json:"sold"`
	Cost            int       `json:"cost"`
	Meal            bool      `json:"meal"`
	Flexible        bool      `json:"flexible"`
	MealPremium     float32   `json:"meal_premium"`
	FlexiblePremium float32   `json:"flexible_premium"`
	Rate            float32   `json:"rate"`
	Available       int       `json:"available"`
	AvailabilityId  int       `json:"availability_id"`
	RateId          int       `json:"rate_id"`
}

type DsHotelView struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type DsBookingView struct {
	Id        int       `json:"booking_id"`
	CheckIn   time.Time `json:"checkin"`
	CheckOut  time.Time `json:"checkout"`
	HotelName string    `json:"hotel_name"`
	GuestName string    `json:"guest_name"`
}

type DsRoomRequest struct {
	Id                            int           `json:"id"`
	PartnerId                     int           `json:"partner_id"`
	HotelId                       int           `json:"hotel_id"`
	Code                          string        `json:"code"`
	Name                          string        `json:"name"`
	MaxOccupancy                  int           `json:"max_occupancy"`
	MaxAdults                     int           `json:"max_adults"`
	MaxChildren                   int           `json:"max_children"`
	MealName                      string        `json:"meal_name"`
	RoomDetail                    *DsRoomDetail `json:"room_details"`
	ChildAgePolicy                int           `json:"child_age_policy"`
	CancellationDeadlineThreshold int           `json:"cancellation_deadline_threshold"`
	LongStayDiscount              int           `json:"long_stay_discount"`
	MinStay                       int           `json:"min_stay"`
	RoomNote                      string        `json:"room_note"`
}

type DsRoomDetailRequest struct {
	HotelId       int       `json:"hotel_id"`
	RoomId        int       `json:"room_id"`
	AgencyId      int       `json:"agency_id"`
	SelectedMonth int       `json:"selected_month"`
	SelectedYear  int       `json:"selected_year"`
	DateFrom      time.Time `json:"date_from"`
	DateTo        time.Time `json:"date_to"`
}

type DsMonth struct {
	Year         int    `json:"year"`
	Month        int    `json:"month"`
	DisplayValue string `json:"display_value"`
}

type DsRateUpdateRequest struct {
	AvailabilityId  int     `json:"availability_id"`
	RateId          int     `json:"rate_id"`
	RoomId          int     `json:"room_id"`
	Available       int     `json:"available"`
	Rate            float32 `json:"rate"`
	MealPremium     float32 `json:"meal_premium"`
	Meal            bool    `json:"meal"`
	Flexible        bool    `json:"flexible"`
	FlexiblePremium float32 `json:"flexible_premium"`
	Allocation      int     `json:"allocation"`
}

type DsRateUpdateResult struct {
	Available int     `json:"avaliable"`
	Rate      float32 `json:"rate"`
}
type DsRoomDetail struct {
	Images []*DsRoomImage `json:"images"`
}
type DsRoomDb struct {
	DsRoom       *repository.DsRoom
	DsRoomDetail *DsRoomDetail
}

func NewRoomDetailsFromJson(data string) (*DsRoomDetail, error) {
	var dsRoomDetail *DsRoomDetail
	err := json.Unmarshal([]byte(data), &dsRoomDetail)
	fmt.Println("data before parsing--->", data)
	// fmt.Println("parsed dsRoomDetails--->", len(dsRoomDetails))
	return dsRoomDetail, err
}

func NewDsRoomDetailDb(dsRoom *repository.DsRoom) (*DsRoomDb, error) {

	dsRoomDetail, error := NewRoomDetailsFromJson(dsRoom.RoomDetailJson)
	return &DsRoomDb{
		DsRoom:       dsRoom,
		DsRoomDetail: dsRoomDetail,
	}, error
}

func (m *DsRoomDb) Serialize() {
	if m.DsRoom == nil {
		return
	}
	m.DsRoom.RoomDetailJson = utils.EmptyJson
	if m.DsRoomDetail != nil {
		data, err := json.Marshal(m.DsRoomDetail)
		if err == nil {
			m.DsRoom.RoomDetailJson = string(data)
		}
	}
}
