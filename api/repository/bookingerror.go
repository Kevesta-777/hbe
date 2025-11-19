package repository

import (
	"strconv"

	"github.com/jinzhu/gorm"
	. "roomres/api/model"
)

type BookingerrorRepository struct {
	BaseRepository
}

func NewBookingerrorRepository(db *gorm.DB) *BookingerrorRepository {
	rep := &BookingerrorRepository{}
	rep.Db = db
	return rep
}

func (m *BookingerrorRepository) FindBookingerrors(searchItem *BookingerrorSearch) (bookingerrors []*Bookingerror, count int, err error) {
	db := m.GetConnection()

	query := searchItem.Query

	queryInt, err := strconv.ParseInt(query, 10, 64)
	if err == nil {
		err = db.Model(&Bookingerror{}).Where("booking_id = ?", queryInt).Count(&count).Error
		if err != nil {
			return nil, 0, err
		}
		err = db.Order("booking_id").Where("booking_id = ?", queryInt).Find(&bookingerrors).Error
	} else {
		err = db.Model(&Bookingerror{}).Count(&count).Error
		if err != nil {
			return nil, 0, err
		}
		err = db.Order("booking_id").Find(&bookingerrors).Error
	}

	return bookingerrors, count, nil
}

func (m *BookingerrorRepository) Find(getItem *BookingerrorGet) (bookingerror *Bookingerror, err error) {
	db := m.GetConnection()
	id := getItem.BookingId
	res := db.Model(&Bookingerror{})
	u := &Bookingerror{}
	err = res.Where("booking_id = ?", id).First(u).Error
	return u, err
}

func (m *BookingerrorRepository) Create(bookingerror *Bookingerror) (err error) {
	db := m.GetConnection()

	db.Table("bookingerror").Create(bookingerror)
	return
}

func (m *BookingerrorRepository) Delete(id int) (err error) {
	db := m.GetConnection()
	u := &Bookingerror{}
	err = db.First(u, id).Error
	err = db.Delete(u).Error
	return
}
