package repository

type BookingGroup struct {
	GroupCode string `gorm:"column:booking_group_code" json:"groupCode"`
}

func (m *BookingGroup) TableName() string {
	return "bookings"
}

type ItineraryCode struct {
	AgencyId int    `gorm:"column:agency_id"`
	Prefix   string `gorm:"column:prefix"`
	IncValue int    `gorm:"column:inc_value"`
}

func (m *ItineraryCode) TableName() string {
	return "itinerary_code"
}

type IItineraryRepository interface {
	SearchBookingGroupsByAgencyAndUser(agencyId, userId int, bookingGroup string) []*BookingGroup
	SearchBookingGroupsByAgency(agencyId int, bookingGroup string) []*BookingGroup
	GenerateNextItineraryCode(agencyId int, prefix string, nextIncValue func(currentIncValue int) int) *ItineraryCode
}

type ItineraryRepository struct {
	BaseRepository
}

func NewItineraryRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *ItineraryRepository {

	rep := &ItineraryRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *ItineraryRepository) SearchBookingGroupsByAgencyAndUser(agencyId, userId int, bookingGroup string) []*BookingGroup {

	ormDb := m.GetConnection()

	var groups []*BookingGroup

	ormDb.Raw(`select distinct booking_group_code from bookings where agency_id = ? and user_id = ? and booking_group_code like ?`,
		agencyId,
		userId,
		"%"+bookingGroup+"%").Find(&groups)

	return groups
}

func (m *ItineraryRepository) SearchBookingGroupsByAgency(agencyId int, bookingGroup string) []*BookingGroup {

	ormDb := m.GetConnection()

	var groups []*BookingGroup

	ormDb.Raw(`select distinct booking_group_code from bookings where agency_id = ? and booking_group_code like ?`,
		agencyId,
		"%"+bookingGroup+"%").Find(&groups)

	return groups
}

func (m *ItineraryRepository) GenerateNextItineraryCode(agencyId int, prefix string, nextIncValue func(currentIncValue int) int) *ItineraryCode {

	ormDb := m.GetConnection()

	tx := ormDb.Begin()

	currentItineraryCode := &ItineraryCode{AgencyId: agencyId, Prefix: prefix, IncValue: 0}

	tx.Where("agency_id = ? and prefix = ?", agencyId, prefix).Order("inc_value desc").First(currentItineraryCode)

	currentItineraryCode.IncValue = nextIncValue(currentItineraryCode.IncValue)

	tx.Create(currentItineraryCode)

	tx.Commit()

	return currentItineraryCode
}
