package model

type CarRentalCloneBookingInfo struct {
	OriginalBookngId int `json:"originalBookngId"`

	From          string `json:"from"`
	To            string `json:"to"`
	HasAdditional bool   `json:"hasAdditional"`

	Firstname  string `json:"firstname"`
	Lastname   string `json:"lastname"`
	Birthdate  string `json:"birthdate"`
	Street     string `json:"street"`
	Address    string `json:"address"`
	City       string `json:"city"`
	PostalCode string `json:"postalCode"`
	StateCode  string `json:"stateCode"`
	Country    string `json:"country"`
	Firstname2 string `json:"firstname2"`
	Lastname2  string `json:"lastname2"`
	Birthdate2 string `json:"birthdate2"`
}
