package repository

import (
	"database/sql"
	"fmt"
	"strings"
)

type RegionId struct {
	Id int64 `gorm:"primary_key;column:region_id"`
}

type Region struct {
	Id        int64   `gorm:"primary_key;column:RegionID"`
	Name      string  `gorm:"column:RegionName"`
	CenterLat float32 `gorm:"column:CenterLatitude"`
	CenterLon float32 `gorm:"column:CenterLongitude"`
}

func (m *Region) TableName() string {
	return "regioncentercoordinateslist"
}

type RegionLocal struct {
	Region

	HotelTableName string `gorm:"-"`
}

func (m *RegionLocal) TableName() string {

	if m.HotelTableName == "" {
		return "regioncentercoordinateslist"
	}

	return m.HotelTableName
}

type AirportRegion struct {
	AirportRegionId int64           `gorm:"primary_key;column:AirportID"`
	AirportCode     sql.NullString  `gorm:"column:AirportCode"`
	AirportName     sql.NullString  `gorm:"column:AirportName"`
	Latitude        sql.NullFloat64 `gorm:"column:Latitude"`
	Longitude       sql.NullFloat64 `gorm:"column:Longitude"`
	MainCityId      sql.NullInt64   `gorm:"column:MainCityID"`
	CountryCode     sql.NullString  `gorm:"column:CountryCode"`

	HotelTableName string `gorm:"-"`
}

func (m *AirportRegion) TableName() string {

	if m.HotelTableName == "" {
		return "airportcoordinateslist"
	}

	return m.HotelTableName
}

type CityRegion struct {
	RegionId    int64  `gorm:"primary_key;column:RegionID"`
	RegionName  string `gorm:"column:RegionName"`
	Coordinates string `gorm:"column:Coordinates"`

	HotelTableName string `gorm:"-"`
}

func (m *CityRegion) TableName() string {

	if m.HotelTableName == "" {
		return "citycoordinateslist"
	}

	return m.HotelTableName
}

type CountryRegion struct {
	CountryId       int64         `gorm:"primary_key;column:CountryID"`
	LanguageCode    string        `gorm:"column:LanguageCode"`
	CountryName     string        `gorm:"column:CountryName"`
	Transliteration string        `gorm:"column:Transliteration"`
	CountryCode     string        `gorm:"column:CountryCode"`
	ContinentId     sql.NullInt64 `gorm:"column:ContinentID"`

	HotelTableName string `gorm:"-"`
}

func (m *CountryRegion) TableName() string {

	if m.HotelTableName == "" {
		return "countrylist"
	}

	return m.HotelTableName
}

type NeighborhoodRegion struct {
	RegionId   int64  `gorm:"primary_key;column:RegionID"`
	RegionName string `gorm:"column:RegionName"`

	HotelTableName string `gorm:"-"`
}

func (m *NeighborhoodRegion) TableName() string {

	if m.HotelTableName == "" {
		return "neighborhoodcoordinateslist"
	}

	return m.HotelTableName
}

type ParentRegion struct {
	RegionId             int64          `gorm:"primary_key;column:RegionID"`
	RegionType           string         `gorm:"column:RegionType"`
	RelativeSignificance sql.NullString `gorm:"column:RelativeSignificance"`
	SubClass             sql.NullString `gorm:"column:SubClass"`
	RegionName           string         `gorm:"column:RegionName"`
	RegionNameLong       string         `gorm:"column:RegionNameLong"`
	ParentRegionId       int64          `gorm:"column:ParentRegionID"`
	ParentRegionType     string         `gorm:"column:ParentRegionType"`
	ParentRegionName     string         `gorm:"column:ParentRegionName"`
	ParentRegionNameLong string         `gorm:"column:ParentRegionNameLong"`

	HotelTableName string `gorm:"-"`
}

func (m *ParentRegion) TableName() string {

	if m.HotelTableName == "" {
		return "parentregionlist"
	}

	return m.HotelTableName
}

type PoiRegion struct {
	RegionId          int64           `gorm:"primary_key;column:RegionID"`
	RegionName        string          `gorm:"column:RegionName"`
	RegionNameLong    string          `gorm:"column:RegionNameLong"`
	Latitude          sql.NullFloat64 `gorm:"column:Latitude"`
	Longitude         sql.NullFloat64 `gorm:"column:Longitude"`
	SubClassification string          `gorm:"column:SubClassification"`

	HotelTableName string `gorm:"-"`
}

func (m *PoiRegion) TableName() string {

	if m.HotelTableName == "" {
		return "pointsofinterestcoordinateslist"
	}

	return m.HotelTableName
}

type RegionCentreCoordinate struct {
	RegionId   int64           `gorm:"primary_key;column:RegionID"`
	RegionName string          `gorm:"column:RegionName"`
	Latitude   sql.NullFloat64 `gorm:"column:CenterLatitude"`
	Longitude  sql.NullFloat64 `gorm:"column:CenterLongitude"`

	HotelTableName string `gorm:"-"`
}

func (m *RegionCentreCoordinate) TableName() string {

	if m.HotelTableName == "" {
		return "regioncentercoordinateslist"
	}

	return m.HotelTableName
}

type StationRegion struct {
	RegionId   int64           `gorm:"primary_key;column:RegionID"`
	RegionName string          `gorm:"column:RegionName"`
	RegionType string          `gorm:"column:RegionType"`
	Latitude   sql.NullFloat64 `gorm:"column:Latitude"`
	Longitude  sql.NullFloat64 `gorm:"column:Longitude"`

	HotelTableName string `gorm:"-"`
}

func (m *StationRegion) TableName() string {

	if m.HotelTableName == "" {
		return "trainmetrostationcoordinateslist"
	}

	return m.HotelTableName
}

type RegionHotelMapping struct {
	RegionId int64 `gorm:"column:RegionID"`
	HotelId  int   `gorm:"column:EANHotelID"`

	HotelTableName string `gorm:"-"`
}

func (m *RegionHotelMapping) TableName() string {

	if m.HotelTableName == "" {
		return "regioneanhotelidmapping"
	}

	return m.HotelTableName
}

/*
CREATE TABLE public.trainmetrostationcoordinateslist_tmp
(
  "RegionID" bigint NOT NULL,
  "RegionName" character varying(255) DEFAULT NULL::character varying,
  "RegionType" character varying(50) DEFAULT NULL::character varying,
  "Latitude" numeric(9,6) DEFAULT NULL::numeric,
  "Longitude" numeric(9,6) DEFAULT NULL::numeric,
*/

type IRegionRepository interface {
	ListByName(regionName string) []*Region
	Save(region *Region) *Region
	Get(regionId int64) *Region

	CreateGenericRegion(regions []interface{})
	BulkRegionHotelsInsert(mappings []*RegionHotelMapping) error

	// Fetch all POI that do not have city/neighborhood parents
	ListRegionsNOCityOrNeighborhoodParents() []*RegionId
	// Fetch all City/Neighborhoods parents of POI / Stations
	ListRegionsWithCityOrNeighborhoodParents() []*RegionId

	// SELECT rr_restrict_poi_mappings_by_km_radius(2)
	ExecPoiMappingRestriction() error
	ExecPoiMappingFileRestriction() error

	ListNeighborhoodRegions(parentRegionId int64) []*ParentRegion
}

type RegionRepository struct {
	BaseRepository
}

func NewRegionRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *RegionRepository {

	rep := &RegionRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *RegionRepository) Get(regionId int64) *Region {
	ormDb := m.GetConnection()

	var region *Region = &Region{}

	notFound := ormDb.Where(`"RegionID"=?`, regionId).First(region).RecordNotFound()

	if notFound {
		return nil
	} else {
		return region
	}
}

func (m *RegionRepository) Save(region *Region) *Region {

	ormDb := m.GetConnection()

	currentRecord := m.Get(region.Id)

	if currentRecord == nil {
		ormDb.Create(region)
	} else {
		ormDb.Save(region)
	}

	return region
}

func (m *RegionRepository) ListByName(regionName string) []*Region {

	ormDb := m.GetConnection()

	var regions []*Region

	ormDb.Where(`"RegionName" ilike ?`, regionName).Find(&regions)

	return regions
}

func (m *RegionRepository) ListNeighborhoodRegions(parentRegionId int64) []*ParentRegion {

	ormDb := m.GetConnection()

	var regions []*ParentRegion

	ormDb.Where(`"RegionType" = 'Neighborhood' and "ParentRegionID" = ?`, parentRegionId).Find(&regions)

	return regions
}

func (m *RegionRepository) CreateGenericRegion(regions []interface{}) {

	ormDb := m.GetConnection()

	fmt.Println("A", regions)

	for _, region := range regions {
		fmt.Println("B", region)
		errDb := ormDb.Create(region)

		fmt.Println("C", region)

		if errDb.Error != nil {
			fmt.Println("CreateGenericRegion", errDb.Error)
		}
	}
}

func (m *RegionRepository) BulkRegionHotelsInsert(mappings []*RegionHotelMapping) error {

	if len(mappings) == 0 {
		return nil
	}

	ormDb := m.GetConnection()

	valueStrings := make([]string, 0, len(mappings))
	valueArgs := make([]interface{}, 0, len(mappings)*2)
	for _, mapping := range mappings {
		valueStrings = append(valueStrings, "(?, ?)")
		valueArgs = append(valueArgs, mapping.RegionId)
		valueArgs = append(valueArgs, mapping.HotelId)
	}

	stmt := fmt.Sprintf(`INSERT INTO `+mappings[0].TableName()+` ("RegionID", "EANHotelID") VALUES %s`,
		strings.Join(valueStrings, ","))

	errDb := ormDb.Exec(stmt, valueArgs...)

	return errDb.Error
}

// Fetch all POI that do not have city/neighborhood parents
func (m *RegionRepository) ListRegionsNOCityOrNeighborhoodParents() []*RegionId {

	ormDb := m.GetConnection()

	var regionIds []*RegionId

	// changed parentregionlist_tmp  to parentregionlist,  we have to get links for the next import
	ormDb.Raw(`
		SELECT DISTINCT "RegionID" as region_id FROM parentregionlist
		WHERE "RegionType" IN ('Point of Interest')
		AND "ParentRegionType" NOT IN ('City', 'Neighborhood')
		ORDER BY "RegionID"
	`).Find(&regionIds)

	return regionIds
}

// Fetch all City/Neighborhoods parents of POI / Stations
func (m *RegionRepository) ListRegionsWithCityOrNeighborhoodParents() []*RegionId {

	ormDb := m.GetConnection()

	var regionIds []*RegionId

	// changed parentregionlist_tmp  to parentregionlist,  we have to get links for the next import
	ormDb.Raw(`
		SELECT DISTINCT "ParentRegionID" as region_id FROM parentregionlist
		WHERE "RegionType" IN ('Point of Interest')
		AND "ParentRegionType" IN ('City', 'Neighborhood')
		ORDER BY "ParentRegionID"
	`).Find(&regionIds)

	return regionIds
}

// SELECT rr_restrict_poi_mappings_by_km_radius(2)
func (m *RegionRepository) ExecPoiMappingRestriction() error {

	ormDb := m.GetConnection()

	errDb := ormDb.Exec("SELECT rr_restrict_poi_mappings_by_km_radius(2)")

	return errDb.Error
}

func (m *RegionRepository) ExecPoiMappingFileRestriction() error {

	ormDb := m.GetConnection()

	errDb := ormDb.Exec(`
update autocomplete_tmp
set
	"EANHotelIDList" = d.list,
	"EANHotelCount" = d.num	
from  
	(
		select	
			c."ID" as autocomplete_id,
			STRING_AGG(b."EANHotelID"::character varying, ',') AS list, 
			COUNT(*) AS num
		from 
			(
			select distinct region_id, property_id from poipropertymapping_tmp
			) a
			join autocomplete_tmp c on a.region_id = c."RegionID" and c."Type" = 'Landmarks'
			join ActivePropertyList_tmp b on 'rap_' || a.property_id = b.master_provider_hotel_id
			left outer join activepropertylist_deleted d on b."EANHotelID" = d."EANHotelID"
		where d."EANHotelID" is null
		group by c."ID"
	) d
where autocomplete_tmp."ID" = d.autocomplete_id;
`)

	return errDb.Error
}
