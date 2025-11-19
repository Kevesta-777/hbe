package hotelbeds

import (
	"encoding/json"
	"fmt"
	"roomres/model/hotelbeds"
)

func (m *HotelbedsContentAction) ListFacilities() []*hotelbeds.Facility {

	facilities := []*hotelbeds.Facility{}

	lastTo := 1

	for true {

		err, data := m.HotelbedsClientAction.SendContentRequest(&hotelbeds.Request{
			ContentUrl: m.HotelbedsClientAction.Settings.ContentFacilities,
			From:       lastTo,
			To:         lastTo + BatchSize,
		})

		if err != nil {
			fmt.Println("error", err, string(data))
			break
		}

		var facilitiesResponse *hotelbeds.FacilitiesResponse

		parsingError := json.Unmarshal(data, &facilitiesResponse)

		if parsingError != nil {

			fmt.Println("Parsing Error", parsingError)
			break
		}

		if facilitiesResponse == nil || len(facilitiesResponse.Facilities) == 0 {
			break
		}

		facilities = append(facilities, facilitiesResponse.Facilities...)
		lastTo += BatchSize
	}

	return facilities
}

func (m *HotelbedsContentAction) MapFacilities() map[string]*hotelbeds.Facility {

	mapFacilities := map[string]*hotelbeds.Facility{}

	for _, facility := range m.ListFacilities() {

		if facility.Description == nil {
			continue
		}

		//fmt.Print(facility.Code, "-", facility.FacilityGroupCode, "-", facility.Description.Content, " ")

		key := fmt.Sprintf("%d-%d", facility.Code, facility.FacilityGroupCode)

		mapFacilities[key] = facility
	}

	return mapFacilities
}
