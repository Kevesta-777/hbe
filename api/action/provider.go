package action

import (
	. "roomres/api/model"
	"roomres/api/repository"

	"github.com/jinzhu/gorm"
	"github.com/labstack/echo"
)

type ProviderAction struct {
	Context            echo.Context
	ProviderRepository *repository.ProviderRepository
}

func NewProviderAction(context echo.Context) *ProviderAction {
	return &ProviderAction{
		Context:            context,
		ProviderRepository: repository.NewProviderRepository(context.Get("db").(*gorm.DB)),
	}
}

func (m *ProviderAction) GetProviders(name string) (providers []*Provider, err error) {
	return m.ProviderRepository.FindProviders(name)
}

func (m *ProviderAction) GetProvider(id int) (*Provider, error) {
	return m.ProviderRepository.Find(id)
}

func (m *ProviderAction) CreateProvider(provider *Provider) error {
	return m.ProviderRepository.Create(provider)
}

func (m *ProviderAction) UpdateProvider(provider *Provider) error {
	return m.ProviderRepository.Update(provider)
}

func (m *ProviderAction) DeleteProvider(id int) error {
	return m.ProviderRepository.Delete(id)
}
