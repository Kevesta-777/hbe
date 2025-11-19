package repository

import "database/sql"

const (
	RapidRegion_Continent           = 1
	RapidRegion_Country             = 2
	RapidRegion_Province_state      = 3
	RapidRegion_High_level_region   = 4
	RapidRegion_Multi_city_vicinity = 5
	RapidRegion_City                = 6
	RapidRegion_Neighborhood        = 7
	RapidRegion_Airport             = 8
	RapidRegion_Point_of_interest   = 9
	RapidRegion_Train_station       = 10
	RapidRegion_Metro_station       = 11
)

var (
	RapidRegionNameMappings = map[string]int{
		"continent":           RapidRegion_Continent,
		"country":             RapidRegion_Country,
		"province_state":      RapidRegion_Province_state,
		"high_level_region":   RapidRegion_High_level_region,
		"multi_city_vicinity": RapidRegion_Multi_city_vicinity,
		"city":                RapidRegion_City,
		"neighborhood":        RapidRegion_Neighborhood,
		"airport":             RapidRegion_Airport,
		"point_of_interest":   RapidRegion_Point_of_interest,
		"train_station":       RapidRegion_Train_station,
		"metro_station":       RapidRegion_Metro_station,
	}
)

type RapidRegion struct {
	Id              int64          `gorm:"column:id"`
	RegionTypeId    int            `gorm:"column:type_id"`
	RegionName      string         `gorm:"column:name"`
	RegionNameFull  string         `gorm:"column:full_name"`
	IataAirportCode sql.NullString `gorm:"column:iata_airport_code"`
	CountryCode     string         `gorm:"column:country_code"`
	Descriptor      sql.NullString `gorm:"column:descriptor"`
	CenterLon       float64        `gorm:"column:center_lon"`
	CenterLat       float64        `gorm:"column:center_lat"`
	Details         string         `gorm:"column:details"`

	CustomTableName string `gorm:"-"`
}

func (m *RapidRegion) TableName() string {

	if m.CustomTableName == "" {
		return "r_region"
	}

	return m.CustomTableName
}

type RapidRegionDetailOnly struct {
	Id      int64  `gorm:"column:id"`
	Details string `gorm:"column:details"`
}

func (m *RapidRegionDetailOnly) TableName() string {

	return "r_regiondetailonly"
}

type IRapidRegionRepository interface {
	Save(data *RapidRegion) error
	Get(Id int64) *RapidRegion

	SaveDetailsOnly(data *RapidRegionDetailOnly) error
	ListAllDetailsOnly() []*RapidRegionDetailOnly
	GetDetailsOnly(regionId int64) *RapidRegionDetailOnly
}

type RapidRegionRepository struct {
	BaseRepository
}

func NewRapidRegionRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *RapidRegionRepository {

	rep := &RapidRegionRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *RapidRegionRepository) Save(data *RapidRegion) error {

	ormDb := m.GetConnection()
	var temp RapidRegion
	return ormDb.Where(&RapidRegion{
		Id: data.Id,
	}).Assign(data).FirstOrCreate(&temp).Error
}

func (m *RapidRegionRepository) Get(Id int64) *RapidRegion {
	ormDb := m.GetConnection()

	var result RapidRegion

	if ormDb.Where("id=?", Id).First(&result).RecordNotFound() {
		return nil
	} else {
		return &result
	}
}

func (m *RapidRegionRepository) SaveDetailsOnly(data *RapidRegionDetailOnly) error {

	ormDb := m.GetConnection()
	var temp RapidRegionDetailOnly
	return ormDb.Where(&RapidRegionDetailOnly{
		Id: data.Id,
	}).Assign(data).FirstOrCreate(&temp).Error

}

func (m *RapidRegionRepository) ListAllDetailsOnly() []*RapidRegionDetailOnly {

	ormDb := m.GetConnection()

	var regions []*RapidRegionDetailOnly

	ormDb.Select("id").Find(&regions)

	return regions
}

func (m *RapidRegionRepository) GetDetailsOnly(regionId int64) *RapidRegionDetailOnly {
	ormDb := m.GetConnection()

	var result RapidRegionDetailOnly

	if ormDb.Where("id=?", regionId).First(&result).RecordNotFound() {
		return nil
	} else {
		return &result
	}
}