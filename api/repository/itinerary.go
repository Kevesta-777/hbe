package repository

import (
	"roomres/api/model"
	"strconv"
	"time"

	"github.com/jinzhu/gorm"
	. "roomres/api/model"
	"roomres/utils"
)

type ItineraryRepository struct {
	BaseRepository
}

func NewItineraryRepository(db *gorm.DB) *ItineraryRepository {
	rep := &ItineraryRepository{}
	rep.Db = db
	return rep
}

func (m *ItineraryRepository) UpdateHoldDate(holdDateInfo *HoldDateInfo) (newHoldDate time.Time, err error) {
	db := m.GetConnection()
	itinerary := &model.Itinerary{}
	var newDate time.Time
	err = db.Model(&Itinerary{}).Where("id = ? AND agency_id = ?", holdDateInfo.ItineraryID, holdDateInfo.AgencyID).First(&itinerary).Error
	if err == nil {
		holdDateInt, _ := strconv.Atoi(holdDateInfo.HoldDate)
		newDate = utils.FewDurationLaterFrom(itinerary.HoldAt, time.Duration(holdDateInt)*time.Hour*24)
		err = db.Model(&Itinerary{}).Where("id = ?", holdDateInfo.ItineraryID).Update("hold_at", newDate).Error
	}
	return newDate, err
}
