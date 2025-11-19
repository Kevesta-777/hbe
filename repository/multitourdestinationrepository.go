package repository

import "time"

type MultitourDestination struct {
	Id             int       `gorm:"column:id"`
	Title          string    `gorm:"column:title"`
	Code           string    `gorm:"column:code"`
	AvailableCount int       `gorm:"column:available_count"`
	RegionId       int       `gorm:"column:region_id"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
}

func (m *MultitourDestination) TableName() string {
	return "multitour_destination"
}

type MultitourRegion struct {
	Id        int    `gorm:"column:id"`
	Name      string `gorm:"column:name"`
	SortIndex int    `gorm:"column:sort_index"`
}

func (m *MultitourRegion) TableName() string {
	return "multitour_region"
}

type IMultitourDestinationRepository interface {
	SearchAll() []*MultitourDestination
	Search() []*MultitourDestination
	Save(attractionDestination *MultitourDestination) *MultitourDestination

	SearchAllRegions() []*MultitourRegion
}

type MultitourDestinationRepository struct {
	BaseRepository
}

func NewMultitourDestinationRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *MultitourDestinationRepository {

	rep := &MultitourDestinationRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *MultitourDestinationRepository) SearchAll() []*MultitourDestination {

	ormDb := m.GetConnection()

	var destinations []*MultitourDestination

	ormDb.Find(&destinations)

	return destinations
}

func (m *MultitourDestinationRepository) Search() []*MultitourDestination {

	ormDb := m.GetConnection()

	var destinations []*MultitourDestination

	ormDb.Where("available_count > 0").Find(&destinations)

	return destinations
}

func (m *MultitourDestinationRepository) Save(destination *MultitourDestination) *MultitourDestination {

	ormDb := m.GetConnection()
	var temp MultitourDestination
	destination.UpdatedAt = time.Now()

	ormDb.Where(&MultitourDestination{
		Code: destination.Code,
	}).Assign(destination).FirstOrCreate(&temp)
	return &temp
}

func (m *MultitourDestinationRepository) SearchAllRegions() []*MultitourRegion {

	ormDb := m.GetConnection()

	var regions []*MultitourRegion

	ormDb.Find(&regions)

	return regions
}
