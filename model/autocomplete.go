package model

type AutocompleteDestination struct {
	Id   int64    `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}


type AutocompleteDestinationResponse struct {

	Destinations []*AutocompleteDestination `json:"destinations"`
}