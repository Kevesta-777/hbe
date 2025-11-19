package repository

type SingleCounter struct {
	Counter int `gorm:"column:counter"`
}

type IDashboardRepository interface {
	CountItineraries(agencyId, userId int, statuses []int) int
}

type DashboardRepository struct {
	BaseRepository
}

func NewDashboardRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *DashboardRepository {

	rep := &DashboardRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *DashboardRepository) CountItineraries(agencyId, userId int, statuses []int) int {

	ormDb := m.GetConnection()

	var counter SingleCounter

	//ormDb.Raw("select count(*) as counter from itinerary where agency_id = ? and user_id = ? and status in (?)",
	//	agencyId, userId, statuses).Scan(&counter)

	ormDb.Raw("select count(*) as counter from itinerary where agency_id = ? and status in (?)",
		agencyId, statuses).Scan(&counter)

	return counter.Counter
}
