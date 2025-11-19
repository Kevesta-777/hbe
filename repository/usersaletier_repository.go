package repository

type UserSaleTier struct {
	Id   int    `gorm:"primary_key;column:id"`
	Name string `gorm:"column:name"`
}

func (m *UserSaleTier) TableName() string {
	return "user_sale_tier"
}

type IUserSaleTierRepository interface {
	List() []*UserSaleTier
	Update(userId, agencyId, userSaleTierId int) bool
}

type UserSaleTierRepository struct {
	BaseRepository
}

func NewUserSaleTierRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *UserSaleTierRepository {

	rep := &UserSaleTierRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *UserSaleTierRepository) List() []*UserSaleTier {

	ormDb := m.GetConnection()

	var userSaleTiers []*UserSaleTier

	ormDb.Find(&userSaleTiers)

	return userSaleTiers
}

func (m *UserSaleTierRepository) Update(userId, agencyId, userSaleTierId int) bool {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`
	update users
	set user_sale_tier_id = ?
	where id = ? and agency_id = ?`, userSaleTierId, userId, agencyId)

	if err.Error != nil {
		return false
	} else {
		return true
	}
}
