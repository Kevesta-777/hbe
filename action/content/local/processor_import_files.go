package local

import (
	"fmt"
)

func (m *LocalContentAction) ImportContentData_PrepareTables(contentFolder string) {

	m.CloneTmpTables()
}

func (m *LocalContentAction) ImportContentData_Hotels(contentFolder string) {

	m.ImportFile(contentFolder, LocalContentFileName_ActivePropertyList, "activepropertylist_tmp", LocalContentHeaders_ActivePropertyList)
}

func (m *LocalContentAction) ImportContentData(contentFolder string) {

	m.ImportFiles(contentFolder)
}

func (m *LocalContentAction) ImportPoiPropertyMappingFile(contentFolder string) {

	//m.CommonRepository.CloneTable("poipropertymapping", "poipropertymapping_tmp")

	m.ImportFile(contentFolder, LocalContentFileName_POI, "poipropertymapping_tmp", LocalContentHeaders_POI)
}

func (m *LocalContentAction) ImportAirportPropertyMappingFile(contentFolder string) {

	m.ImportFile(contentFolder, LocalContentFileName_AllAirports, "airportpropertymapping_tmp", LocalContentHeaders_POI)
}

func (m *LocalContentAction) CloneTmpTables() {

	//m.CommonRepository.CloneTable("activepropertylist", "activepropertylist_tmp")
	//err := m.CommonRepository.CloneTable("autocomplete", "autocomplete_tmp")
	//fmt.Println(">", err, "<")
	m.CommonRepository.CloneTable("regioneanhotelidmapping", "regioneanhotelidmapping_tmp")
	m.CommonRepository.CloneTable("trainmetrostationcoordinateslist", "trainmetrostationcoordinateslist_tmp")
	m.CommonRepository.CloneTable("parentregionlist", "parentregionlist_tmp")
	m.CommonRepository.CloneTable("regioncentercoordinateslist", "regioncentercoordinateslist_tmp")
	m.CommonRepository.CloneTable("airportcoordinateslist", "airportcoordinateslist_tmp")
	m.CommonRepository.CloneTable("pointsofinterestcoordinateslist", "pointsofinterestcoordinateslist_tmp")
}

func (m *LocalContentAction) ImportFiles(contentFolder string) {

	//m.ImportFile(contentFolder, LocalContentFileName_ActivePropertyList, "activepropertylist_tmp", LocalContentHeaders_ActivePropertyList)

	m.ImportFile(contentFolder, LocalContentFileName_Countries, "countrylist_tmp", LocalContentHeaders_Countries)

	m.ImportFile(contentFolder, LocalContentFileName_TrainMetroStationCoordinatesList, "trainmetrostationcoordinateslist_tmp", LocalContentHeaders_TrainMetroStationCoordinatesList)

	m.ImportFile(contentFolder, LocalContentFileName_RegionCenterCoordinatesList, "regioncentercoordinateslist_tmp", LocalContentHeaders_RegionCenterCoordinatesList)

	m.ImportFile(contentFolder, LocalContentFileName_ParentRegions, "parentregionlist_tmp", LocalContentHeaders_ParentRegions)

	m.ImportFile(contentFolder, LocalContentFileName_RegionEANHotelIDMapping, "regioneanhotelidmapping_tmp", LocalContentHeaders_RegionEANHotelIDMapping)

	m.ImportFile(contentFolder, LocalContentFileName_AirportCoordinatesList, "airportcoordinateslist_tmp", LocalContentHeaders_AirportCoordinatesList)

	m.ImportFile(contentFolder, LocalContentFileName_PointsOfInterestCoordinatesList, "pointsofinterestcoordinateslist_tmp", LocalContentHeaders_PointsOfInterestCoordinatesList)
}

func (m *LocalContentAction) ImportFile(contentFolder, fileName, tableName string, fields []string) {

	fieldsQuote := []string{}

	for _, field := range fields {
		fieldsQuote = append(fieldsQuote, fmt.Sprintf(`"%s"`, field))
	}

	m.CommonRepository.ImportFile(
		fmt.Sprintf("%s/%s", contentFolder, fileName),
		",",
		"\"",
		"",
		tableName,
		fieldsQuote,
	)
}

/*

var (
	LocalContentHeaders_POI  = []string{"id", "property_id"}
	LocalContentFileName_POI = "POIPropertyMapping.csv"
)

//pv POIPropertyMapping.csv | psql -h prod-roomres-db.camqub13jyir.ap-southeast-2.rds.amazonaws.com -d app -U postgres -p 5432 -c "COPY poipropertymapping_tmp(region_id, property_id) FROM stdin WITH delimiter ',' quote '\"' NULL AS '' csv header"


psql -h prod-roomres-db-restore.camqub13jyir.ap-southeast-2.rds.amazonaws.com -d app -U postgres -p 5432 -c "COPY poipropertymapping_tmp TO stdout WITH delimiter ',' csv header"
COPY employees TO 'C:tmpemployees_db.csv'  WITH DELIMITER ',' CSV HEADER;

var (
	LocalContentHeaders_ActivePropertyList = []string{
		"EANHotelID", "SequenceNumber", "Name", "Address1", "Address2", "City",
		"StateProvince", "PostalCode", "Country", "Latitude", "Longitude", "AirportCode",
		"PropertyCategory", "PropertyCurrency", "StarRating", "Confidence", "SupplierType", "Location",
		"ChainCodeID", "RegionID", "HighRate", "LowRate", "CheckInTime", "CheckOutTime", "TimeStamp",
		"master_provider_id", "master_provider_hotel_id",
	}
	LocalContentFileName_ActivePropertyList = "ActivePropertyList.csv"
)

\"EANHotelID\", \"SequenceNumber\", \"Name\", \"Address1\", \"Address2\", \"City\",
\"StateProvince\", \"PostalCode\", \"Country\", \"Latitude\", \"Longitude\", \"AirportCode\",
\"PropertyCategory\", \"PropertyCurrency\", \"StarRating\", \"Confidence\", \"SupplierType\", \"Location\",
\"ChainCodeID\", \"RegionID\", \"HighRate\", \"LowRate\", \"CheckInTime\", \"CheckOutTime\", \"TimeStamp\",
\"master_provider_id\", \"master_provider_hotel_id\") FROM stdin WITH delimiter ',' quote '\"' NULL AS '' csv header"

pv ActivePropertyList.csv | psql -h prod-roomres-db.camqub13jyir.ap-southeast-2.rds.amazonaws.com -d app -U postgres -p 5432 -c "COPY ActivePropertyList_tmp(\"EANHotelID\", \"SequenceNumber\", \"Name\", \"Address1\", \"Address2\", \"City\",\"StateProvince\", \"PostalCode\", \"Country\", \"Latitude\", \"Longitude\", \"AirportCode\",\"PropertyCategory\", \"PropertyCurrency\", \"StarRating\", \"Confidence\", \"SupplierType\", \"Location\",\"ChainCodeID\", \"RegionID\", \"HighRate\", \"LowRate\", \"CheckInTime\", \"CheckOutTime\", \"TimeStamp\",\"master_provider_id\", \"master_provider_hotel_id\") FROM stdin WITH delimiter ',' quote '\"' NULL AS '' csv header"


pv TrainMetroStationCoordinatesList.csv | psql -h prod-roomres-db.camqub13jyir.ap-southeast-2.rds.amazonaws.com -d app -U postgres -p 5432 -c "COPY trainmetrostationcoordinateslist_tmp(\"RegionID\", \"RegionName\", \"RegionType\", \"Latitude\", \"Longitude\", \"TimeStamp\") FROM stdin WITH delimiter ',' quote '\"' NULL AS '' csv header"

	LocalContentHeaders_TrainMetroStationCoordinatesList  = []string{"RegionID", "RegionName", "RegionType", "Latitude", "Longitude", "TimeStamp"}
	LocalContentFileName_TrainMetroStationCoordinatesList = "TrainMetroStationCoordinatesList.csv"



pv Countries.csv | psql -h prod-roomres-db.camqub13jyir.ap-southeast-2.rds.amazonaws.com -d app -U postgres -p 5432 -c "COPY countrylist_tmp(\"CountryID\", \"LanguageCode\", \"CountryName\", \"CountryCode\", \"Transliteration\", \"ContinentID\", \"TimeStamp\") FROM stdin WITH delimiter ',' quote '\"' NULL AS '' csv header"

pv RegionCenterCoordinatesList.csv | psql -h prod-roomres-db.camqub13jyir.ap-southeast-2.rds.amazonaws.com -d app -U postgres -p 5432 -c "COPY RegionCenterCoordinatesList_tmp(\"RegionID\", \"RegionName\", \"CenterLatitude\", \"CenterLongitude\", \"TimeStamp\") FROM stdin WITH delimiter ',' quote '\"' NULL AS '' csv header"

	LocalContentHeaders_RegionCenterCoordinatesList  = []string{"RegionID", "RegionName", "CenterLatitude", "CenterLongitude", "TimeStamp"}
	LocalContentFileName_RegionCenterCoordinatesList = "RegionCenterCoordinatesList.csv"


pv ParentRegions2.csv | psql -h prod-roomres-db.camqub13jyir.ap-southeast-2.rds.amazonaws.com -d app -U postgres -p 5432 -c "COPY ParentRegionList_tmp(\"RegionID\", \"RegionType\", \"RelativeSignificance\", \"SubClass\", \"RegionName\", \"RegionNameLong\", \"ParentRegionID\", \"ParentRegionType\", \"ParentRegionName\", \"ParentRegionNameLong\", \"TimeStamp\") FROM stdin WITH delimiter ',' quote '\"' NULL AS '' csv header"

	LocalContentHeaders_ParentRegions  = []string{"RegionID", "RegionType", "RelativeSignificance", "SubClass", "RegionName", "RegionNameLong", "ParentRegionID", "ParentRegionType", "ParentRegionName", "ParentRegionNameLong", "TimeStamp"}
	LocalContentFileName_ParentRegions = "ParentRegions.csv"

sed '/unknown_internal_error/d' ParentRegions.csv

sed '/service_unavailable/d' ParentRegions.csv

sed '/region.not_found/d' ParentRegions.csv



pv RegionEANHotelIDMapping.csv | psql -h prod-roomres-db.camqub13jyir.ap-southeast-2.rds.amazonaws.com -d app -U postgres -p 5432 -c "COPY RegionEANHotelIDMapping_tmp(\"RegionID\", \"EANHotelID\", \"TimeStamp\") FROM stdin WITH delimiter ',' quote '\"' NULL AS '' csv header"

	LocalContentHeaders_RegionEANHotelIDMapping           = []string{"RegionID", "EANHotelID", "TimeStamp"}
	LocalContentFileName_RegionEANHotelIDMapping          = "RegionEANHotelIDMapping.csv"
	LocalContentFileName_RegionEANHotelIDMapping_expended = "RegionEANHotelIDMapping_expended.csv"


///pv RegionEANHotelIDMapping_expended.csv | psql -h prod-roomres-db.camqub13jyir.ap-southeast-2.rds.amazonaws.com -d app -U postgres -p 5432 -c "COPY RegionEANHotelIDMapping_extended_tmp(\"RegionID\", \"EANHotelID\", \"TimeStamp\") FROM stdin WITH delimiter ',' quote '\"' NULL AS '' csv header"


pv AirportCoordinatesList.csv | psql -h prod-roomres-db.camqub13jyir.ap-southeast-2.rds.amazonaws.com -d app -U postgres -p 5432 -c "COPY AirportCoordinatesList_tmp(\"AirportID\", \"AirportCode\", \"AirportName\", \"Latitude\", \"Longitude\", \"MainCityID\", \"CountryCode\", \"TimeStamp\") FROM stdin WITH delimiter ',' quote '\"' NULL AS '' csv header"

	LocalContentHeaders_AirportCoordinatesList  = []string{"AirportID", "AirportCode", "AirportName", "Latitude", "Longitude", "MainCityID", "CountryCode", "TimeStamp"}
	LocalContentFileName_AirportCoordinatesList = "AirportCoordinatesList.csv"


pv PointsOfInterestCoordinatesList.csv | psql -h prod-roomres-db.camqub13jyir.ap-southeast-2.rds.amazonaws.com -d app -U postgres -p 5432 -c "COPY PointsOfInterestCoordinatesList_tmp(\"RegionID\", \"RegionName\", \"RegionNameLong\", \"Latitude\", \"Longitude\", \"SubClassification\", \"TimeStamp\") FROM stdin WITH delimiter ',' quote '\"' NULL AS '' csv header"

	LocalContentHeaders_PointsOfInterestCoordinatesList  = []string{"RegionID", "RegionName", "RegionNameLong", "Latitude", "Longitude", "SubClassification", "TimeStamp"}
	LocalContentFileName_PointsOfInterestCoordinatesList = "PointsOfInterestCoordinatesList.csv"


	err := m.ImportFile(
		"./hotelprovidermapping_tmp.csv",
		",",
		"\"",
		"tmp_hotelprovidermapping",
		[]string{"unica_id", "provider_hotel_id", "provider_family"})


	LocalContentHeaders_Countries  = []string{"CountryID", "LanguageCode", "CountryName", "CountryCode", "Transliteration", "ContinentID", "TimeStamp"}
	LocalContentFileName_Countries = "Countries.csv"


*/
