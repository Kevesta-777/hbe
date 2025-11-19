package autocomplete

type AutocompleteRequestBase struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`
}

type AutocompleteRequest struct {
	AutocompleteRequestBase

	Keyword string `json:"keyword"`
}

type AutocompleteHotelsRequest struct {
	AutocompleteRequestBase

	AutocompleteId int64  `json:"autocompleteId"`
	Keyword        string `json:"keyword"`
}

type AutocompleteIdByHotelIdRequest struct {
	AutocompleteRequestBase

	HotelId string `json:"hotelId"`
}

type AutocompleteResponse struct {
	Destinations []*PreparedDestination `json:"destinations"`
}
