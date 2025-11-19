package hotelprovidercontent

//general
type General struct {
	Name        string
	StarRating  string
	Category    string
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
}

type ChildPolicy struct {
	ChildrenAgeFrom  int
	ChildrenAgeTo    int
	ChildrenStayFree bool
	InfantAge        int
}
