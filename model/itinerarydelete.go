package model

type ItineraryDeleteRequest struct {
	Id int `json:"id"`
}

type ItineraryDeleteResponse struct {
	Id           int    `json:"id"`
	Unsuccessful string `json:"unsuccessful,omitempty"`
}
