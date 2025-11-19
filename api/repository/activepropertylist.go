package repository

import (
	"github.com/jinzhu/gorm"
	. "roomres/api/model"
)

type ActivepropertylistRepository struct {
	BaseRepository
}

func NewActivepropertylistRepository(db *gorm.DB) *ActivepropertylistRepository {
	rep := &ActivepropertylistRepository{}
	rep.Db = db
	return rep
}

func (m *ActivepropertylistRepository) FindActivepropertylists(name string, limit int, offset int) ([]*Activepropertylist, error) {
	db := m.GetConnection()
	activepropertylists := []*Activepropertylist{}
	err := db.Order(`"EANHotelID"`).Limit(limit).Offset(offset).Where(`"Name" ilike ?`, "%"+name+"%").Find(&activepropertylists).Error
	// err = db.Order("id ASC").Limit(limit).Offset(offset).Where(`provider_id = ?
	// and content_item_enum = 1
	// and UPPER(content_item_data->>'Name') like ?
	// and content_item_data->>'StarRating' >= ?
	// `, providerId, "%"+strings.ToUpper(query)+"%", starRating).Find(&hotactivepropertylistsels).Error

	return activepropertylists, err
}

func (m *ActivepropertylistRepository) GetTotalActivepropertylistCount(name string) (count int, err error) {
	db := m.GetConnection()
	err = db.Model(&Activepropertylist{}).Where(`"Name" ilike ?`, "%"+name+"%").Count(&count).Error
	return
}

func (m *ActivepropertylistRepository) Find(id int) (activepropertylist *Activepropertylist, err error) {
	db := m.GetConnection()
	u := &Activepropertylist{}
	err = db.First(u, `"EANHotelID" = ?`, id).Error
	return u, err
}

func (m *ActivepropertylistRepository) Create(activepropertylist *Activepropertylist) (err error) {
	db := m.GetConnection()
	err = db.Create(activepropertylist).Error
	return
}

func (m *ActivepropertylistRepository) Update(activepropertylist *Activepropertylist) (err error) {
	db := m.GetConnection()
	// u := &Activepropertylist{}
	// err = db.First(u, `"EANHotelID" = ?`, activepropertylist.EANHotelId).Error
	// err = db.Delete(u).Error
	err = db.Where(`"EANHotelID" = ?`, activepropertylist.EANHotelId).Delete(Activepropertylist{}).Error
	err = db.Save(activepropertylist).Error
	return
}

func (m *ActivepropertylistRepository) Delete(id int) (err error) {
	db := m.GetConnection()
	u := &Activepropertylist{}
	err = db.First(u, `"EANHotelID" = ?`, id).Error
	err = db.Delete(u).Error
	return
}
