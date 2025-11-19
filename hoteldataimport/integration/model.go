package integration

import "time"

type Hotel struct {
	Id         int       `gorm:"primary_key;column:id"`
	ProviderId int       `gorm:"column:provider_id"`
	HotelRef   string    `gorm:"column:hotel_ref"`
	Type       int       `gorm:"column:content_item_enum"`
	Data       string    `gorm:"column:content_item_data",sql:"json"`
	UpdatedAt  time.Time `gorm:"column:updated_at"`
}

func (Hotel) TableName() string {
	return "hotel"
}

//images model
type Images struct {
	Images []*Image
}

type Image struct {
	Primary      bool
	Name         string
	Url          string
	ThumbnailUrl string
}

//descriptions model
type Descriptions struct {
	Descriptions []*Description
}

type Description struct {
	Type string
	Body string
}

//facilities
type Facilities struct {
	Facilities []*Facility
}

type Facility struct {
	Name     string
	Category string
	Url      string
}

//general
type General struct {
	Name        string
	StarRating  string
	NumOfRooms  int
	Url         string
	Emails      []string
	Phones      []string
	Latitude    float32
	Longitude   float32
	Remark      string
	ChildPolicy *ChildPolicy
	Image       string
	Thumbnail   string
	CheckIn     string
	CheckOut    string
	Currency    string

	Destinations *Destinations
	Descriptions *Descriptions
	Images       *Images
	Rooms        *Rooms
	Facilities   *Facilities
}

type ChildPolicy struct {
	ChildrenAgeFrom  int
	ChildrenAgeTo    int
	ChildrenStayFree bool
	InfantAge        int
}

//rooms
type Rooms struct {
	Rooms []*Room
}

type Room struct {
	Name              string
	Code              string
	TypeName          string
	Description       string
	OverviewFormatted string `json:"overviewFormatted"`
	BedType           string
	Pictures          []string
	MaxChildren       int
	MaxAdults         int
	MaxExtraBed       int
	MaxInfant         int
	MaxPax            int
	MinPax            int
	MinAdults         int
	MinChildren       int
	NumOfRoom         int

	Images       []*RoomImage  `json:"images"`
	Amenities    []*Amenity    `json:"amenities"`
	Views        []*RoomView   `json:"views"`
	MaxOccupancy *MaxOccupancy `json:"maxOccupancy"`
	RoomSize     *RoomSize     `json:"size"`
}

type MaxOccupancy struct {
	Total    int `json:"total"`
	Children int `json:"children"`
	Adults   int `json:"adults"`
}

type RoomSize struct {
	SquareMeters float32 `json:"squareMeters"`
	SquareFeets  float32 `json:"squareFeets"`
}

type RoomView struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type RoomImage struct {
	Primary bool            `json:"primary"`
	Caption string          `json:"caption"`
	Urls    []*RoomImageUrl `json:"urls"`
}

type RoomImageUrl struct {
	ImageUrl string `json:"imageUrl"`
	Size     string `json:"size"`
}

type Amenity struct {
	Id    string `json:"id"`
	Name  string `json:"name"`
	Value string `json:"value"`
}

//destinations
type Destinations struct {
	Destinations []*Destination
}

type Destination struct {
	Address1    string
	Address2    string
	City        string
	State       string
	Country     string
	CountryCode string
	PostalCode  string
	TimeZone    string
}
