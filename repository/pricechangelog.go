package repository

import (
	"time"
)

type PriceChangeLog struct {
	Id                  int       `gorm:"column:id" json:"id"`
	UserId              int       `gorm:"column:user_id" json:"userId"`
	TypeId              int       `gorm:"column:type_id" json:"typeId"`
	ProviderId          int       `gorm:"column:provider_id" json:"providerId"`
	PriceChangeActionId int       `gorm:"column:pricechangeaction_id" json:"pricechangeactionId"`
	NewRate             float32   `gorm:"column:new_rate" json:"newRate"`
	OriginalRate        float32   `gorm:"column:original_rate" json:"originalRate"`
	CreatedAt           time.Time `gorm:"column:created_at"`
}

func (m *PriceChangeLog) TableName() string {
	return "pricechangelog"
}

type IPriceChangeLogRepository interface {
	Save(priceChangeLog *PriceChangeLog) error
}

type PriceChangeLogRepository struct {
	BaseRepository
}

func NewPriceChangeLogRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *PriceChangeLogRepository {

	rep := &PriceChangeLogRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *PriceChangeLogRepository) Save(priceChangeLog *PriceChangeLog) error {

	ormDb := m.GetConnection()
	var err error

	if priceChangeLog.Id == 0 {

		err = ormDb.Create(priceChangeLog).Error
	} else {

		err = ormDb.Save(priceChangeLog).Error
	}
	return err
}
