package rapid

type Hotel struct {
	PropertyId string   `json:"property_id"`
	Name       string   `json:"name"`
	Ratings    *Ratings `json:"ratings"`
	//GuestRating   *GuestRating        `json:"guestRating"`
	Phone         string              `json:"phone"`
	Location      *Location           `json:"location"`
	Images        []*Image            `json:"images"`
	Descriptions  map[string]string   `json:"descriptions"`
	Address       *Address            `json:"address"`
	Rooms         map[string]*Room    `json:"rooms"`
	Amenities     map[string]*Amenity `json:"amenities"`
	Category      *Category           `json:"category"`
	OnsitePayment *Payment            `json:"onsite_payments"`
	Chain         *Chain              `json:"chain"`
	CheckIn       *CheckIn            `json:"checkin"`
	CheckOut      *CheckOut           `json:"checkout"`
	Fees          *Fees               `json:"fees"`
	Policies      *Policies           `json:"policies"`
}

func (m *Hotel) Valid() bool {
	return m.PropertyId != ""
}

type CheckIn struct {
	BeginTime           string `json:"begin_time"`
	EndTime             string `json:"end_time"`
	Instructions        string `json:"instructions"`
	Hour24              string `json:"24_hour"`
	SpecialInstructions string `json:"special_instructions"`
	MinAge              int    `json:"min_age"`
}

type CheckOut struct {
	Time string `json:"time"`
}

type Policies struct {
	KnowBeforeYouGo string `json:"know_before_you_go"`
}

type Fees struct {
	Mandatory string `json:"mandatory"`
	Optional  string `json:"optional"`
}

type Chain struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type Category struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type Payment struct {
	Currency string `json:"currency"`
}

type Address struct {
	Line1       string `json:"line_1"`
	Line2       string `json:"line_2"`
	City        string `json:"city"`
	CountryCode string `json:"country_code"`
	PostalCode  string `json:"postal_code"`
	State       string `json:"state_province_name"`
}

type Amenity struct {
	Id    string `json:"id"`
	Name  string `json:"name"`
	Value string `json:"value"`
}

type Location struct {
	Coordinates *Coordinates `json:"coordinates"`
}

type Coordinates struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type Ratings struct {
	Property *Rating      `json:"property"`
	Guest    *GuestRating `json:"guest"`
}

type Rating struct {
	Type   string `json:"type"`
	Rating string `json:"rating"`
}

type GuestRating struct {
	Count                 int    `json:"count"`
	Overall               string `json:"overall"`
	Cleanliness           string `json:"cleanliness"`
	Service               string `json:"service"`
	Comfort               string `json:"comfort"`
	Condition             string `json:"condition"`
	Neighborhood          string `json:"neighborhood"`
	Amenities             string `json:"amenities"`
	RecommendationPercent string `json:"recommendation_percent"`
}

type Image struct {
	HeroImage bool                  `json:"hero_image"`
	Caption   string                `json:"caption"`
	Links     map[string]*ImageLink `json:"links"`
}

type ImageLink struct {
	Method string `json:"method"`
	Href   string `json:"href"`
}

type Room struct {
	Id           string               `json:"id"`
	Name         string               `json:"name"`
	Occupancy    *Occupancy           `json:"occupancy"`
	BedGroups    map[string]*BedGroup `json:"bed_groups"`
	Amenities    map[string]*Amenity  `json:"amenities"`
	Images       []*Image             `json:"images"`
	Descriptions *Descriptions        `json:"descriptions"`
	Views        map[string]*RoomView `json:"views"`
	Area         *Area                `json:"area"`
}

type Area struct {
	SquareMeters float32 `json:"square_meters"`
	SquareFeet   float32 `json:"square_feet"`
}

type RoomView struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type Descriptions struct {
	Overview string `json:"overview"`
}

type Occupancy struct {
	MaxAllowed *MaxAllowed `json:"max_allowed"`
}

type MaxAllowed struct {
	Total    int `json:"total"`
	Children int `json:"children"`
	Adults   int `json:"adults"`
}

type BedGroup struct {
	Description   string               `json:"description"`
	Configuration []*RoomConfiguration `json:"configuration"`
}

type RoomConfiguration struct {
	Size string `json:"size"`
}
