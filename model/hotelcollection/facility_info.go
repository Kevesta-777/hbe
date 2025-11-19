package hotelcollection

type FacilityInfo struct {
	Container *FacilityInfoContainer `json:"c"`
}

type FacilityInfoContainer struct {
	FacilityGroupId []int `json:"fGs"`
}
