package model

import (
	"math"
	"roomres/hbemodels/models"
	"roomres/model/hotelprovidercontent"
)

type HotelDetailRoomsResponse struct {
	RoomGroupsByType []*RoomGroupByType `json:"roomGroupsByType"`
	HotelNotes       map[int]string     `json:"hotel_notes,omitempty"`
	RecommendedRooms *RecommendedRooms  `json:"recommendedRooms"`
	Rooms            []*HotelRoom       `json:"rooms"`
}

type RoomGroupByType struct {
	Name          string           `json:"name"`
	RoomInfo      *models.RoomInfo `json:"roomInfo"`
	RoomIndexes   []int            `json:"roomIndexes"`
	CheapestPrice float32          `json:"cheapestPrice"`

	RefundableWithBreakfast      int `json:"refundableWithBreakfast"`
	NonRefundableWithBreakfast   int `json:"nonRefundableWithBreakfast"`
	RefundableWithNoBreakfast    int `json:"refundableWithNoBreakfast"`
	NonRefundableWithNoBreakfast int `json:"nonRefundableWithNoBreakfast"`

	RefundableWithBreakfastImage      int `json:"refundableWithBreakfastImage"`
	NonRefundableWithBreakfastImage   int `json:"nonRefundableWithBreakfastImage"`
	RefundableWithNoBreakfastImage    int `json:"refundableWithNoBreakfastImage"`
	NonRefundableWithNoBreakfastImage int `json:"nonRefundableWithNoBreakfastImage"`

	RefundableWithBreakfastPayLate      int `json:"refundableWithBreakfastPayLate"`
	NonRefundableWithBreakfastPayLate   int `json:"nonRefundableWithBreakfastPayLate"`
	RefundableWithNoBreakfastPayLate    int `json:"refundableWithNoBreakfastPayLate"`
	NonRefundableWithNoBreakfastPayLate int `json:"nonRefundableWithNoBreakfastPayLate"`

	Image *models.Image `json:"image"`

	RoomRateCards []*RoomRateCard `json:"roomRateCards"`
}

func (m *RoomGroupByType) OneOfTheBest(roomIndex int) bool {

	if roomIndex < 0 {
		return false
	}

	return roomIndex == m.RefundableWithBreakfast || roomIndex == m.RefundableWithNoBreakfast ||
		roomIndex == m.NonRefundableWithBreakfast || roomIndex == m.NonRefundableWithNoBreakfast ||
		roomIndex == m.RefundableWithBreakfastImage || roomIndex == m.RefundableWithNoBreakfastImage ||
		roomIndex == m.NonRefundableWithBreakfastImage || roomIndex == m.NonRefundableWithNoBreakfastImage ||
		roomIndex == m.RefundableWithBreakfastPayLate || roomIndex == m.RefundableWithNoBreakfastPayLate ||
		roomIndex == m.NonRefundableWithBreakfastPayLate || roomIndex == m.NonRefundableWithNoBreakfastPayLate
}

type RoomRateCard struct {
	RoomId                       string                     `json:"roomId"`
	RoomInfo                     *models.RoomInfo           `json:"roomInfo"`
	ProviderRoomInfo             *hotelprovidercontent.Room `json:"providerRoomInfo,omitempty"`
	RefundableWithBreakfast      int                        `json:"refundableWithBreakfast"`
	NonRefundableWithBreakfast   int                        `json:"nonRefundableWithBreakfast"`
	RefundableWithNoBreakfast    int                        `json:"refundableWithNoBreakfast"`
	NonRefundableWithNoBreakfast int                        `json:"nonRefundableWithNoBreakfast"`
	RoomIndexes                  []int                      `json:"-"`
}

func (m *RoomRateCard) RatesCounter() int {

	counter := 0

	if m.RefundableWithBreakfast >= 0 {
		counter++
	}

	if m.NonRefundableWithBreakfast >= 0 {
		counter++
	}

	if m.RefundableWithNoBreakfast >= 0 {
		counter++
	}

	if m.NonRefundableWithNoBreakfast >= 0 {
		counter++
	}

	return counter
}

func (m *RoomRateCard) CheckRoomImages() bool {
	return m.RoomInfo != nil && m.CheckRoomImages()
}

func (m *RoomRateCard) GetCheapestRate(rooms []*HotelRoom) float32 {

	var cheapestRate float32 = math.MaxFloat32

	if m.RefundableWithNoBreakfast >= 0 && rooms[m.RefundableWithNoBreakfast].Total < cheapestRate {
		cheapestRate = rooms[m.RefundableWithNoBreakfast].Total
	}

	if m.RefundableWithBreakfast >= 0 && rooms[m.RefundableWithBreakfast].Total < cheapestRate {
		cheapestRate = rooms[m.RefundableWithBreakfast].Total
	}

	if m.NonRefundableWithNoBreakfast >= 0 && rooms[m.NonRefundableWithNoBreakfast].Total < cheapestRate {
		cheapestRate = rooms[m.NonRefundableWithNoBreakfast].Total
	}

	if m.NonRefundableWithBreakfast >= 0 && rooms[m.NonRefundableWithBreakfast].Total < cheapestRate {
		cheapestRate = rooms[m.NonRefundableWithBreakfast].Total
	}

	return cheapestRate
}
