package action

import (
	. "roomres/api/model"
	"roomres/api/repository"

	"github.com/jinzhu/gorm"
	"github.com/labstack/echo"
)

type SalesReportAction struct {
	Context               echo.Context
	SalesReportRepository *repository.SalesReportRepository
}

func NewSalesReportAction(context echo.Context) *SalesReportAction {
	return &SalesReportAction{
		Context:               context,
		SalesReportRepository: repository.NewSalesReportRepository(context.Get("db").(*gorm.DB)),
	}
}

func (m *SalesReportAction) GetSalesReports(searchItem *SalesReportSearch) (salesReports []*SalesReport, totalCount int, err error) {

	salesReports, totalCount, err = m.SalesReportRepository.FindSalesReports(searchItem)
	return
}

func (m *SalesReportAction) GetHotelSalesReports(searchItem *HotelSalesReportSearch) (*HotelSalesReportResponse, error) {
	var err error
	HotelSalesReport := &HotelSalesReportResponse{}

	getHotels, err := m.SalesReportRepository.GetBookingsPerHotelList(searchItem)
	maxmin, err := m.SalesReportRepository.GetMinMaxDate(searchItem)
	hotelPerCounts, err := m.SalesReportRepository.FindHotelPeriodCounts(searchItem)
	if err == nil {
		HotelSalesReport.GetHotelLists = hotelPerCounts
		HotelSalesReport.MinMaxDate = maxmin
		HotelSalesReport.BookingsPerHotels = getHotels

		return HotelSalesReport, nil
	} else {
		return nil, err
	}
}

func (m *SalesReportAction) GetBookingsByConditions() *BookingsByConditions {

	numBookings := &BookingsByConditions{
		// month
		ConfirmAUMonthBookings:  m.SalesReportRepository.GetConfirmAUMonthBookings(),
		DeferredAUMonthBookings: m.SalesReportRepository.GetDeferredAUMonthBookings(),
		HeldAUMonthBookings:     m.SalesReportRepository.GetHeldAUMonthBookings(),

		ConfirmUSMonthBookings:  m.SalesReportRepository.GetConfirmUSMonthBookings(),
		DeferredUSMonthBookings: m.SalesReportRepository.GetDeferredUSMonthBookings(),
		HeldUSMonthBookings:     m.SalesReportRepository.GetHeldUSMonthBookings(),

		ConfirmNZMonthBookings:  m.SalesReportRepository.GetConfirmNZMonthBookings(),
		DeferredNZMonthBookings: m.SalesReportRepository.GetDeferredNZMonthBookings(),
		HeldNZMonthBookings:     m.SalesReportRepository.GetHeldNZMonthBookings(),

		ConfirmAUMonthTransfers:  m.SalesReportRepository.GetConfirmAUMonthTransfers(),
		DeferredAUMonthTransfers: m.SalesReportRepository.GetDeferredAUMonthTransfers(),
		HeldAUMonthTransfers:     m.SalesReportRepository.GetHeldAUMonthTransfers(),

		ConfirmUSMonthTransfers:  m.SalesReportRepository.GetConfirmUSMonthTransfers(),
		DeferredUSMonthTransfers: m.SalesReportRepository.GetDeferredUSMonthTransfers(),
		HeldUSMonthTransfers:     m.SalesReportRepository.GetHeldUSMonthTransfers(),

		ConfirmNZMonthTransfers:  m.SalesReportRepository.GetConfirmNZMonthTransfers(),
		DeferredNZMonthTransfers: m.SalesReportRepository.GetDeferredNZMonthTransfers(),
		HeldNZMonthTransfers:     m.SalesReportRepository.GetHeldNZMonthTransfers(),

		ConfirmAUMonthAttractions:  m.SalesReportRepository.GetConfirmAUMonthAttractions(),
		DeferredAUMonthAttractions: m.SalesReportRepository.GetDeferredAUMonthAttractions(),
		HeldAUMonthAttractions:     m.SalesReportRepository.GetHeldAUMonthAttractions(),

		ConfirmUSMonthAttractions:  m.SalesReportRepository.GetConfirmUSMonthAttractions(),
		DeferredUSMonthAttractions: m.SalesReportRepository.GetDeferredUSMonthAttractions(),
		HeldUSMonthAttractions:     m.SalesReportRepository.GetHeldUSMonthAttractions(),

		ConfirmNZMonthAttractions:  m.SalesReportRepository.GetConfirmNZMonthAttractions(),
		DeferredNZMonthAttractions: m.SalesReportRepository.GetDeferredNZMonthAttractions(),
		HeldNZMonthAttractions:     m.SalesReportRepository.GetHeldNZMonthAttractions(),

		ConfirmAUMonthCarRentals:  m.SalesReportRepository.GetConfirmAUMonthCarRentals(),
		DeferredAUMonthCarRentals: m.SalesReportRepository.GetDeferredAUMonthCarRentals(),
		HeldAUMonthCarRentals:     m.SalesReportRepository.GetHeldAUMonthCarRentals(),

		ConfirmUSMonthCarRentals:  m.SalesReportRepository.GetConfirmUSMonthCarRentals(),
		DeferredUSMonthCarRentals: m.SalesReportRepository.GetDeferredUSMonthCarRentals(),
		HeldUSMonthCarRentals:     m.SalesReportRepository.GetHeldUSMonthCarRentals(),

		ConfirmNZMonthCarRentals:  m.SalesReportRepository.GetConfirmNZMonthCarRentals(),
		DeferredNZMonthCarRentals: m.SalesReportRepository.GetDeferredNZMonthCarRentals(),
		HeldNZMonthCarRentals:     m.SalesReportRepository.GetHeldNZMonthCarRentals(),

		ConfirmAUMonthMultiTour:  m.SalesReportRepository.GetConfirmAUMonthCarRentals(),
		DeferredAUMonthMultiTour: m.SalesReportRepository.GetDeferredAUMonthCarRentals(),
		HeldAUMonthMultiTour:     m.SalesReportRepository.GetHeldAUMonthCarRentals(),

		ConfirmUSMonthMultiTour:  m.SalesReportRepository.GetConfirmUSMonthCarRentals(),
		DeferredUSMonthMultiTour: m.SalesReportRepository.GetDeferredUSMonthCarRentals(),
		HeldUSMonthMultiTour:     m.SalesReportRepository.GetHeldUSMonthCarRentals(),

		ConfirmNZMonthMultiTour:  m.SalesReportRepository.GetConfirmNZMonthCarRentals(),
		DeferredNZMonthMultiTour: m.SalesReportRepository.GetDeferredNZMonthCarRentals(),
		HeldNZMonthMultiTour:     m.SalesReportRepository.GetHeldNZMonthCarRentals(),

		// today
		ConfirmAUTodayBookings:  m.SalesReportRepository.GetConfirmAUTodayBookings(),
		DeferredAUTodayBookings: m.SalesReportRepository.GetDeferredAUTodayBookings(),
		HeldAUTodayBookings:     m.SalesReportRepository.GetHeldAUTodayBookings(),

		ConfirmUSTodayBookings:  m.SalesReportRepository.GetConfirmUSTodayBookings(),
		DeferredUSTodayBookings: m.SalesReportRepository.GetDeferredUSTodayBookings(),
		HeldUSTodayBookings:     m.SalesReportRepository.GetHeldUSTodayBookings(),

		ConfirmNZTodayBookings:  m.SalesReportRepository.GetConfirmNZTodayBookings(),
		DeferredNZTodayBookings: m.SalesReportRepository.GetDeferredNZTodayBookings(),
		HeldNZTodayBookings:     m.SalesReportRepository.GetHeldNZTodayBookings(),

		ConfirmAUTodayTransfers:  m.SalesReportRepository.GetConfirmAUTodayTransfers(),
		DeferredAUTodayTransfers: m.SalesReportRepository.GetDeferredAUTodayTransfers(),
		HeldAUTodayTransfers:     m.SalesReportRepository.GetHeldAUTodayTransfers(),

		ConfirmUSTodayTransfers:  m.SalesReportRepository.GetConfirmUSTodayTransfers(),
		DeferredUSTodayTransfers: m.SalesReportRepository.GetDeferredUSTodayTransfers(),
		HeldUSTodayTransfers:     m.SalesReportRepository.GetHeldUSTodayTransfers(),

		ConfirmNZTodayTransfers:  m.SalesReportRepository.GetConfirmNZTodayTransfers(),
		DeferredNZTodayTransfers: m.SalesReportRepository.GetDeferredNZTodayTransfers(),
		HeldNZTodayTransfers:     m.SalesReportRepository.GetHeldNZTodayTransfers(),

		ConfirmAUTodayAttractions:  m.SalesReportRepository.GetConfirmAUTodayAttractions(),
		DeferredAUTodayAttractions: m.SalesReportRepository.GetDeferredAUTodayAttractions(),
		HeldAUTodayAttractions:     m.SalesReportRepository.GetHeldAUTodayAttractions(),

		ConfirmUSTodayAttractions:  m.SalesReportRepository.GetConfirmUSTodayAttractions(),
		DeferredUSTodayAttractions: m.SalesReportRepository.GetDeferredUSTodayAttractions(),
		HeldUSTodayAttractions:     m.SalesReportRepository.GetHeldUSTodayAttractions(),

		ConfirmNZTodayAttractions:  m.SalesReportRepository.GetConfirmNZTodayAttractions(),
		DeferredNZTodayAttractions: m.SalesReportRepository.GetDeferredNZTodayAttractions(),
		HeldNZTodayAttractions:     m.SalesReportRepository.GetHeldNZTodayAttractions(),

		ConfirmAUTodayCarRentals:  m.SalesReportRepository.GetConfirmAUTodayCarRentals(),
		DeferredAUTodayCarRentals: m.SalesReportRepository.GetDeferredAUTodayCarRentals(),
		HeldAUTodayCarRentals:     m.SalesReportRepository.GetHeldAUTodayCarRentals(),

		ConfirmUSTodayCarRentals:  m.SalesReportRepository.GetConfirmUSTodayCarRentals(),
		DeferredUSTodayCarRentals: m.SalesReportRepository.GetDeferredUSTodayCarRentals(),
		HeldUSTodayCarRentals:     m.SalesReportRepository.GetHeldUSTodayCarRentals(),

		ConfirmNZTodayCarRentals:  m.SalesReportRepository.GetConfirmNZTodayCarRentals(),
		DeferredNZTodayCarRentals: m.SalesReportRepository.GetDeferredNZTodayCarRentals(),
		HeldNZTodayCarRentals:     m.SalesReportRepository.GetHeldNZTodayCarRentals(),
	}
	numBookings.ConfirmAUMonthTotal = numBookings.ConfirmAUMonthBookings + numBookings.ConfirmAUMonthTransfers + numBookings.ConfirmAUMonthAttractions + numBookings.ConfirmAUMonthCarRentals
	numBookings.DeferredAUMonthTotal = numBookings.DeferredAUMonthBookings + numBookings.DeferredAUMonthTransfers + numBookings.DeferredAUMonthAttractions + numBookings.DeferredAUMonthCarRentals
	numBookings.HeldAUMonthTotal = numBookings.HeldAUMonthBookings + numBookings.HeldAUMonthTransfers + numBookings.HeldAUMonthAttractions + numBookings.HeldAUMonthCarRentals

	numBookings.ConfirmUSMonthTotal = numBookings.ConfirmUSMonthBookings + numBookings.ConfirmUSMonthTransfers + numBookings.ConfirmUSMonthAttractions + numBookings.ConfirmUSMonthCarRentals
	numBookings.DeferredUSMonthTotal = numBookings.DeferredUSMonthBookings + numBookings.DeferredUSMonthTransfers + numBookings.DeferredUSMonthAttractions + numBookings.DeferredUSMonthCarRentals
	numBookings.HeldUSMonthTotal = numBookings.HeldUSMonthBookings + numBookings.HeldUSMonthTransfers + numBookings.HeldUSMonthAttractions + numBookings.HeldUSMonthCarRentals

	numBookings.ConfirmNZMonthTotal = numBookings.ConfirmNZMonthBookings + numBookings.ConfirmNZMonthTransfers + numBookings.ConfirmNZMonthAttractions + numBookings.ConfirmNZMonthCarRentals
	numBookings.DeferredNZMonthTotal = numBookings.DeferredNZMonthBookings + numBookings.DeferredNZMonthTransfers + numBookings.DeferredNZMonthAttractions + numBookings.DeferredNZMonthCarRentals
	numBookings.HeldNZMonthTotal = numBookings.HeldNZMonthBookings + numBookings.HeldNZMonthTransfers + numBookings.HeldNZMonthAttractions + numBookings.HeldNZMonthCarRentals

	numBookings.ConfirmAUTodayTotal = numBookings.ConfirmAUTodayBookings + numBookings.ConfirmAUTodayTransfers + numBookings.ConfirmAUTodayAttractions + numBookings.ConfirmAUTodayCarRentals
	numBookings.DeferredAUTodayTotal = numBookings.DeferredAUTodayBookings + numBookings.DeferredAUTodayTransfers + numBookings.DeferredAUTodayAttractions + numBookings.DeferredAUTodayCarRentals
	numBookings.HeldAUTodayTotal = numBookings.HeldAUTodayBookings + numBookings.HeldAUTodayTransfers + numBookings.HeldAUTodayAttractions + numBookings.HeldAUTodayCarRentals

	numBookings.ConfirmUSTodayTotal = numBookings.ConfirmUSTodayBookings + numBookings.ConfirmUSTodayTransfers + numBookings.ConfirmUSTodayAttractions + numBookings.ConfirmUSTodayCarRentals
	numBookings.DeferredUSTodayTotal = numBookings.DeferredUSTodayBookings + numBookings.DeferredUSTodayTransfers + numBookings.DeferredUSTodayAttractions + numBookings.DeferredUSTodayCarRentals
	numBookings.HeldUSTodayTotal = numBookings.HeldUSTodayBookings + numBookings.HeldUSTodayTransfers + numBookings.HeldUSTodayAttractions + numBookings.HeldUSTodayCarRentals

	numBookings.ConfirmNZTodayTotal = numBookings.ConfirmNZTodayBookings + numBookings.ConfirmNZTodayTransfers + numBookings.ConfirmNZTodayAttractions + numBookings.ConfirmNZTodayCarRentals
	numBookings.DeferredNZTodayTotal = numBookings.DeferredNZTodayBookings + numBookings.DeferredNZTodayTransfers + numBookings.DeferredNZTodayAttractions + numBookings.DeferredNZTodayCarRentals
	numBookings.HeldNZTodayTotal = numBookings.HeldNZTodayBookings + numBookings.HeldNZTodayTransfers + numBookings.HeldNZTodayAttractions + numBookings.HeldNZTodayCarRentals

	return numBookings
}

func (m *SalesReportAction) GetDailySalesReport() *DailySalesReport {

	numBookings := &DailySalesReport{
		// today
		ConfirmAUTodayBookings:  m.SalesReportRepository.GetConfirmAUTodayBookings(),
		DeferredAUTodayBookings: m.SalesReportRepository.GetDeferredAUTodayBookings(),
		HeldAUTodayBookings:     m.SalesReportRepository.GetHeldAUTodayBookings(),

		ConfirmUSTodayBookings:  m.SalesReportRepository.GetConfirmUSTodayBookings(),
		DeferredUSTodayBookings: m.SalesReportRepository.GetDeferredUSTodayBookings(),
		HeldUSTodayBookings:     m.SalesReportRepository.GetHeldUSTodayBookings(),

		ConfirmNZTodayBookings:  m.SalesReportRepository.GetConfirmNZTodayBookings(),
		DeferredNZTodayBookings: m.SalesReportRepository.GetDeferredNZTodayBookings(),
		HeldNZTodayBookings:     m.SalesReportRepository.GetHeldNZTodayBookings(),

		ConfirmAUTodayTransfers:  m.SalesReportRepository.GetConfirmAUTodayTransfers(),
		DeferredAUTodayTransfers: m.SalesReportRepository.GetDeferredAUTodayTransfers(),
		HeldAUTodayTransfers:     m.SalesReportRepository.GetHeldAUTodayTransfers(),

		ConfirmUSTodayTransfers:  m.SalesReportRepository.GetConfirmUSTodayTransfers(),
		DeferredUSTodayTransfers: m.SalesReportRepository.GetDeferredUSTodayTransfers(),
		HeldUSTodayTransfers:     m.SalesReportRepository.GetHeldUSTodayTransfers(),

		ConfirmNZTodayTransfers:  m.SalesReportRepository.GetConfirmNZTodayTransfers(),
		DeferredNZTodayTransfers: m.SalesReportRepository.GetDeferredNZTodayTransfers(),
		HeldNZTodayTransfers:     m.SalesReportRepository.GetHeldNZTodayTransfers(),

		ConfirmAUTodayAttractions:  m.SalesReportRepository.GetConfirmAUTodayAttractions(),
		DeferredAUTodayAttractions: m.SalesReportRepository.GetDeferredAUTodayAttractions(),
		HeldAUTodayAttractions:     m.SalesReportRepository.GetHeldAUTodayAttractions(),

		ConfirmUSTodayAttractions:  m.SalesReportRepository.GetConfirmUSTodayAttractions(),
		DeferredUSTodayAttractions: m.SalesReportRepository.GetDeferredUSTodayAttractions(),
		HeldUSTodayAttractions:     m.SalesReportRepository.GetHeldUSTodayAttractions(),

		ConfirmNZTodayAttractions:  m.SalesReportRepository.GetConfirmNZTodayAttractions(),
		DeferredNZTodayAttractions: m.SalesReportRepository.GetDeferredNZTodayAttractions(),
		HeldNZTodayAttractions:     m.SalesReportRepository.GetHeldNZTodayAttractions(),

		ConfirmAUTodayCarRentals:  m.SalesReportRepository.GetConfirmAUTodayCarRentals(),
		DeferredAUTodayCarRentals: m.SalesReportRepository.GetDeferredAUTodayCarRentals(),
		HeldAUTodayCarRentals:     m.SalesReportRepository.GetHeldAUTodayCarRentals(),

		ConfirmUSTodayCarRentals:  m.SalesReportRepository.GetConfirmUSTodayCarRentals(),
		DeferredUSTodayCarRentals: m.SalesReportRepository.GetDeferredUSTodayCarRentals(),
		HeldUSTodayCarRentals:     m.SalesReportRepository.GetHeldUSTodayCarRentals(),

		ConfirmNZTodayCarRentals:  m.SalesReportRepository.GetConfirmNZTodayCarRentals(),
		DeferredNZTodayCarRentals: m.SalesReportRepository.GetDeferredNZTodayCarRentals(),
		HeldNZTodayCarRentals:     m.SalesReportRepository.GetHeldNZTodayCarRentals(),

		ConfirmAUTodayMultiTour:  m.SalesReportRepository.GetConfirmedAUTodayMultiDayTour(),
		DeferredAUTodayMultiTour: m.SalesReportRepository.GetDeferredAUTodayMultiDayTour(),
		HeldAUTodayMultiTour:     m.SalesReportRepository.GetHeldAUTodayMultiDayTour(),

		ConfirmUSTodayMultiTour:  m.SalesReportRepository.GetConfirmedUSTodayMultiDayTour(),
		DeferredUSTodayMultiTour: m.SalesReportRepository.GetDeferredUSTodayMultiDayTour(),
		HeldUSTodayMultiTour:     m.SalesReportRepository.GetHeldUSTodayMultiDayTour(),

		ConfirmNZTodayMultiTour:  m.SalesReportRepository.GetConfirmedNZTodayMultiDayTour(),
		DeferredNZTodayMultiTour: m.SalesReportRepository.GetDeferredNZTodayMultiDayTour(),
		HeldNZTodayMultiTour:     m.SalesReportRepository.GetHeldNZTodayMultiDayTour(),
	}

	numBookings.ConfirmAUTodayTotal = numBookings.ConfirmAUTodayBookings + numBookings.ConfirmAUTodayTransfers + numBookings.ConfirmAUTodayAttractions + numBookings.ConfirmAUTodayCarRentals + numBookings.ConfirmAUTodayMultiTour
	numBookings.DeferredAUTodayTotal = numBookings.DeferredAUTodayBookings + numBookings.DeferredAUTodayTransfers + numBookings.DeferredAUTodayAttractions + numBookings.DeferredAUTodayCarRentals + numBookings.DeferredAUTodayMultiTour
	numBookings.HeldAUTodayTotal = numBookings.HeldAUTodayBookings + numBookings.HeldAUTodayTransfers + numBookings.HeldAUTodayAttractions + numBookings.HeldAUTodayCarRentals + numBookings.HeldAUTodayMultiTour

	numBookings.ConfirmUSTodayTotal = numBookings.ConfirmUSTodayBookings + numBookings.ConfirmUSTodayTransfers + numBookings.ConfirmUSTodayAttractions + numBookings.ConfirmUSTodayCarRentals + numBookings.ConfirmUSTodayMultiTour
	numBookings.DeferredUSTodayTotal = numBookings.DeferredUSTodayBookings + numBookings.DeferredUSTodayTransfers + numBookings.DeferredUSTodayAttractions + numBookings.DeferredUSTodayCarRentals + numBookings.DeferredUSTodayMultiTour
	numBookings.HeldUSTodayTotal = numBookings.HeldUSTodayBookings + numBookings.HeldUSTodayTransfers + numBookings.HeldUSTodayAttractions + numBookings.HeldUSTodayCarRentals + numBookings.HeldUSTodayMultiTour

	numBookings.ConfirmNZTodayTotal = numBookings.ConfirmNZTodayBookings + numBookings.ConfirmNZTodayTransfers + numBookings.ConfirmNZTodayAttractions + numBookings.ConfirmNZTodayCarRentals
	numBookings.DeferredNZTodayTotal = numBookings.DeferredNZTodayBookings + numBookings.DeferredNZTodayTransfers + numBookings.DeferredNZTodayAttractions + numBookings.DeferredNZTodayCarRentals
	numBookings.HeldNZTodayTotal = numBookings.HeldNZTodayBookings + numBookings.HeldNZTodayTransfers + numBookings.HeldNZTodayAttractions + numBookings.HeldNZTodayCarRentals

	return numBookings
}
