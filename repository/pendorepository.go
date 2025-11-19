package repository

type UserTrackingForRead struct {
	AgencyId             int    `gorm:"column:agency_id"`
	UserId               int    `gorm:"column:user_id"`
	ProfileId            int    `gorm:"column:profile_id"`
	ProfileName          string `gorm:"column:profile_name"`
	AffiliateProfileId   int    `gorm:"column:affiliate_profile_id"`
	AffiliateProfileName string `gorm:"column:affiliate_profile_name"`
	P30S                 int    `gorm:"column:P30S"`
	P30H                 int    `gorm:"column:P30H"`
	P30T                 int    `gorm:"column:P30T"`
	P30A                 int    `gorm:"column:P30A"`
	P30C                 int    `gorm:"column:P30C"`
	P30Q                 int    `gorm:"column:P30Q"`
}

func (m *UserTrackingForRead) TableName() string {
	return "user_tracking"
}

type IPendoRepository interface {
	CheckUserTracking(userId, agencyId int) *UserTrackingForRead
}

type PendoRepository struct {
	BaseRepository
}

func NewPendoRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *PendoRepository {

	rep := &PendoRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *PendoRepository) CheckUserTracking(userId, agencyId int) *UserTrackingForRead {

	ormDb := m.GetConnection()

	userTracking := &UserTrackingForRead{}

	notFound := ormDb.Raw(`
	select ut.agency_id, ut.user_id, p.id as "profile_id", p.name as "profile_name", ap.id as "affiliate_profile_id", ap.name as "affiliate_profile_name", 
		us.last30days_searches as "P30S", us.last30days_hotelbookings as "P30H", us.last30days_transferbookings as "P30T",
		us.last30days_attractionbookings as "P30A", us.last30days_carrentalbookings as "P30C", us.last30days_quotes as "P30Q"
	from user_tracking ut
		left join agencies a on ut.agency_id = a.id
		left join profile p on a.profile_id = p.id
		left join affiliate_profile ap on a.affiliate_profile_id = ap.id
		left outer join users_stats us on ut.user_id = us.user_id
	where ut.agency_id = ? and ut.user_id = ?`, agencyId, userId).Scan(userTracking).RecordNotFound()

	if notFound {
		return nil
	} else {
		return userTracking
	}
}
