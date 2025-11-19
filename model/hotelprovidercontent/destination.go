package hotelprovidercontent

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
