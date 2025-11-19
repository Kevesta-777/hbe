package repository

type RapidPropertyAttribute struct {
	PropertyId int64  `json:"property_id" gorm:"column:property_id"`
	Id         int64  `json:"id" gorm:"column:id"`
	Name       string `json:"name" gorm:"column:name"`
	Kind       string `json:"kind" gorm:"column:kind"`
}

func (m *RapidPropertyAttribute) TableName() string {
	return "r_property_attribute"
}

type IRapidPropertyAttributeRepository interface {
	Save(data *RapidPropertyAttribute) error
	Get(hotelId int64) *RapidPropertyAttribute
}

type RapidPropertyAttributeRepository struct {
	BaseRepository
}

func NewRapidPropertyAttributeRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *RapidPropertyAttributeRepository {

	rep := &RapidPropertyAttributeRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *RapidPropertyAttributeRepository) Save(data *RapidPropertyAttribute) error {

	ormDb := m.GetConnection()
	var temp RapidPropertyAttribute
	return ormDb.Where(&RapidPropertyAttribute{
		Id: data.Id,
	}).Assign(data).FirstOrCreate(&temp).Error
}

func (m *RapidPropertyAttributeRepository) Get(id int64) *RapidPropertyAttribute {
	ormDb := m.GetConnection()

	var result RapidPropertyAttribute

	if ormDb.Where("id=?", id).First(&result).RecordNotFound() {
		return nil
	} else {
		return &result
	}
}
