package action

import (
	rep "roomres/repository"

	"github.com/jinzhu/gorm"
	"github.com/labstack/echo"
	. "roomres/api/model"
	"roomres/api/repository"
)

type SupplierBookingAction struct {
	Context                   echo.Context
	SupplierBookingRepository *repository.SupplierBookingRepository
}

func NewSupplierBookingAction(context echo.Context) *SupplierBookingAction {
	return &SupplierBookingAction{
		Context:                   context,
		SupplierBookingRepository: repository.NewSupplierBookingRepository(context.Get("db").(*gorm.DB)),
	}
}

func (m *SupplierBookingAction) GetMatchesWithBooking(searchItem *SupplierBookingSearch) (bookings []*SupplierBooking, totalCount int, err error) {

	bookings, totalCount, err = m.SupplierBookingRepository.FindMatchesWithBooking(searchItem)
	return
}

func (m *SupplierBookingAction) GetMatchWithBooking(id int) (*SupplierBooking, error) {

	return m.SupplierBookingRepository.Find(id)
}

func (m *SupplierBookingAction) UpdateMatchWithBooking(booking *rep.SupplierBooking) error {

	return m.SupplierBookingRepository.UpdateBookingId(booking)
}
