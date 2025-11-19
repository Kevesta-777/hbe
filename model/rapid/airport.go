package rapid

type AirportsResponse struct {
	Airports map[string]*Airport
}

type Airport struct {
	PropertyIds []string `json:"property_ids"`
}
