package hotelbeds

type Facility struct {
	Code                 int `json:"code"`
	FacilityGroupCode    int `json:"facilityGroupCode"`
	FacilityTypologyCode int `json:"facilityTypologyCode"`

	Description *Description `json:"description"`
}

type Description struct {
	Content string `json:"content"`
}

type FacilityGroup struct {
	Code        int          `json:"code"`
	Description *Description `json:"description"`
}

type FacilitiesResponse struct {
	Response

	Facilities []*Facility `json:"facilities"`
}
