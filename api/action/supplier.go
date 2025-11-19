package action

import (
	. "roomres/api/model"
	"roomres/api/repository"

	"github.com/jinzhu/gorm"
	"github.com/labstack/echo"
)

type SupplierAction struct {
	Context            echo.Context
	SupplierRepository *repository.SupplierRepository
}

func NewSupplierAction(context echo.Context) *SupplierAction {
	return &SupplierAction{
		Context:            context,
		SupplierRepository: repository.NewSupplierRepository(context.Get("db").(*gorm.DB)),
	}
}

func (m *SupplierAction) GetSuppliers() (suppliers []*Supplier, totalCount int, err error) {

	suppliers, totalCount, err = m.SupplierRepository.FindSuppliers()
	return
}
