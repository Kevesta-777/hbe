package hotelprovidercontent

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
	Beds         []*Bed        `json:"beds"`
}

type Bed struct {
	Description string `json:"description"`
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
