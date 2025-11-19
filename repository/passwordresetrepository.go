package repository

import (
	"fmt"
	"time"
)

type PasswordReset struct {
	Email     string    `gorm:"column:email"`
	Token     string    `gorm:"column:token"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (m *PasswordReset) TableName() string {
	return "password_resets"
}

type IPasswordResetRepository interface {
	InsertOrUpdate(passwordReset *PasswordReset) error
	ListByToken(token string) []*PasswordReset
	Delete(passwordReset *PasswordReset) error
}

type PasswordResetRepository struct {
	BaseRepository
}

func NewPasswordResetRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *PasswordResetRepository {

	rep := &PasswordResetRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *PasswordResetRepository) InsertOrUpdate(passwordReset *PasswordReset) error {

	ormDb := m.GetConnection()

	trn := ormDb.Begin()

	err := trn.Exec(`
	update password_resets
	set
		token = ?,
		created_at = ?
	where email = ?
	`, passwordReset.Token, passwordReset.CreatedAt, passwordReset.Email)

	if err.Error != nil {
		fmt.Println("PasswordResetRepository update password_resets ", err.Error)
		trn.Rollback()
		return err.Error
	}

	err = ormDb.Exec(`
	insert into password_resets
	(email, token, created_at)
	select
		? as email, 
		? as token, 
		? as created_at
	where not exists(select * from password_resets where email = ?)
	`, passwordReset.Email, passwordReset.Token, passwordReset.CreatedAt, passwordReset.Email)

	if err.Error != nil {
		fmt.Println("PasswordResetRepository insert into password_resets ", err.Error)
		trn.Rollback()
		return err.Error
	}

	err = trn.Commit()

	return err.Error
}

func (m *PasswordResetRepository) ListByToken(token string) []*PasswordReset {

	ormDb := m.GetConnection()

	var items []*PasswordReset

	ormDb.Where("token = ?", token).Find(&items)

	return items
}

func (m *PasswordResetRepository) Delete(passwordReset *PasswordReset) error {

	ormDb := m.GetConnection()

	err := ormDb.Exec("delete from password_resets where token = ? and email = ?", passwordReset.Token, passwordReset.Email)

	return err.Error
}
