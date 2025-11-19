package repository

import "time"

type MultitourCity struct {
	Id             int       `gorm:"column:id"`
	DestinationId  int       `gorm:"column:destination_id"`
	Title          string    `gorm:"column:title"`
	Code           string    `gorm:"column:code"`
	AvailableCount int       `gorm:"column:available_count"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
}

func (m *MultitourCity) TableName() string {
	return "multitour_city"
}

type IMultitourCityRepository interface {
	SearchAll() []*MultitourCity
	Search() []*MultitourCity
	Save(attractionDestination *MultitourCity) *MultitourCity
}

type MultitourCityRepository struct {
	BaseRepository
}

func NewMultitourCityRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *MultitourCityRepository {

	rep := &MultitourCityRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *MultitourCityRepository) SearchAll() []*MultitourCity {

	ormDb := m.GetConnection()

	var destinations []*MultitourCity

	ormDb.Find(&destinations)

	return destinations
}

func (m *MultitourCityRepository) Search() []*MultitourCity {

	ormDb := m.GetConnection()

	var destinations []*MultitourCity

	ormDb.Where("available_count > 0").Find(&destinations)

	return destinations
}

func (m *MultitourCityRepository) Save(destination *MultitourCity) *MultitourCity {

	ormDb := m.GetConnection()
	var temp MultitourCity
	destination.UpdatedAt = time.Now()

	ormDb.Where(&MultitourCity{
		Code: destination.Code,
	}).Assign(destination).FirstOrCreate(&temp)
	return &temp
}
