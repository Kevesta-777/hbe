package local

import (
	"database/sql"
	"fmt"
	"roomres/model/rapid"
	"roomres/repository"
	"strconv"
	"sync"
	"time"
)

var (
	/*
		ContinentRegionIds = []string{
			"6023185",
			"11700",
			"6023099",
			"6023180",
			"6022969",
			"6022967",
			"6023181",
			"6023182",
			"500001",
			"6023117",
		}

	*/

	/*
		ContinentRegionIds = []string{
			"6023185",
			"11700",
			"6023099",
			"6023180",
			"6022969",
			"6022967",
			"6023181",
			"6023182",
			"500001",
			"6023117",
		}*/

	ContinentRegionIds = []string{"6258515"}

	NormalOptions = []string{"details"}

	PropertyMappingsOptions     = []string{"details", "property_ids", "property_ids_expanded"}
	PropertyMappingsOnlyOptions = []string{"property_ids", "property_ids_expanded"}
	PropertyMappingsOnlyExtendedOptions = []string{"property_ids_expanded"}

	RapidToEanMappings map[int][]int
)

type RegionPair struct {
	RegionId     string
	RegionType   string
	ParentRegion *rapid.Region
}

func (m *LocalContentAction) LoadRapidToEanMappings() {

	allMappings := m.HotelRapidMappingRepository.ListAll()

	rapidToEanMappings := map[int][]int{}

	for _, mapping := range allMappings {

		if _, ok := rapidToEanMappings[mapping.RapidHotelId]; !ok {
			rapidToEanMappings[mapping.RapidHotelId] = []int{}
		}

		rapidToEanMappings[mapping.RapidHotelId] = append(rapidToEanMappings[mapping.RapidHotelId], mapping.HotelId)
	}

	RapidToEanMappings = rapidToEanMappings
}

func (m *LocalContentAction) RefreshRegions() {

	m.LoadRapidToEanMappings()

	for _, id := range ContinentRegionIds {

		regionStack := []*RegionPair{{RegionId: id, RegionType: "continent"}}

		m.DownloadRegions(regionStack)
	}

}

func (m *LocalContentAction) DownloadRegions(regionStack []*RegionPair) {

	var (
		downloadTime   time.Duration
		processingTime time.Duration
	)

	var wg sync.WaitGroup

	for len(regionStack) > 0 {

		n := len(regionStack) - 1
		regionPair := regionStack[n]
		regionStack = regionStack[:n]

		options := PropertyMappingsOptions

		if regionPair.RegionType == "continent" ||
			regionPair.RegionType == "country" ||
			regionPair.RegionType == "province_state" ||
			regionPair.RegionType == "high_level_region" ||
			regionPair.RegionType == "multi_city_vicinity" {

			options = NormalOptions
		}

		fmt.Println(regionPair.RegionId, downloadTime.Seconds(), processingTime.Seconds())

		timeA := time.Now().UTC()

		region, _ := m.DownloadRegionByIdWithRetries(regionPair.RegionId, options)

		timeB := time.Now().UTC()

		downloadTime += timeB.Sub(timeA)

		if region == nil {
			continue
		}

		wg.Wait()

		wg.Add(1)

		go func(region *rapid.Region, regionPair *RegionPair) {

			timeA := time.Now().UTC()
			m.ProcessRegion(region, regionPair.ParentRegion)
			timeB := time.Now().UTC()

			processingTime += timeB.Sub(timeA)

			wg.Done()
		}(region, regionPair)

		fmt.Println(region.Id, region.Name, region.Type, downloadTime.Seconds(), processingTime.Seconds())

		for regionType, regionIds := range region.DescendantsAll {

			for _, regionId := range regionIds {

				regionStack = append(regionStack, &RegionPair{
					RegionId:     regionId,
					RegionType:   regionType,
					ParentRegion: region,
				})
			}
		}

		//time.Sleep(time.Second)
	}

}

func ConvertRegionId(regionId string) int64 {
	rId, _ := strconv.ParseInt(regionId, 10, 64)
	return rId
}

func RegionTypeRapidToLegacy(rapidRegionType string) string {

	if legacyRegionType, ok := rapid.RegionType_RapidToLegacy[rapidRegionType]; ok {
		return legacyRegionType
	}

	return ""
}

func (m *LocalContentAction) ProcessRegion(region *rapid.Region, parentRegion *rapid.Region) {

	if region.Type == rapid.RegionType_airport {

		localRegion := m.CreateAirportRegion(region)
		localRegion.HotelTableName = localRegion.TableName() + "_tmp"

		m.RegionRepository.CreateGenericRegion([]interface{}{localRegion})
	}

	if region.Type == rapid.RegionType_city {

		localRegion := m.CreateCityRegion(region)
		localRegion.HotelTableName = localRegion.TableName() + "_tmp"

		m.RegionRepository.CreateGenericRegion([]interface{}{localRegion})

	}

	if region.Type == rapid.RegionType_country {

		localRegion := m.CreateCountryRegion(region)
		localRegion.HotelTableName = localRegion.TableName() + "_tmp"

		m.RegionRepository.CreateGenericRegion([]interface{}{localRegion})

	}

	if region.Type == rapid.RegionType_neighborhood {

		localRegion := m.CreateNeighborhoodRegion(region)
		localRegion.HotelTableName = localRegion.TableName() + "_tmp"

		m.RegionRepository.CreateGenericRegion([]interface{}{localRegion})
	}

	if region.Type == rapid.RegionType_point_of_interest {

		localRegion := m.CreatePoiRegion(region)
		localRegion.HotelTableName = localRegion.TableName() + "_tmp"

		m.RegionRepository.CreateGenericRegion([]interface{}{localRegion})

	}

	if region.Type == rapid.RegionType_metro_station || region.Type == rapid.RegionType_train_station {

		localRegion := m.CreateStationRegion(region)
		localRegion.HotelTableName = localRegion.TableName() + "_tmp"

		fmt.Println("station", localRegion.RegionId, localRegion.TableName(), localRegion.RegionName, localRegion.Latitude)

		//   WHY SAVING tran station is not working

		m.RegionRepository.CreateGenericRegion([]interface{}{localRegion})

	}

	if region.Type != rapid.RegionType_airport {

		localRegion := m.CreateParentRegion(region, parentRegion)
		localRegion.HotelTableName = localRegion.TableName() + "_tmp"

		m.RegionRepository.CreateGenericRegion([]interface{}{localRegion})

	}

	{
		localRegion := m.CreateRegionCentreCoordinate(region)
		localRegion.HotelTableName = localRegion.TableName() + "_tmp"

		if localRegion.Latitude.Valid && localRegion.Longitude.Valid {
			m.RegionRepository.CreateGenericRegion([]interface{}{localRegion})
		}
	}

	{
		mappings := m.CreateRegionHotelMappings(region)
		uniqueMappings := []*repository.RegionHotelMapping{}
		//items := []interface{}{}

		uniqueMap := map[string]int{}

		for _, mapping := range mappings {

			mapping.HotelTableName = mapping.TableName() + "_tmp"

			key := fmt.Sprintf("%d-%d", mapping.RegionId, mapping.HotelId)

			if _, ok := uniqueMap[key]; !ok {
				uniqueMappings = append(uniqueMappings, mapping)
				uniqueMap[key] = 0
			}

			//items = append(items, mapping)
		}

		//m.RegionRepository.CreateGenericRegion(items)
		err := m.RegionRepository.BulkRegionHotelsInsert(uniqueMappings)

		if err != nil {
			fmt.Println("Failed to Insert Region to hotel mappings", err)
		}
	}

}

func (m *LocalContentAction) CreateAirportRegion(region *rapid.Region) *repository.AirportRegion {

	airportRegion := &repository.AirportRegion{
		AirportRegionId: ConvertRegionId(region.Id),
		AirportCode:     sql.NullString{Valid: true, String: region.IataAirportCode},
		AirportName:     sql.NullString{Valid: true, String: region.NameFull},
		Latitude:        sql.NullFloat64{},
		Longitude:       sql.NullFloat64{},
		MainCityId:      sql.NullInt64{},
		CountryCode:     sql.NullString{Valid: true, String: region.CountryCode},
		HotelTableName:  "",
	}

	if region.Coordinates != nil {

		airportRegion.Longitude.Valid = true
		airportRegion.Longitude.Float64 = region.Coordinates.CenterLongitude

		airportRegion.Latitude.Valid = true
		airportRegion.Latitude.Float64 = region.Coordinates.CenterLatitude
	}

	mainCityId := region.GetParentCityId()

	if mainCityId != "" {
		if id, err := strconv.ParseInt(mainCityId, 10, 64); err == nil {
			airportRegion.MainCityId.Valid = true
			airportRegion.MainCityId.Int64 = id
		}
	}

	return airportRegion
}

func (m *LocalContentAction) CreateCityRegion(region *rapid.Region) *repository.CityRegion {

	cityRegion := &repository.CityRegion{
		RegionId:       ConvertRegionId(region.Id),
		RegionName:     region.NameFull,
		Coordinates:    "",
		HotelTableName: "",
	}

	return cityRegion
}

func (m *LocalContentAction) CreateCountryRegion(region *rapid.Region) *repository.CountryRegion {

	countryRegion := &repository.CountryRegion{
		CountryId:       ConvertRegionId(region.Id),
		CountryName:     region.NameFull,
		Transliteration: region.NameFull,
		LanguageCode:    "en_US",
		CountryCode:     region.CountryCode,
		HotelTableName:  "",
	}

	continentId := region.GetParentContinentId()

	if continentId != "" {
		if id, err := strconv.ParseInt(continentId, 10, 64); err == nil {
			countryRegion.ContinentId.Valid = true
			countryRegion.ContinentId.Int64 = id
		}
	}

	return countryRegion
}

func (m *LocalContentAction) CreateNeighborhoodRegion(region *rapid.Region) *repository.NeighborhoodRegion {

	neighborhoodRegion := &repository.NeighborhoodRegion{
		RegionId:       ConvertRegionId(region.Id),
		RegionName:     region.NameFull,
		HotelTableName: "",
	}

	return neighborhoodRegion
}

func (m *LocalContentAction) CreateParentRegion(region, parentRegion *rapid.Region) *repository.ParentRegion {

	parentRegionLocal := &repository.ParentRegion{
		RegionId:             ConvertRegionId(region.Id),
		RegionType:           RegionTypeRapidToLegacy(region.Type),
		RelativeSignificance: sql.NullString{},
		SubClass:             sql.NullString{},
		RegionName:           region.Name,
		RegionNameLong:       region.NameFull,
		HotelTableName:       "",
	}

	if parentRegion != nil {

		parentRegionLocal.ParentRegionId = ConvertRegionId(region.Id)
		parentRegionLocal.ParentRegionType = RegionTypeRapidToLegacy(parentRegion.Type)
		parentRegionLocal.ParentRegionName = parentRegion.Name
		parentRegionLocal.ParentRegionNameLong = parentRegion.NameFull
	}

	return parentRegionLocal
}

func (m *LocalContentAction) CreatePoiRegion(region *rapid.Region) *repository.PoiRegion {

	poiRegion := &repository.PoiRegion{
		RegionId:          ConvertRegionId(region.Id),
		RegionName:        region.Name,
		RegionNameLong:    region.NameFull,
		Latitude:          sql.NullFloat64{},
		Longitude:         sql.NullFloat64{},
		SubClassification: "",
		HotelTableName:    "",
	}

	if region.Coordinates != nil {

		poiRegion.Longitude.Valid = true
		poiRegion.Longitude.Float64 = region.Coordinates.CenterLongitude

		poiRegion.Latitude.Valid = true
		poiRegion.Latitude.Float64 = region.Coordinates.CenterLatitude
	}

	return poiRegion
}

func (m *LocalContentAction) CreateRegionCentreCoordinate(region *rapid.Region) *repository.RegionCentreCoordinate {

	regionCentre := &repository.RegionCentreCoordinate{
		RegionId:       ConvertRegionId(region.Id),
		RegionName:     region.NameFull,
		Latitude:       sql.NullFloat64{},
		Longitude:      sql.NullFloat64{},
		HotelTableName: "",
	}

	if region.Coordinates != nil {

		regionCentre.Longitude.Valid = true
		regionCentre.Longitude.Float64 = region.Coordinates.CenterLongitude

		regionCentre.Latitude.Valid = true
		regionCentre.Latitude.Float64 = region.Coordinates.CenterLatitude
	}

	return regionCentre
}

func (m *LocalContentAction) CreateStationRegion(region *rapid.Region) *repository.StationRegion {

	stationRegion := &repository.StationRegion{
		RegionId:       ConvertRegionId(region.Id),
		RegionName:     region.Name,
		RegionType:     RegionTypeRapidToLegacy(region.Type),
		Latitude:       sql.NullFloat64{},
		Longitude:      sql.NullFloat64{},
		HotelTableName: "",
	}

	if region.Coordinates != nil {

		stationRegion.Longitude.Valid = true
		stationRegion.Longitude.Float64 = region.Coordinates.CenterLongitude

		stationRegion.Latitude.Valid = true
		stationRegion.Latitude.Float64 = region.Coordinates.CenterLatitude
	}

	return stationRegion
}

func (m *LocalContentAction) CreateRegionHotelMappings(region *rapid.Region) []*repository.RegionHotelMapping {

	mappings := []*repository.RegionHotelMapping{}

	propertyIds := []string{}

	if len(region.PropertyIds) > 0 {
		propertyIds = region.PropertyIds
	} else {
		propertyIds = region.PropertyIdsExpanded
	}

	for _, id := range propertyIds {

		rapidId, _ := strconv.Atoi(id)

		if hotelIds, ok := RapidToEanMappings[rapidId]; ok {

			for _, hotelId := range hotelIds {

				mappings = append(mappings, &repository.RegionHotelMapping{
					RegionId: ConvertRegionId(region.Id),
					HotelId:  hotelId,
				})
			}
		}
	}

	return mappings
}
