package action

import (
	. "roomres/api/model"
	"roomres/api/repository"

	"github.com/jinzhu/gorm"
	"github.com/labstack/echo"
)

type UserAction struct {
	Context        echo.Context
	UserRepository *repository.UserRepository
}

func NewUserAction(context echo.Context) *UserAction {
	return &UserAction{
		Context:        context,
		UserRepository: repository.NewUserRepository(context.Get("db").(*gorm.DB)),
	}
}

func (m *UserAction) GetUsers(searchItem *UserSearch) (users []*User, totalCount int, err error) {

	users, totalCount, err = m.UserRepository.FindUsers(searchItem)
	return
}

func (m *UserAction) GetUsersByFilter(searchItem *UserSearch) (users []*User, totalCount int, err error) {

	users, totalCount, err = m.UserRepository.FindUsersByFilter(searchItem)
	return
}

func (m *UserAction) GetUser(id int) (*User, error) {
	return m.UserRepository.Find(id)
}

func (m *UserAction) GetUserByName(username string) (*User, error) {
	return m.UserRepository.FindByName(username)
}

func (m *UserAction) GetUserByEmail(email string) (*User, error) {
	return m.UserRepository.FindByEmail(email)
}

func (m *UserAction) CreateUser(user *User) error {
	return m.UserRepository.Create(user)
}

func (m *UserAction) UpdateUser(user *User) error {
	return m.UserRepository.Update(user)
}

func (m *UserAction) UpdateUserRole(user *User) error {
	return m.UserRepository.UpdateUserRole(user)
}

func (m *UserAction) DeleteUser(id int) error {
	return m.UserRepository.Delete(id)
}
