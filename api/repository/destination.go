package repository

import (
	//. "roomres/api/model"
	"github.com/jinzhu/gorm"
)

type DestnationRepository struct {
	BaseRepository
}

func NewDestnationRepository(db *gorm.DB) *DestnationRepository {
	rep := &DestnationRepository{}
	rep.Db = db
	return rep
}

// func (m *DestnationRepository) FindDestnations(query string) (destinations []*Destnation, err error) {
// 	db := m.GetConnection()
// 	err = db.Order(`"RegionName" ASC`).Limit(20).Offset(0).Where(`UPPER("RegionName") like ?`, "%"+strings.ToUpper(query)+"%").Find(&destinations).Error
// 	return
// }
