package repository

const (
	GstTypeGstEnum    int = 1
	GstTypeNoGstEnum  int = 2
	GstTypeIgnoreEnum int = 3
)

type ProviderCountryGst struct {
	Id          int     `gorm:"primary_key;column:id"`
	ProviderId  int     `gorm:"column:provider_id"`
	CountryCode string  `gorm:"column:country_code"`
	GstType     int     `gorm:"column:gst_type"`
	GstValue    float32 `gorm:"column:gst_value"`
}

func (m *ProviderCountryGst) TableName() string {
	return "provider_country_gst"
}

type IProviderCountryGstRepository interface {
	List() []*ProviderCountryGst
}

type ProviderCountryGstRepository struct {
	BaseRepository
}

func NewProviderCountryGstRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *ProviderCountryGstRepository {

	rep := &ProviderCountryGstRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *ProviderCountryGstRepository) List() []*ProviderCountryGst {

	ormDb := m.GetConnection()

	var providerCountryGsts []*ProviderCountryGst

	ormDb.Find(&providerCountryGsts)

	return providerCountryGsts
}
