package repository

import (
	"github.com/jinzhu/gorm"
	. "roomres/api/model"
)

type ProviderRepository struct {
	BaseRepository
}

func NewProviderRepository(db *gorm.DB) *ProviderRepository {
	rep := &ProviderRepository{}
	rep.Db = db
	return rep
}

func (m *ProviderRepository) FindProviders(name string) (providers []*Provider, err error) {
	db := m.GetConnection()
	err = db.Order("id").Find(&providers).Error
	return
}

func (m *ProviderRepository) Find(id int) (provider *Provider, err error) {
	db := m.GetConnection()
	u := &Provider{}
	err = db.First(u, id).Error
	return u, err
}

func (m *ProviderRepository) Create(provider *Provider) (err error) {
	db := m.GetConnection()
	err = db.Create(provider).Error
	return
}

func (m *ProviderRepository) Update(provider *Provider) (err error) {
	db := m.GetConnection()
	err = db.Save(provider).Error
	return
}

func (m *ProviderRepository) Delete(id int) (err error) {
	db := m.GetConnection()
	u := &Provider{}
	err = db.First(u, id).Error
	err = db.Delete(u).Error
	return
}
