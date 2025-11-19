package repository

import (
	"database/sql"
	"time"
)

type ItineraryRange struct {
	Id           int            `gorm:"primary_key;column:id" json:"id"`
	AgencyId     int            `gorm:"column:agency_id"`
	UserId       int            `gorm:"column:user_id"`
	ItineraryId  int            `gorm:"column:itinerary_id"`
	RangeDays    int            `gorm:"column:range_days"`
	StartDate    time.Time      `gorm:"column:start_date"`
	Availability sql.NullString `gorm:"column:availability"`
	Frequency    int            `gorm:"column:frequency"`
	Enabled      bool           `gorm:"column:enabled"`
	CollectedAt  time.Time      `gorm:"column:collected_at"`
	CreatedAt    time.Time      `gorm:"column:created_at"`
	UpdatedAt    time.Time      `gorm:"column:updated_at"`
}

func (m *ItineraryRange) TableName() string {
	return "itinerary_range"
}

type IItineraryRangeRepository interface {
	Get(id int) *ItineraryRange
	GetByItinerary(itineraryId int) *ItineraryRange
	Save(data *ItineraryRange) *ItineraryRange
	GetEnabledItineraryRanges() []*ItineraryRange
}

type ItineraryRangeRepository struct {
	BaseRepository
}

func NewItineraryRangeRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *ItineraryRangeRepository {

	rep := &ItineraryRangeRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *ItineraryRangeRepository) Save(data *ItineraryRange) *ItineraryRange {

	ormDb := m.GetConnection()

	if data.Id == 0 {

		ormDb.Create(data)
	} else {

		ormDb.Save(data)
	}

	return data
}

func (m *ItineraryRangeRepository) Get(id int) *ItineraryRange {

	ormDb := m.GetConnection()

	var ret *ItineraryRange = &ItineraryRange{}

	notFound := ormDb.Where(id).First(ret).RecordNotFound()

	if notFound {
		return nil
	} else {
		return ret
	}
}

func (m *ItineraryRangeRepository) GetByItinerary(itineraryId int) *ItineraryRange {

	ormDb := m.GetConnection()

	var ret *ItineraryRange = &ItineraryRange{}

	notFound := ormDb.Where("itinerary_id=?", itineraryId).Order("id ASC").First(ret).RecordNotFound()

	if notFound {
		return nil
	} else {
		return ret
	}
}

func (m *ItineraryRangeRepository) GetEnabledItineraryRanges() []*ItineraryRange {

	ormDb := m.GetConnection()

	var results []*ItineraryRange

	ormDb.Where("enabled = true and (collected_at is null or EXTRACT(EPOCH FROM (now() - collected_at))/3600 > frequency)").Find(&results)

	return results
}
