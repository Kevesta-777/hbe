package repository

import (
	"time"
)

type DsAvailabilityUsed struct {
	Id         int       `gorm:"primary_key;column:id"`
	RoomId     int       `gorm:"column:room_id"`
	Date       time.Time `gorm:"column:date"`
	BookingId  int       `gorm:"column:booking_id"`
	Allotments int       `gorm:"column:allotments"`
	CreatedAt  time.Time `gorm:"column:created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at"`
}

func (m *DsAvailabilityUsed) TableName() string {
	return "ds_availability_used"
}

type IDsAvailabilityUsedRepository interface {
	ListAll() []*DsAvailabilityUsed
	Get(id int) *DsAvailabilityUsed
	Save(availabilityUsed *DsAvailabilityUsed) *DsAvailabilityUsed
	ReleaseAvailability(partnerId, bookingId int) error
}

type DsAvailabilityUsedRepository struct {
	BaseRepository
}

func NewDsAvailabilityUsedRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *DsAvailabilityUsedRepository {

	rep := &DsAvailabilityUsedRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *DsAvailabilityUsedRepository) ListAll() []*DsAvailabilityUsed {

	ormDb := m.GetConnection()

	var results []*DsAvailabilityUsed

	ormDb.Find(&results)

	return results
}

func (m *DsAvailabilityUsedRepository) Get(id int) *DsAvailabilityUsed {

	ormDb := m.GetConnection()

	var availabilityUsed *DsAvailabilityUsed = &DsAvailabilityUsed{}

	ormDb.Where(`id=?`, id).First(&availabilityUsed)

	return availabilityUsed
}

func (m *DsAvailabilityUsedRepository) Save(availabilityUsed *DsAvailabilityUsed) *DsAvailabilityUsed {

	ormDb := m.GetConnection()
	currentDsAvailabilityUsed := m.Get(availabilityUsed.Id)
	if availabilityUsed.Id == 0 || currentDsAvailabilityUsed == nil {
		ormDb.Create(availabilityUsed)
	} else {
		ormDb.Save(availabilityUsed)
	}

	return availabilityUsed
}

func (m *DsAvailabilityUsedRepository) ReleaseAvailability(partnerId, bookingId int) error {

	ormDb := m.GetConnection()

	errDb := ormDb.Exec(`
		update ds_availability_used
		set
			released_at = now()
		from ds_availability_used au
			join ds_room r on au.room_id = r.id
		where ds_availability_used.id = au.id
		and r.partner_id = ? and au.booking_id = ?
	`, partnerId, bookingId)

	return errDb.Error
}
