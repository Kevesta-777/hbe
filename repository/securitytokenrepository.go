package repository

import (
	"time"
)

type SecurityToken struct {
	ProviderId   int       `gorm:"primary_key;column:provider_id"`
	AccessToken  string    `gorm:"column:access_token"`
	RefreshToken string    `gorm:"column:refresh_token"`
	ExpiredAt    time.Time `gorm:"column:expired_at"`
}

func (m *SecurityToken) TableName() string {
	return "security_token"
}

type ISecurityTokenRepository interface {
	GetByProviderId(providerId int) *SecurityToken
	Save(securityToken *SecurityToken) *SecurityToken
}

type SecurityTokenRepository struct {
	BaseRepository
}

func NewSecurityTokenRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *SecurityTokenRepository {

	rep := &SecurityTokenRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *SecurityTokenRepository) GetByProviderId(providerId int) *SecurityToken {

	ormDb := m.GetConnection()

	var securityToken SecurityToken

	if ormDb.Where(`provider_id = ?`, providerId).First(&securityToken).RecordNotFound() {
		return nil
	} else {
		return &securityToken
	}
}

func (m *SecurityTokenRepository) Save(securityToken *SecurityToken) *SecurityToken {

	ormDb := m.GetConnection()

	currentRecord := m.GetByProviderId(securityToken.ProviderId)

	if currentRecord == nil {
		ormDb.Create(securityToken)
	} else {
		ormDb.Save(securityToken)
	}

	return securityToken
}
