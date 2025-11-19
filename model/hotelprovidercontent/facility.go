package hotelprovidercontent

//facilities
type Facilities struct {
	Facilities             []*Facility
	CombinedRoomFacilities []*Facility
}

type Facility struct {
	Code     string
	Name     string
	Category string
	Url      string
	Value    string
}
