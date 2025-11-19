package repository

type UserRole struct {
	Id       int    `gorm:"primary_key;column:id"`
	RoleName string `gorm:"column:role_name"`
}

func (m *UserRole) TableName() string {
	return "user_role"
}

type IUserRoleRepository interface {
	GetList() []*UserRole
}

type UserRoleRepository struct {
	BaseRepository
}

func NewUserRoleRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *UserRoleRepository {

	rep := &UserRoleRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *UserRoleRepository) GetList() []*UserRole {

	ormDb := m.GetConnection()

	var userRoles []*UserRole

	ormDb.Find(&userRoles)

	return userRoles
}
