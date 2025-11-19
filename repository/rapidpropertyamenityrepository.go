package repository

type RapidPropertyAmenity struct {
	PropertyId int64  `json:"property_id" gorm:"column:property_id"`
	AmenityId  int64  `json:"amenity_id" gorm:"column:amenity_id"`
	Name       string `json:"name" gorm:"column:name"`
}

func (m *RapidPropertyAmenity) TableName() string {
	return "r_property_amenity"
}

type IRapidPropertyAmenityRepository interface {
	Save(data *RapidPropertyAmenity) error
	Get(hotelId int64) *RapidPropertyAmenity
}

type RapidPropertyAmenityRepository struct {
	BaseRepository
}

func NewRapidPropertyAmenityRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *RapidPropertyAmenityRepository {

	rep := &RapidPropertyAmenityRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *RapidPropertyAmenityRepository) Save(data *RapidPropertyAmenity) error {

	ormDb := m.GetConnection()
	var temp RapidPropertyAmenity
	return ormDb.Where(&RapidPropertyAmenity{
		AmenityId: data.AmenityId,
	}).Assign(data).FirstOrCreate(&temp).Error
}

func (m *RapidPropertyAmenityRepository) Get(amenityId int64) *RapidPropertyAmenity {
	ormDb := m.GetConnection()

	var result RapidPropertyAmenity

	if ormDb.Where("amenity_id=?", amenityId).First(&result).RecordNotFound() {
		return nil
	} else {
		return &result
	}
}
