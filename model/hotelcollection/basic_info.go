package hotelcollection

type BasicInfo struct {
	Container *BasicInfoContainer `json:"c"`
}

type BasicInfoContainer struct {
	PropertyType string `json:"pT"`
}
