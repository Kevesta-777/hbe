package repository

import (
	"fmt"

	. "roomres/api/model"

	"github.com/jinzhu/gorm"
)

type SupplierRepository struct {
	BaseRepository
}

func NewSupplierRepository(db *gorm.DB) *SupplierRepository {
	rep := &SupplierRepository{}
	rep.Db = db
	return rep
}

func (m *SupplierRepository) FindSuppliers() (suppliers []*Supplier, count int, err error) {
	db := m.GetConnection()

	err = db.Model(&Supplier{}).Count(&count).Error
	fmt.Printf("count=%d\n", count)
	if err == nil {
		err = db.Order("id").Find(&suppliers).Error
	}

	return
}
