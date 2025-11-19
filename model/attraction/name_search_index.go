package attraction

type AttractionSearchIndex struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type AttractionSearchByAdminIndex struct {
	Id              int    `json:"id"`
	DestinationCode string `json:"destinationCode"`
	AttractionCode  string `json:"attractionCode"`
	AttractionName  string `json:"attractionName"`
}

type AttractionSearchIndexRequest struct {
	DestinationCode string `json:"destinationCode"`
	Query           string `json:"query"`
}

type AttractionSearchIndexResponse struct {
	Items []*AttractionSearchIndex `json:"items"`
}

type AttractionSearchByAdminIndexResponse struct {
	Items []*AttractionSearchByAdminIndex `json:"items"`
}
