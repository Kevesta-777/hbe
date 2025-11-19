package rapid

type Dictionary struct {
	Categories        map[string]*Category              `json:"categories"`
	RoomAmenities     map[string]*AmenityDictionaryItem `json:"amenities_rooms"`
	PropertyAmenities map[string]*AmenityDictionaryItem `json:"amenities_property"`
	//images
	//onsite_payment_types
	//amenities_rates
	//room_views
	//attributes_pets
	//attributes_general
	//statistics
	//themes
	//spoken_languages
}

type AmenityDictionaryItem struct {
	Id       string `json:"id"`
	Name     string `json:"name"`
	HasValue bool   `json:"has_value"`
}
