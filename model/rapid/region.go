package rapid

import "encoding/json"

const (
	RegionType_continent           = "continent"
	RegionType_country             = "country"
	RegionType_province_state      = "province_state"
	RegionType_high_level_region   = "high_level_region"
	RegionType_multi_city_vicinity = "multi_city_vicinity"
	RegionType_city                = "city"
	RegionType_neighborhood        = "neighborhood"
	RegionType_airport             = "airport"
	RegionType_point_of_interest   = "point_of_interest"
	RegionType_train_station       = "train_station"
	RegionType_metro_station       = "metro_station"
)

var (
	RegionType_RapidToLegacy = map[string]string{
		RegionType_continent:           "Continent",
		RegionType_country:             "Country",
		RegionType_province_state:      "Province (State)",
		RegionType_high_level_region:   "High Level Region",
		RegionType_multi_city_vicinity: "Multi-City (Vicinity)",
		RegionType_city:                "City",
		RegionType_neighborhood:        "Neighborhood",
		RegionType_airport:             "Airport",
		RegionType_point_of_interest:   "Point of Interest",
		RegionType_train_station:       "Train Station",
		RegionType_metro_station:       "Metro Station",
	}
)

func RegionType_To_RapidToLegacy(regionType string) string {

	if legacy, ok := RegionType_RapidToLegacy[regionType]; ok {
		return legacy
	}

	return regionType
}

type Region struct {
	Id              string `json:"id"`
	Type            string `json:"type"`
	Name            string `json:"name"`
	NameFull        string `json:"name_full"`
	CountryCode     string `json:"country_code"`
	IataAirportCode string `json:"iata_airport_code"`

	Coordinates     *CenterCoordinates  `json:"coordinates"`
	//Associations    *Associations       `json:"associations"`
	AssociationsAll map[string][]string `json:"associations"`
	//Descendants    *Descendants        `json:"descendants"`
	DescendantsAll map[string][]string `json:"descendants"`

	Ancestors []*Ancestor `json:"ancestors"`

	//AncestorsAll map[string][]string `json:"ancestors"`

	PropertyIds         []string `json:"property_ids"`
	PropertyIdsExpanded []string `json:"property_ids_expanded"`
}

func (m *Region) Valid() bool {
	return m.Id != ""
}

func (m *Region) GetDecendants(regionType string) []string {

	if m.DescendantsAll != nil && len(m.DescendantsAll) > 0 {

		if itemsIds, ok := m.DescendantsAll[regionType]; ok {
			return itemsIds
		}
	}

	return []string{}
}

func (m *Region) GetAssociations(regionType string) []string {

	if m.AssociationsAll != nil && len(m.AssociationsAll) > 0 {

		if itemsIds, ok := m.AssociationsAll[regionType]; ok {
			return itemsIds
		}
	}

	return []string{}
}

func (m *Region) GetAirportMainCity() string {

	if items := m.GetAncestors(RegionType_multi_city_vicinity); len(items) > 0 {

		return items[0]
	}

	if items := m.GetAssociations(RegionType_multi_city_vicinity); len(items) > 0 {

		return items[0]
	}

	if items := m.GetAncestors(RegionType_city); len(items) > 0 {

		return items[0]
	}

	if items := m.GetAssociations(RegionType_city); len(items) > 0 {

		return items[0]
	}

	return ""
}

func (m *Region) GetAncestors(regionType string) []string {

	var items []string

	if m.Ancestors != nil && len(m.Ancestors) > 0 {

		for _, ancestor := range m.Ancestors {

			if ancestor.Type == regionType {
				items = append(items, ancestor.Id)
			}
		}
	}

	return items
}

func (m *Region) GetParentCityId() string {

	if cities := m.GetAncestors(RegionType_city); len(cities) > 0 {

		return cities[0]
	}

	if items := m.GetAssociations(RegionType_city); len(items) > 0 {

		return items[0]
	}

	return ""
}

func (m *Region) GetParentContinentId() string {

	if items := m.GetAncestors(RegionType_continent); len(items) > 0 {
		return items[0]
	}

	return ""
}

type CenterCoordinates struct {
	CenterLongitude float64 `json:"center_longitude"`
	CenterLatitude  float64 `json:"center_latitude"`
}

type Associations struct {
	POIs []string `json:"point_of_interest"`
	City []string `json:"city"`
}

type Descendants struct {
	HighLevelRegions []string `json:"high_level_region"`
	Cities           []string `json:"city"`
	Neighborhoods    []string `json:"neighborhood"`
	POIs             []string `json:"point_of_interest"`
	Airports         []string `json:"airport"`
}

type Ancestor struct {
	Id   string `json:"id"`
	Type string `json:"type"`
}

func NewRegionFromJson(data string) (*Region, error) {

	var region *Region

	err := json.Unmarshal([]byte(data), &region)

	return region, err
}
