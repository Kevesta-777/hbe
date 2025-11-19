package action

import (
	"roomres/api/repository"

	"github.com/jinzhu/gorm"
	"github.com/labstack/echo"
	. "roomres/api/model"
)

type StripeReportAction struct {
	Context                             echo.Context
	PaymentTransactionBookingRepository *repository.PaymentTransactionBookingRepository
}

func NewStripeReportAction(context echo.Context) *StripeReportAction {
	return &StripeReportAction{
		Context:                             context,
		PaymentTransactionBookingRepository: repository.NewPaymentTransactionBookingRepository(context.Get("db").(*gorm.DB)),
	}
}

func (m *StripeReportAction) GetMatches(searchItem *StripeReportSearch) (bookings []*StripeReport, totalCount int, err error) {

	bookings, totalCount, err = m.PaymentTransactionBookingRepository.GetMatches(searchItem)
	return
}

func (m *StripeReportAction) GetRROnly(searchItem *StripeReportSearch) (bookings []*StripeReport, totalCount int, err error) {

	bookings, totalCount, err = m.PaymentTransactionBookingRepository.GetRROnly(searchItem)
	return
}

func (m *StripeReportAction) GetStripeOnly(searchItem *StripeReportSearch) (bookings []*StripeReport, totalCount int, err error) {

	bookings, totalCount, err = m.PaymentTransactionBookingRepository.GetStripeOnly(searchItem)
	return
}
