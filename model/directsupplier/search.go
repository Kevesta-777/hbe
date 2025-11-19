package directsupplier

import (
	"encoding/json"
	"roomres/utils"
	"time"
)

type SearchRequest struct {
	PartnerId  int
	HotelIds   []int
	CheckIn    time.Time
	Los        int
	NumOfRooms int
	Capacity   *RoomCapacity
}

func (m *SearchRequest) Clone() *SearchRequest {
	var searchRequest *SearchRequest
	utils.Clone(m, &searchRequest)
	return searchRequest
}

type SearchResponse struct {
	Request *SearchRequest

	Items []*HotelSearchItem
}

type HotelSearchItem struct {
	HotelId int

	CheapestRoom *Room
}

type RoomCapacity struct {
	Adults       int
	Children     int
	ChildrenAges []int
}

type Room struct {
	Id   int
	Ref  string
	Name string

	Refundable bool

	Meal     bool
	MealName string

	TotalRate        int
	AverageDailyRate int

	Rates      []*Rate
	Allotments []*Allotment

	CancellationPolicy *CancellationPolicy

	// hours
	CancellationDeadlineThreshold int

	LongStayDiscount int

	Notes string
}

func (m *Room) IsEqual(roomRef *RoomRef) bool {
	return roomRef.Id == m.Id && roomRef.Meal == m.Meal && roomRef.Refundable == m.Refundable
}

type RoomRef struct {
	Id         int  `json:"id"`
	Meal       bool `json:"m"`
	Refundable bool `json:"r"`
}

func (m *RoomRef) Encode() (string, error) {
	ref, err := json.Marshal(m)

	if err != nil {
		return "", err
	}

	return string(ref), err
}

func (m *RoomRef) EncodeToString() string {
	ref, _ := m.Encode()

	return ref
}

func NewRoomRef(jsonValue string) (*RoomRef, error) {

	var roomRef *RoomRef

	err := json.Unmarshal([]byte(jsonValue), &roomRef)

	return roomRef, err
}

type Rate struct {
	Date  time.Time
	Value int
}

type Allotment struct {
	Date  time.Time
	Value int
}
