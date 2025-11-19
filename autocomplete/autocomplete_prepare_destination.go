package autocomplete

import (
	"bytes"
	"strings"
)

func (m *AutocompleteManager) PrepareDestination(destination *FoundDestination) *PreparedDestination {

	preparedDestination := m.PrepareDestinationFromIndexedText(destination.IndexedText)

	preparedDestination.Levenshtein = destination.Levenshtein
	preparedDestination.Score = float32(destination.Score)

	return preparedDestination
}

func (m *AutocompleteManager) PrepareDestinationFromIndexedText(indexedText *IndexedText) *PreparedDestination {

	var (
		english     bytes.Buffer
		displayType string
	)

	countryName := m.AllKeywordsDict[indexedText.CountryEnum]
	destinationText := m.AllKeywordsDict[indexedText.DestinationEnum]
	airportCode := m.AllKeywordsDict[indexedText.AirportCodeEnum]
	airportName := m.AllKeywordsDict[indexedText.AirportNameEnum]
	state := m.AllKeywordsDict[indexedText.StateEnum]
	city := m.AllKeywordsDict[indexedText.CityEnum]
	//destinationType := m.CountryDict[int(destination.IndexedText.TypeEnum)]

	country := m.Countries[countryName]
	countryCode := ""

	if country != nil {
		countryCode = country.Code
	}

	switch indexedText.TypeEnum {

	case m.DestTypeAreasEnum,
		m.DestTypeCitiesEnum,
		m.DestTypeNeighborhoodsEnum,
		m.DestTypeCityNeighborsEnum,
		m.DestTypeHighLevelRegionEnum,
		m.DestTypeCountryEnum,
		m.DestTypePOIEnum,
		m.DestTypeProvinceStateEnum:

		english.WriteString(destinationText)

		if city != "" && !strings.Contains(destinationText, city) {

			english.WriteString(", ")
			english.WriteString(city)
		}

		if countryName == "Australia" {

			if state != "" {

				english.WriteString(", ")
				english.WriteString(GetStateAuStateAbbr(state))
			}

			if countryCode != "" {

				english.WriteString(", ")
				english.WriteString(countryCode)
			}
		} else {
			if state != "" {

				english.WriteString(", ")
				english.WriteString(state)
			}

			if countryName == "" {
				english.WriteString(" (all)")
			} else {
				english.WriteString(", ")
				english.WriteString(countryName)
			}
		}

		displayType = DisplayType_CitiesAreas //"Cities/Areas"

	case m.DestTypeAirportsEnum:

		english.WriteString(destinationText)

		english.WriteString(" (")
		english.WriteString(airportCode)

		if airportName != "" {
			english.WriteString("-")
			english.WriteString(airportName)
		}
		english.WriteString(")")

		if countryName == "Australia" {

			if state != "" {
				english.WriteString(", ")
				english.WriteString(GetStateAuStateAbbr(state))
			}
		} else {

			if state != "" {

				english.WriteString(", ")
				english.WriteString(state)
			}
		}

		if countryName == "Australia" {

			english.WriteString(", ")
			english.WriteString(countryCode)

		} else if countryName == "" {

			english.WriteString(" (all)")
		} else {

			english.WriteString(", ")
			english.WriteString(countryName)
		}

		displayType = DisplayType_Airports //"Airports"

	case m.DestTypeStationsEnum:

		english.WriteString(destinationText)

		if countryName == "Australia" {

			if state != "" {
				english.WriteString(", ")
				english.WriteString(GetStateAuStateAbbr(state))
			}
		} else {

			if state != "" {

				english.WriteString(", ")
				english.WriteString(state)
			}
		}

		if countryName == "Australia" {

			english.WriteString(", ")
			english.WriteString(countryCode)

		} else if countryName == "" {

			english.WriteString(" (all)")
		} else {

			english.WriteString(", ")
			english.WriteString(countryName)
		}

		displayType = DisplayType_Stations // "Stations"

	case m.DestTypeHotelsEnum:

		english.WriteString(destinationText)

		if city != "" {
			english.WriteString(", ")
			english.WriteString(city)
		}

		if countryName == "Australia" {

			if state != "" {
				english.WriteString(", ")
				english.WriteString(GetStateAuStateAbbr(state))
			}
		} else {

			if state != "" {
				english.WriteString(", ")
				english.WriteString(state)
			}
		}

		english.WriteString(", ")
		english.WriteString(countryCode)

		displayType = DisplayType_Hotels //"Hotels"

	case m.DestTypeLandmarksEnum:

		english.WriteString(destinationText)

		if countryName == "Australia" {

			if state != "" {
				english.WriteString(", ")
				english.WriteString(GetStateAuStateAbbr(state))
			}
		} else {
			english.WriteString(", ")
			english.WriteString(state)
		}

		if countryName == "Australia" {

			english.WriteString(", ")
			english.WriteString(countryCode)

		} else if countryName == "" {

			english.WriteString(" (all)")
		} else {

			english.WriteString(", ")
			english.WriteString(countryName)
		}

		displayType = DisplayType_POI //"Point Of Interests"

	default:
		panic("Wrong Destination Type")
	}

	preparedDestination := &PreparedDestination{
		Id:            indexedText.Id,
		English:       english.String(),
		Latitude:      indexedText.Lat,
		Longitude:     indexedText.Lon,
		EanHotelCount: indexedText.NumOfHotels,
		DisplayType:   displayType,
		Levenshtein:   0,
		Score:         0,
	}

	return preparedDestination
}
