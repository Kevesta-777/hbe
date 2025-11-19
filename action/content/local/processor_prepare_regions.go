package local

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"roomres/model/rapid"
	"roomres/utils"
	"time"
)

type LocalFilesContext struct {
	CountriesFileWriter                           *utils.TableWriter
	ParentRegionsFileWriter                       *utils.TableWriter
	RegionCenterCoordinatesListFileWriter         *utils.TableWriter
	RegionEANHotelIDMappingListFileWriter         *utils.TableWriter
	RegionEANHotelIDMappingExpendedListFileWriter *utils.TableWriter
	AirportCoordinatesListFileWriter              *utils.TableWriter
	PointsOfInterestCoordinatesListFileWriter     *utils.TableWriter
	TrainMetroStationCoordinatesListFileWriter    *utils.TableWriter

	ProcessedRegions map[int64]int

	Counter int
}

var (
	LocalContentHeaders_Countries  = []string{"CountryID", "LanguageCode", "CountryName", "CountryCode", "Transliteration", "ContinentID", "TimeStamp"}
	LocalContentFileName_Countries = "Countries.csv"

	LocalContentHeaders_ParentRegions  = []string{"RegionID", "RegionType", "RelativeSignificance", "SubClass", "RegionName", "RegionNameLong", "ParentRegionID", "ParentRegionType", "ParentRegionName", "ParentRegionNameLong", "TimeStamp"}
	LocalContentFileName_ParentRegions = "ParentRegions.csv"

	LocalContentHeaders_RegionCenterCoordinatesList  = []string{"RegionID", "RegionName", "CenterLatitude", "CenterLongitude", "TimeStamp"}
	LocalContentFileName_RegionCenterCoordinatesList = "RegionCenterCoordinatesList.csv"

	LocalContentHeaders_RegionEANHotelIDMapping           = []string{"RegionID", "EANHotelID", "TimeStamp"}
	LocalContentFileName_RegionEANHotelIDMapping          = "RegionEANHotelIDMapping.csv"
	LocalContentFileName_RegionEANHotelIDMapping_expended = "RegionEANHotelIDMapping_expended.csv"

	LocalContentHeaders_AirportCoordinatesList  = []string{"AirportID", "AirportCode", "AirportName", "Latitude", "Longitude", "MainCityID", "CountryCode", "TimeStamp"}
	LocalContentFileName_AirportCoordinatesList = "AirportCoordinatesList.csv"

	LocalContentHeaders_PointsOfInterestCoordinatesList  = []string{"RegionID", "RegionName", "RegionNameLong", "Latitude", "Longitude", "SubClassification", "TimeStamp"}
	LocalContentFileName_PointsOfInterestCoordinatesList = "PointsOfInterestCoordinatesList.csv"

	LocalContentHeaders_TrainMetroStationCoordinatesList  = []string{"RegionID", "RegionName", "RegionType", "Latitude", "Longitude", "TimeStamp"}
	LocalContentFileName_TrainMetroStationCoordinatesList = "TrainMetroStationCoordinatesList.csv"
)

/*

pv TrainMetroStationCoordinatesList.csv | psql -h prod-roomres-db.camqub13jyir.ap-southeast-2.rds.amazonaws.com -d app -U postgres -p 5432 -c "COPY trainmetrostationcoordinateslist_tmp(\"RegionID\", \"RegionName\", \"RegionType\", \"Latitude\", \"Longitude\", \"TimeStamp\") FROM stdin WITH delimiter ',' quote '\"' NULL AS '' csv header"

pv Countries.csv | psql -h prod-roomres-db.camqub13jyir.ap-southeast-2.rds.amazonaws.com -d app -U postgres -p 5432 -c "COPY countrylist_tmp(\"CountryID\", \"LanguageCode\", \"CountryName\", \"CountryCode\", \"Transliteration\", \"ContinentID\", \"TimeStamp\") FROM stdin WITH delimiter ',' quote '\"' NULL AS '' csv header"

pv RegionCenterCoordinatesList.csv | psql -h prod-roomres-db.camqub13jyir.ap-southeast-2.rds.amazonaws.com -d app -U postgres -p 5432 -c "COPY RegionCenterCoordinatesList_tmp(\"RegionID\", \"RegionName\", \"CenterLatitude\", \"CenterLongitude\", \"TimeStamp\") FROM stdin WITH delimiter ',' quote '\"' NULL AS '' csv header"


pv ParentRegions.csv | psql -h prod-roomres-db.camqub13jyir.ap-southeast-2.rds.amazonaws.com -d app -U postgres -p 5432 -c "COPY ParentRegionList_tmp(\"RegionID\", \"RegionType\", \"RelativeSignificance\", \"SubClass\", \"RegionName\", \"RegionNameLong\", \"ParentRegionID\", \"ParentRegionType\", \"ParentRegionName\", \"ParentRegionNameLong\", \"TimeStamp\") FROM stdin WITH delimiter ',' quote '\"' NULL AS '' csv header"

pv RegionEANHotelIDMapping.csv | psql -h prod-roomres-db.camqub13jyir.ap-southeast-2.rds.amazonaws.com -d app -U postgres -p 5432 -c "COPY RegionEANHotelIDMapping_tmp(\"RegionID\", \"EANHotelID\", \"TimeStamp\") FROM stdin WITH delimiter ',' quote '\"' NULL AS '' csv header"

///pv RegionEANHotelIDMapping_expended.csv | psql -h prod-roomres-db.camqub13jyir.ap-southeast-2.rds.amazonaws.com -d app -U postgres -p 5432 -c "COPY RegionEANHotelIDMapping_extended_tmp(\"RegionID\", \"EANHotelID\", \"TimeStamp\") FROM stdin WITH delimiter ',' quote '\"' NULL AS '' csv header"


pv AirportCoordinatesList.csv | psql -h prod-roomres-db.camqub13jyir.ap-southeast-2.rds.amazonaws.com -d app -U postgres -p 5432 -c "COPY AirportCoordinatesList_tmp(\"AirportID\", \"AirportCode\", \"AirportName\", \"Latitude\", \"Longitude\", \"MainCityID\", \"CountryCode\", \"TimeStamp\") FROM stdin WITH delimiter ',' quote '\"' NULL AS '' csv header"

pv PointsOfInterestCoordinatesList.csv | psql -h prod-roomres-db.camqub13jyir.ap-southeast-2.rds.amazonaws.com -d app -U postgres -p 5432 -c "COPY PointsOfInterestCoordinatesList_tmp(\"RegionID\", \"RegionName\", \"RegionNameLong\", \"Latitude\", \"Longitude\", \"SubClassification\", \"TimeStamp\") FROM stdin WITH delimiter ',' quote '\"' NULL AS '' csv header"

*/

func (m *LocalContentAction) GetTimeStamp() string {
	return time.Now().UTC().Format(utils.LayoutYYYYMMDDHHMMSS)
}

func (m *LocalContentAction) CreateLocalFilesContext(contentFolderPath string) *LocalFilesContext {

	localFilesContext := &LocalFilesContext{}

	localFilesContext.CountriesFileWriter = m.OpenLocalContentFile(contentFolderPath, LocalContentFileName_Countries, LocalContentHeaders_Countries)
	localFilesContext.ParentRegionsFileWriter = m.OpenLocalContentFile(contentFolderPath, LocalContentFileName_ParentRegions, LocalContentHeaders_ParentRegions)
	localFilesContext.RegionCenterCoordinatesListFileWriter = m.OpenLocalContentFile(contentFolderPath, LocalContentFileName_RegionCenterCoordinatesList, LocalContentHeaders_RegionCenterCoordinatesList)
	localFilesContext.RegionEANHotelIDMappingListFileWriter = m.OpenLocalContentFile(contentFolderPath, LocalContentFileName_RegionEANHotelIDMapping, LocalContentHeaders_RegionEANHotelIDMapping)
	localFilesContext.RegionEANHotelIDMappingExpendedListFileWriter = m.OpenLocalContentFile(contentFolderPath, LocalContentFileName_RegionEANHotelIDMapping_expended, LocalContentHeaders_RegionEANHotelIDMapping)
	localFilesContext.AirportCoordinatesListFileWriter = m.OpenLocalContentFile(contentFolderPath, LocalContentFileName_AirportCoordinatesList, LocalContentHeaders_AirportCoordinatesList)
	localFilesContext.PointsOfInterestCoordinatesListFileWriter = m.OpenLocalContentFile(contentFolderPath, LocalContentFileName_PointsOfInterestCoordinatesList, LocalContentHeaders_PointsOfInterestCoordinatesList)
	localFilesContext.TrainMetroStationCoordinatesListFileWriter = m.OpenLocalContentFile(contentFolderPath, LocalContentFileName_TrainMetroStationCoordinatesList, LocalContentHeaders_TrainMetroStationCoordinatesList)

	localFilesContext.ProcessedRegions = map[int64]int{}

	return localFilesContext
}

func (m *LocalContentAction) OpenLocalContentFile(contentFolderPath, fileName string, headers []string) *utils.TableWriter {

	file, err := os.Create(fmt.Sprintf("%s/%s", contentFolderPath, fileName))

	if err != nil {
		log.Fatal(err)
	}

	writer := csv.NewWriter(file)

	tableWriter, err := utils.NewTableWriter(headers, "", writer)

	if err != nil {
		log.Fatal(err)
	}

	return tableWriter
}

func (m *LocalContentAction) PrepareRegionContentFiles(contentFolderPath string) {

	// get country level regions

	// loop thru countries
	// process content tree

	//m.PrepareCountryRegions(10)

	//m.PrepareCountryRegions(2033)

	//m.PrepareCountryRegions(6336380)

	//m.PrepareCountryRegions(553248635976475360)
	//m.PrepareCountryRegions(6209305)

	//6150076

	/*
		var region, regionJson = m.DownloadRegionById("6026345", PropertyMappingsOptions)

		fmt.Println(region)
		fmt.Println(regionJson)

		return

	*/

	//"   /Users/dmitrymarenkin/localcontent  "

	localFilesContext := m.CreateLocalFilesContext(contentFolderPath)

	m.PrepareDescendantRegions("6023180", nil, localFilesContext)
	m.PrepareDescendantRegions("6023185", nil, localFilesContext)
	m.PrepareDescendantRegions("11700", nil, localFilesContext)
	m.PrepareDescendantRegions("6023099", nil, localFilesContext)
	m.PrepareDescendantRegions("6022969", nil, localFilesContext)
	m.PrepareDescendantRegions("6022967", nil, localFilesContext)
	m.PrepareDescendantRegions("6023181", nil, localFilesContext)
	m.PrepareDescendantRegions("6023182", nil, localFilesContext)
	m.PrepareDescendantRegions("500001", nil, localFilesContext)
	m.PrepareDescendantRegions("6023117", nil, localFilesContext)

	/*

		6023180
		6023185
		11700
		6023099
		6022969
		6022967
		6023181
		6023182
		500001
		6023117

	*/

}

func (m *LocalContentAction) ConvertRegionIdToInt(regionId string) int64 {

	return utils.ConvertStringToInt64(regionId)
}

func (m *LocalContentAction) PrepareDescendantRegions(regionId string, parentRegion *rapid.Region, localFilesContext *LocalFilesContext) {

	if _, ok := localFilesContext.ProcessedRegions[m.ConvertRegionIdToInt(regionId)]; ok {
		return
	}

	localFilesContext.ProcessedRegions[m.ConvertRegionIdToInt(regionId)] = 0

	var region, _ = m.DownloadRegionByIdWithRetries(regionId, PropertyMappingsOptions)

	if region == nil {
		return
	}

	localFilesContext.Counter++

	if localFilesContext.Counter%100 == 0 {
		fmt.Println("region counter ", localFilesContext.Counter)
	}

	//fmt.Println(region)
	//fmt.Println(regionJson)

	if region.Type == rapid.RegionType_country {
		m.PrepareCountryRegion(region, localFilesContext)
	}

	if region.Type == rapid.RegionType_airport {
		m.PrepareAirportCoordinatesListFile(region, localFilesContext)
	}

	if region.Type == rapid.RegionType_point_of_interest {
		m.PreparePointsOfInterestCoordinatesList(region, localFilesContext)
	}

	if region.Type == rapid.RegionType_train_station || region.Type == rapid.RegionType_metro_station {
		m.PrepareTrainMetroStationCoordinatesList(region, localFilesContext)
	}

	m.PrepareParentRegion(region, parentRegion, localFilesContext)
	m.PrepareRegionCenterCoordinatesList(region, localFilesContext)
	m.PrepareRegionEANHotelIDMappingSimple(region, localFilesContext)
	m.PrepareRegionEANHotelIDMappingExpended(region, localFilesContext)

	if region.DescendantsAll == nil || len(region.DescendantsAll) == 0 {
		return
	}

	for _, regionIds := range region.DescendantsAll {

		//if regionType == rapid.RegionType_country || regionType == rapid.RegionType_city {

		for _, descendantRegionId := range regionIds {

			m.PrepareDescendantRegions(descendantRegionId, region, localFilesContext)
		}
		//}
	}
}

func (m *LocalContentAction) PrepareCountryRegion(region *rapid.Region, localFilesContext *LocalFilesContext) {

	writer := localFilesContext.CountriesFileWriter

	//LocalContentHeaders_Countries  = []string{"CountryID", "LanguageCode", "CountryName", "CountryCode", "Transliteration", "ContinentID", "TimeStamp"}

	writer.SetCurrentValue(LocalContentHeaders_Countries[0], region.Id)
	writer.SetCurrentValue(LocalContentHeaders_Countries[1], "en_US")
	writer.SetCurrentValue(LocalContentHeaders_Countries[2], region.Name)
	writer.SetCurrentValue(LocalContentHeaders_Countries[3], region.CountryCode)
	writer.SetCurrentValue(LocalContentHeaders_Countries[4], region.Name)
	writer.SetCurrentValue(LocalContentHeaders_Countries[5], region.GetParentContinentId())
	writer.SetCurrentValue(LocalContentHeaders_Countries[6], m.GetTimeStamp())

	m.WriteFlush(writer)
}

func (m *LocalContentAction) PrepareParentRegion(region, parentRegion *rapid.Region, localFilesContext *LocalFilesContext) {

	writer := localFilesContext.ParentRegionsFileWriter

	//LocalContentHeaders_ParentRegions  = []string{"RegionID", "RegionType", "RelativeSignificance", "SubClass", "RegionName",
	//"RegionNameLong", "ParentRegionID", "ParentRegionType", "ParentRegionName", "ParentRegionNameLong", "TimeStamp"}

	writer.SetCurrentValue(LocalContentHeaders_ParentRegions[0], region.Id)
	writer.SetCurrentValue(LocalContentHeaders_ParentRegions[1], rapid.RegionType_To_RapidToLegacy(region.Type))
	writer.SetCurrentValue(LocalContentHeaders_ParentRegions[2], "")
	writer.SetCurrentValue(LocalContentHeaders_ParentRegions[3], "")
	writer.SetCurrentValue(LocalContentHeaders_ParentRegions[4], region.Name)
	writer.SetCurrentValue(LocalContentHeaders_ParentRegions[5], region.NameFull)

	if parentRegion != nil {

		writer.SetCurrentValue(LocalContentHeaders_ParentRegions[6], parentRegion.Id)
		writer.SetCurrentValue(LocalContentHeaders_ParentRegions[7], rapid.RegionType_To_RapidToLegacy(parentRegion.Type))
		writer.SetCurrentValue(LocalContentHeaders_ParentRegions[8], parentRegion.Name)
		writer.SetCurrentValue(LocalContentHeaders_ParentRegions[9], parentRegion.NameFull)
	}

	writer.SetCurrentValue(LocalContentHeaders_ParentRegions[10], m.GetTimeStamp())

	m.WriteFlush(writer)
}

func (m *LocalContentAction) PrepareRegionCenterCoordinatesList(region *rapid.Region, localFilesContext *LocalFilesContext) {

	if region.Coordinates == nil {
		return
	}

	writer := localFilesContext.RegionCenterCoordinatesListFileWriter

	//LocalContentHeaders_RegionCenterCoordinatesList  = []string{"RegionID", "RegionName", "CenterLatitude", "CenterLongitude", "TimeStamp"}

	writer.SetCurrentValue(LocalContentHeaders_RegionCenterCoordinatesList[0], region.Id)
	writer.SetCurrentValue(LocalContentHeaders_RegionCenterCoordinatesList[1], region.Name)
	writer.SetCurrentValue(LocalContentHeaders_RegionCenterCoordinatesList[2], fmt.Sprintf("%.6f", region.Coordinates.CenterLatitude))
	writer.SetCurrentValue(LocalContentHeaders_RegionCenterCoordinatesList[3], fmt.Sprintf("%.6f", region.Coordinates.CenterLongitude))
	writer.SetCurrentValue(LocalContentHeaders_RegionCenterCoordinatesList[4], m.GetTimeStamp())

	m.WriteFlush(writer)
}

func (m *LocalContentAction) PrepareRegionEANHotelIDMappingSimple(region *rapid.Region, localFilesContext *LocalFilesContext) {

	m.PrepareRegionEANHotelIDMapping(region, region.PropertyIds, localFilesContext.RegionEANHotelIDMappingListFileWriter)
}

func (m *LocalContentAction) PrepareRegionEANHotelIDMappingExpended(region *rapid.Region, localFilesContext *LocalFilesContext) {

	m.PrepareRegionEANHotelIDMapping(region, region.PropertyIdsExpanded, localFilesContext.RegionEANHotelIDMappingExpendedListFileWriter)
}

func (m *LocalContentAction) PrepareRegionEANHotelIDMapping(
	region *rapid.Region,
	propertyIds []string,
	tableWriter *utils.TableWriter) {

	//LocalContentHeaders_RegionEANHotelIDMapping           = []string{"RegionID", "EANHotelID", "TimeStamp"}

	timeStamp := m.GetTimeStamp()

	for _, propertyId := range propertyIds {

		tableWriter.SetCurrentValue(LocalContentHeaders_RegionEANHotelIDMapping[0], region.Id)
		tableWriter.SetCurrentValue(LocalContentHeaders_RegionEANHotelIDMapping[1], propertyId)
		tableWriter.SetCurrentValue(LocalContentHeaders_RegionEANHotelIDMapping[2], timeStamp)

		m.WriteCurrent(tableWriter)
	}

	tableWriter.Flush()
}

func (m *LocalContentAction) PrepareAirportCoordinatesListFile(region *rapid.Region, localFilesContext *LocalFilesContext) {

	if region.Coordinates == nil {
		return
	}

	mainCityId := region.GetAirportMainCity()

	if mainCityId == "" {
		fmt.Println("NO main city ", region)
		return
	}

	writer := localFilesContext.AirportCoordinatesListFileWriter

	//LocalContentHeaders_AirportCoordinatesList  = []string{"AirportID", "AirportCode", "AirportName", "Latitude", "Longitude", "MainCityID", "CountryCode", "TimeStamp"}

	writer.SetCurrentValue(LocalContentHeaders_AirportCoordinatesList[0], region.Id)
	writer.SetCurrentValue(LocalContentHeaders_AirportCoordinatesList[1], region.IataAirportCode)
	writer.SetCurrentValue(LocalContentHeaders_AirportCoordinatesList[2], region.NameFull)
	writer.SetCurrentValue(LocalContentHeaders_AirportCoordinatesList[3], fmt.Sprintf("%.6f", region.Coordinates.CenterLatitude))
	writer.SetCurrentValue(LocalContentHeaders_AirportCoordinatesList[4], fmt.Sprintf("%.6f", region.Coordinates.CenterLongitude))
	writer.SetCurrentValue(LocalContentHeaders_AirportCoordinatesList[5], mainCityId)
	writer.SetCurrentValue(LocalContentHeaders_AirportCoordinatesList[6], region.CountryCode)
	writer.SetCurrentValue(LocalContentHeaders_AirportCoordinatesList[7], m.GetTimeStamp())

	m.WriteFlush(writer)
}

func (m *LocalContentAction) PreparePointsOfInterestCoordinatesList(region *rapid.Region, localFilesContext *LocalFilesContext) {

	if region.Coordinates == nil {
		return
	}

	writer := localFilesContext.PointsOfInterestCoordinatesListFileWriter

	//LocalContentHeaders_PointsOfInterestCoordinatesList  = []string{"RegionID", "RegionName", "RegionNameLong", "Latitude", "Longitude", "SubClassification", "TimeStamp"}

	writer.SetCurrentValue(LocalContentHeaders_PointsOfInterestCoordinatesList[0], region.Id)
	writer.SetCurrentValue(LocalContentHeaders_PointsOfInterestCoordinatesList[1], region.Name)
	writer.SetCurrentValue(LocalContentHeaders_PointsOfInterestCoordinatesList[2], region.NameFull)
	writer.SetCurrentValue(LocalContentHeaders_PointsOfInterestCoordinatesList[3], fmt.Sprintf("%.6f", region.Coordinates.CenterLatitude))
	writer.SetCurrentValue(LocalContentHeaders_PointsOfInterestCoordinatesList[4], fmt.Sprintf("%.6f", region.Coordinates.CenterLongitude))
	writer.SetCurrentValue(LocalContentHeaders_PointsOfInterestCoordinatesList[5], "")
	writer.SetCurrentValue(LocalContentHeaders_PointsOfInterestCoordinatesList[6], m.GetTimeStamp())

	m.WriteFlush(writer)
}

func (m *LocalContentAction) PrepareTrainMetroStationCoordinatesList(region *rapid.Region, localFilesContext *LocalFilesContext) {

	if region.Coordinates == nil {
		return
	}

	writer := localFilesContext.TrainMetroStationCoordinatesListFileWriter

	//LocalContentHeaders_TrainMetroStationCoordinatesList  = []string{"RegionID", "RegionName", "RegionType", "Latitude", "Longitude", "TimeStamp"}

	writer.SetCurrentValue(LocalContentHeaders_TrainMetroStationCoordinatesList[0], region.Id)
	writer.SetCurrentValue(LocalContentHeaders_TrainMetroStationCoordinatesList[1], region.Name)
	writer.SetCurrentValue(LocalContentHeaders_TrainMetroStationCoordinatesList[2], rapid.RegionType_To_RapidToLegacy(region.Type))
	writer.SetCurrentValue(LocalContentHeaders_TrainMetroStationCoordinatesList[3], fmt.Sprintf("%.6f", region.Coordinates.CenterLatitude))
	writer.SetCurrentValue(LocalContentHeaders_TrainMetroStationCoordinatesList[4], fmt.Sprintf("%.6f", region.Coordinates.CenterLongitude))
	writer.SetCurrentValue(LocalContentHeaders_TrainMetroStationCoordinatesList[5], m.GetTimeStamp())

	m.WriteFlush(writer)
}

func (m *LocalContentAction) WriteCurrent(writer *utils.TableWriter) {

	err := writer.WriteCurrent()

	if err != nil {
		log.Fatal(err)
	}
}

func (m *LocalContentAction) WriteFlush(writer *utils.TableWriter) {

	m.WriteCurrent(writer)

	writer.Flush()
}
