package action

import (
	. "roomres/api/model"
	"roomres/api/repository"

	"github.com/jinzhu/gorm"
	"github.com/labstack/echo"
)

type AffiliateAction struct {
	Context             echo.Context
	AffiliateRepository *repository.AffiliateRepository
}

func NewAffiliateAction(context echo.Context) *AffiliateAction {
	return &AffiliateAction{
		Context:             context,
		AffiliateRepository: repository.NewAffiliateRepository(context.Get("db").(*gorm.DB)),
	}
}

func (m *AffiliateAction) GetAffiliates() (affiliates []*Affiliate, totalCount int, err error) {

	affiliates, totalCount, err = m.AffiliateRepository.FindAffiliates()
	return
}
