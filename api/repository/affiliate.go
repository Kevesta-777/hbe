package repository

import (
	"fmt"

	. "roomres/api/model"

	"github.com/jinzhu/gorm"
)

type AffiliateRepository struct {
	BaseRepository
}

func NewAffiliateRepository(db *gorm.DB) *AffiliateRepository {
	rep := &AffiliateRepository{}
	rep.Db = db
	return rep
}

func (m *AffiliateRepository) FindAffiliates() (affiliates []*Affiliate, count int, err error) {
	db := m.GetConnection()

	err = db.Model(&Affiliate{}).Count(&count).Error
	fmt.Printf("count=%d\n", count)
	if err == nil {
		err = db.Order("id").Find(&affiliates).Error
	}

	return
}
