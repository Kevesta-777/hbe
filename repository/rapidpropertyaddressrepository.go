package repository

type RapidPropertyAddress struct {
	PropertyId  int64  `json:"property_id" gorm:"column:property_id"`
	Line1       string `json:"line_1" gorm:"column:line_1"`
	City        string `json:"city" gorm:"column:city"`
	PostalCode  string `json:"postal_code" gorm:"column:postal_code"`
	CountryCode string `json:"country_code" gorm:"column:country_code"`
	Obfuscated  bool   `json:"obfuscated" gorm:"column:obfuscated"`
}

func (m *RapidPropertyAddress) TableName() string {
	return "r_property_address"
}

type IRapidPropertyAddressRepository interface {
	Save(data *RapidPropertyAddress) error
	Get(hotelId int64) *RapidPropertyAddress
}

type RapidPropertyAddressRepository struct {
	BaseRepository
}

func NewRapidPropertyAddressRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *RapidPropertyAddressRepository {

	rep := &RapidPropertyAddressRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *RapidPropertyAddressRepository) Save(data *RapidPropertyAddress) error {

	ormDb := m.GetConnection()
	var temp RapidPropertyAddress
	return ormDb.Where(&RapidPropertyAddress{
		PropertyId: data.PropertyId,
	}).Assign(data).FirstOrCreate(&temp).Error
}

func (m *RapidPropertyAddressRepository) Get(hotelId int64) *RapidPropertyAddress {
	ormDb := m.GetConnection()

	var result RapidPropertyAddress

	if ormDb.Where("property_id=?", hotelId).First(&result).RecordNotFound() {
		return nil
	} else {
		return &result
	}
}
