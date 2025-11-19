package repository

import (
	"github.com/jinzhu/gorm"
)

type BaseRepository struct {
	Db *gorm.DB
}

func (m *BaseRepository) GetConnection() *gorm.DB {
	return m.Db
}
