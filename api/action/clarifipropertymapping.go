package action

import (
	"fmt"

	. "roomres/api/model"
	"roomres/api/repository"

	"github.com/jinzhu/gorm"
	"github.com/labstack/echo"
)

type ClarifiPropertyMappingAction struct {
	Context                          echo.Context
	ClarifiPropertyMappingRepository *repository.ClarifiPropertyMappingRepository
}

func NewClarifiPropertyMappingAction(context echo.Context) *ClarifiPropertyMappingAction {
	return &ClarifiPropertyMappingAction{
		Context:                          context,
		ClarifiPropertyMappingRepository: repository.NewClarifiPropertyMappingRepository(context.Get("db").(*gorm.DB)),
	}
}

func (m *ClarifiPropertyMappingAction) GetMapping(providerId int, supplierId string) (clarifiPropertyMapping *ClarifiPropertyMapping, err error) {
	return m.ClarifiPropertyMappingRepository.FindMapping(providerId, supplierId)
}

func (m *ClarifiPropertyMappingAction) GetMappings(clarifiId int) (clarifiPropertyMappings []*ClarifiPropertyMapping, err error) {
	return m.ClarifiPropertyMappingRepository.FindMappings(clarifiId)
}

func (m *ClarifiPropertyMappingAction) GetClarifiPropertyMapping(id int) (*ClarifiPropertyMapping, error) {
	return m.ClarifiPropertyMappingRepository.Find(id)
}

func (m *ClarifiPropertyMappingAction) CreateClarifiPropertyMapping(clarifiPropertyMapping *ClarifiPropertyMapping) error {
	fmt.Printf("ClarifiPropertyMappingAction - %+v\n", clarifiPropertyMapping)

	return m.ClarifiPropertyMappingRepository.Create(clarifiPropertyMapping)
}

func (m *ClarifiPropertyMappingAction) UpdateClarifiPropertyMapping(clarifiPropertyMapping *ClarifiPropertyMapping) error {
	return m.ClarifiPropertyMappingRepository.Update(clarifiPropertyMapping)
}

func (m *ClarifiPropertyMappingAction) DeleteClarifiPropertyMapping(clarifiId int, providerId int) error {
	return m.ClarifiPropertyMappingRepository.Delete(clarifiId, providerId)
}

func (m *ClarifiPropertyMappingAction) DeleteClarifiPropertyMappingBySupplier(clarifiId int, providerId int, supplierId string) error {
	return m.ClarifiPropertyMappingRepository.DeleteBySupplier(clarifiId, providerId, supplierId)
}
