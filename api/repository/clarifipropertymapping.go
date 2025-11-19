package repository

import (
	"fmt"

	"github.com/jinzhu/gorm"
	. "roomres/api/model"
)

type ClarifiPropertyMappingRepository struct {
	BaseRepository
}

func NewClarifiPropertyMappingRepository(db *gorm.DB) *ClarifiPropertyMappingRepository {
	rep := &ClarifiPropertyMappingRepository{}
	rep.Db = db
	return rep
}

func (m *ClarifiPropertyMappingRepository) FindMapping(providerId int, supplierId string) (clarifiPropertyMapping *ClarifiPropertyMapping, err error) {
	db := m.GetConnection()
	clarifiPropertyMapping = &ClarifiPropertyMapping{}
	err = db.Where("\"ProviderId\" = ? and \"SupplierId\" = ?", providerId, supplierId).First(clarifiPropertyMapping).Error
	return
}

func (m *ClarifiPropertyMappingRepository) FindMapping2(clarifiId int, providerId int) (clarifiPropertyMapping *ClarifiPropertyMapping, err error) {
	db := m.GetConnection()
	clarifiPropertyMapping = &ClarifiPropertyMapping{}
	err = db.Where("\"ClarifiId\" = ? and \"ProviderId\" = ?", clarifiId, providerId).First(clarifiPropertyMapping).Error
	return
}

func (m *ClarifiPropertyMappingRepository) FindMappings(clarifiId int) (clarifiPropertyMappings []*ClarifiPropertyMapping, err error) {
	db := m.GetConnection()
	err = db.Order("\"ProviderId\"").Where("\"ClarifiId\" = ?", clarifiId).Find(&clarifiPropertyMappings).Error
	return
}

func (m *ClarifiPropertyMappingRepository) Find(id int) (clarifiPropertyMapping *ClarifiPropertyMapping, err error) {
	db := m.GetConnection()
	u := &ClarifiPropertyMapping{}
	err = db.First(u, id).Error
	return u, err
}

func (m *ClarifiPropertyMappingRepository) Create(clarifiPropertyMapping *ClarifiPropertyMapping) (err error) {
	db := m.GetConnection()
	fmt.Printf("ClarifiPropertyMappingAction - %+v\n", clarifiPropertyMapping)
	err = db.Create(clarifiPropertyMapping).Error
	return
}

func (m *ClarifiPropertyMappingRepository) Update(clarifiPropertyMapping *ClarifiPropertyMapping) (err error) {
	db := m.GetConnection()
	err = db.Save(clarifiPropertyMapping).Error
	return
}

func (m *ClarifiPropertyMappingRepository) Delete(clarifiId int, providerId int) (err error) {
	db := m.GetConnection()
	//clarifiPropertyMapping := &ClarifiPropertyMapping{}
	err = db.Where("\"ProviderId\" = ? and \"ClarifiId\" = ?", providerId, clarifiId).Delete(ClarifiPropertyMapping{}).Error
	// if err == nil {
	// 	err = db.Delete(clarifiPropertyMapping).Error
	// }
	return
}

func (m *ClarifiPropertyMappingRepository) DeleteBySupplier(clarifiId int, providerId int, supplierId string) (err error) {
	db := m.GetConnection()

	err = db.Where("\"ProviderId\" = ? and \"ClarifiId\" = ? and \"SupplierId\" = ?", providerId, clarifiId, supplierId).Delete(ClarifiPropertyMapping{}).Error

	return
}
