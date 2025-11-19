package repository

type AcquisitionSource struct {
	Id          int    `gorm:"primary_key;column:id"`
	Name        string `gorm:"column:name"`
	DisplayName string `gorm:"column:display_name"`
	Territory   string `gorm:"column:territory"`
}

func (m *AcquisitionSource) TableName() string {
	return "acquisitionsource"
}

type IAcquisitionSourceRepository interface {
	List() []*AcquisitionSource
}

type AcquisitionSourceRepository struct {
	BaseRepository
}

func NewAcquisitionSourceRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *AcquisitionSourceRepository {

	rep := &AcquisitionSourceRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *AcquisitionSourceRepository) List() []*AcquisitionSource {

	ormDb := m.GetConnection()

	var acquisitionsources []*AcquisitionSource

	ormDb.Order("name").Find(&acquisitionsources)

	return acquisitionsources
}
