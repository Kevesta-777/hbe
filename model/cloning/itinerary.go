package cloning

import "roomres/repository"

type Itinerary struct {
	repository.Itinerary
}

type AttractionBooking struct {
	repository.Booking

	AttractionToClone *AttractionToClone `json:"attractionToClone"`
}

type AttractionToClone struct {
	Name         string `json:"name"`
	ModalityName string `json:"modalityName"`
	Address      string `json:"address"`
	PaxInfo      string `json:"paxInfo"`

	Paxes     []*Pax      `json:"paxes"`
	Questions []*Question `json:"questions"`

	Email string `json:"email"`
	Phone string `json:"phone"`
}

type Pax struct {
	Age  int    `json:"age"`
	Type string `json:"type"`

	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

type Question struct {
	Text   string `json:"text"`
	Code   string `json:"code"`
	Answer string `json:"answer"`
}
