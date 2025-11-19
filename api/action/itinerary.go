package action

import (
	"time"

	"github.com/jinzhu/gorm"
	"github.com/labstack/echo"
	. "roomres/api/model"
	"roomres/api/repository"
)

type ItineraryAction struct {
	Context             echo.Context
	ItineraryRepository *repository.ItineraryRepository
}

func NewItineraryAction(context echo.Context) *ItineraryAction {
	return &ItineraryAction{
		Context:             context,
		ItineraryRepository: repository.NewItineraryRepository(context.Get("db").(*gorm.DB)),
	}
}

func (m *ItineraryAction) UpdateHoldDate(holdDateInfo *HoldDateInfo) (time.Time, error) {
	return m.ItineraryRepository.UpdateHoldDate(holdDateInfo)
}
