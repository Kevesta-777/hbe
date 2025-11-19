package repository

type RapidDescendant struct {
	RegionId           int64 `json:"region_id" gorm:"column:region_id"`
	DescendantRegionId int64 `json:"descendant_region_id" gorm:"column:ancestor_region_id"`
}

func (m *RapidDescendant) TableName() string {
	return "r_region_descendant"
}

type IRapidDescendantRepository interface {
	Save(data *RapidDescendant) error
	Get(hotelId int64) *RapidDescendant
}

type RapidDescendantRepository struct {
	BaseRepository
}

func NewRapidDescendantRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *RapidDescendantRepository {

	rep := &RapidDescendantRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *RapidDescendantRepository) Save(data *RapidDescendant) error {

	ormDb := m.GetConnection()
	var temp RapidDescendant
	return ormDb.Where(&RapidDescendant{
		RegionId:           data.RegionId,
		DescendantRegionId: data.DescendantRegionId,
	}).Assign(data).FirstOrCreate(&temp).Error
}

func (m *RapidDescendantRepository) Get(hotelId int64) *RapidDescendant {
	ormDb := m.GetConnection()

	var result RapidDescendant

	if ormDb.Where("rapid_hotel_id=?", hotelId).First(&result).RecordNotFound() {
		return nil
	} else {
		return &result
	}
}
