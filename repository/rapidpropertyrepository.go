package repository

type RapidProperty struct {
	RegionId      int64 `json:"region_id" gorm:"column:region_id"`
	MappingTypeId int32 `json:"mapping_type_id" gorm:"column:mapping_type_id"`
	PropertyId    int64 `json:"property_id" gorm:"column:property_id"`
}

func (m *RapidProperty) TableName() string {
	return "r_region_property"
}

type IRapidPropertyRepository interface {
	Save(data *RapidProperty) error
	Get(hotelId int64) *RapidProperty
}

type RapidPropertyRepository struct {
	BaseRepository
}

func NewRapidPropertyRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *RapidPropertyRepository {

	rep := &RapidPropertyRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *RapidPropertyRepository) Save(data *RapidProperty) error {

	ormDb := m.GetConnection()
	var temp RapidProperty
	return ormDb.Where(&RapidProperty{
		RegionId:   data.RegionId,
		PropertyId: data.PropertyId,
	}).Assign(data).FirstOrCreate(&temp).Error
}

func (m *RapidPropertyRepository) Get(hotelId int64) *RapidProperty {
	ormDb := m.GetConnection()

	var result RapidProperty

	if ormDb.Where("rapid_hotel_id=?", hotelId).First(&result).RecordNotFound() {
		return nil
	} else {
		return &result
	}
}
