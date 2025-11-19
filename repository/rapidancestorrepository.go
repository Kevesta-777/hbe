package repository

type RapidAncestor struct {
	RegionId         int64 `json:"region_id" gorm:"column:region_id"`
	AncestorRegionId int64 `json:"ancestor_region_id" gorm:"column:ancestor_region_id"`
	AncestorTypeId   int32 `json:"ancestor_type_id" gorm:"column:ancestor_type_id"`
}

func (m *RapidAncestor) TableName() string {
	return "r_region_ancestor"
}

type IRapidAncestorRepository interface {
	Save(data *RapidAncestor) error
	Get(hotelId int64) *RapidAncestor
}

type RapidAncestorRepository struct {
	BaseRepository
}

func NewRapidAncestorRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *RapidAncestorRepository {

	rep := &RapidAncestorRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *RapidAncestorRepository) Save(data *RapidAncestor) error {

	ormDb := m.GetConnection()
	var temp RapidAncestor
	return ormDb.Where(&RapidAncestor{
		RegionId:         data.RegionId,
		AncestorRegionId: data.AncestorRegionId,
	}).Assign(data).FirstOrCreate(&temp).Error
}

func (m *RapidAncestorRepository) Get(hotelId int64) *RapidAncestor {
	ormDb := m.GetConnection()

	var result RapidAncestor

	if ormDb.Where("rapid_hotel_id=?", hotelId).First(&result).RecordNotFound() {
		return nil
	} else {
		return &result
	}
}
