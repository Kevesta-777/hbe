package repository

import (
	"roomres/utils"
	"time"
)

type PayableInvoiceGroupBooking struct {
	PayableInvoiceGroupID int `json:"payableInvoiceGroupId" gorm:"column:payable_invoice_group_id"`
	PayableInvoiceID      int `json:"payableInvoiceId" gorm:"column:payable_invoice_id"`
}

type PayableInvoiceGroupBookingView struct {
	PayableInvoiceGroupBooking

	AgencyName      string         `json:"agencyName" gorm:"column:agencyname"`
	AgentName       string         `json:"agentName" gorm:"column:agentname"`
	BookingId       int            `json:"bookingId" gorm:"column:booking_id"`
	CheckIn         time.Time      `json:"checkIn" gorm:"column:check_in"`
	CheckOut        time.Time      `json:"checkOut" gorm:"column:check_out"`
	Amount          float32        `json:"amount" gorm:"column:amount"`
	PaidAt          utils.NullTime `json:"paidAt" gorm:"column:paid_at"`
	CustomerName    string         `json:"customerName" gorm:"column:customername"`
	HotelName       string         `json:"hotelName" gorm:"column:hotelname"`
	GstType         int            `json:"gstType" gorm:"column:gsttype"`
	BookingStatus   int            `gorm:"column:booking_status"`
	ItineraryCode   string         `gorm:"column:itinerary_code"`
	GuestTotalPrice float32        `gorm:"column:guest_total_price"`
}

type PayableInvoiceGroupBookingRepository struct {
	BaseRepository
}

func (m *PayableInvoiceGroupBooking) TableName() string {
	return "payable_invoice_group_booking"
}

type IPayableInvoiceGroupBookingRepository interface {
	Get(id int) *PayableInvoiceGroupBooking
	GetByGroupId(groupId int) []*PayableInvoiceGroupBookingView
	GetPositiveInvoicesByGroupId(groupId int) []*PayableInvoiceGroupBookingView
	GetNegativeInvoicesByGroupId(groupId int) []*PayableInvoiceGroupBookingView
	GetRefundInvoice(agencyId int, completedAt time.Time) []*PayableInvoiceGroupBookingView
	Save(payableInvoiceGroupBooking *PayableInvoiceGroupBooking) *PayableInvoiceGroupBooking
	// GetByBookingId(bookingId int) []*PayableInvoice
}

func (m *PayableInvoiceGroupBookingRepository) Get(id int) *PayableInvoiceGroupBooking {

	ormDb := m.GetConnection()

	var payableInvoiceGroupBooking PayableInvoiceGroupBooking

	if ormDb.First(&payableInvoiceGroupBooking, id).RecordNotFound() {
		return nil
	} else {
		return &payableInvoiceGroupBooking
	}
}

func (m *PayableInvoiceGroupBookingRepository) GetByInvoiceIdAndGroupId(payableInvoiceId int, payableInvoiceGroupId int) []*PayableInvoiceGroupBooking {

	ormDb := m.GetConnection()
	var payableInvoiceGroupBooking []*PayableInvoiceGroupBooking
	ormDb.Where("payable_invoice_id=? and payable_invoice_group_id=?", payableInvoiceId, payableInvoiceGroupId).Find(&payableInvoiceGroupBooking)
	return payableInvoiceGroupBooking

}

func (m *PayableInvoiceGroupBookingRepository) GetByGroupId(payableInvoiceGroupId int) []*PayableInvoiceGroupBookingView {

	ormDb := m.GetConnection()
	var payableInvoiceGroupBookings []*PayableInvoiceGroupBookingView
	res := ormDb.Model(&PayableInvoiceGroupBookingView{})
	res = res.Select(`bookings.guest_total_price, bookings.check_in as check_in, bookings.check_out as check_out, bookings.customer_name as customername, bookings.booking_group_code as itinerary_code, bookings.status as booking_status, bookings.gst_type as gsttype, activepropertylist."Name" as hotelname, payable_invoice_group_booking.*,agencies.name as agencyname, users.firstname || ' ' || users.lastname as agentname, payable_invoice.booking_id as booking_id, payable_invoice.amount as amount, payable_invoice.paid_at as paid_at`).
		Joins(`left join payable_invoice on payable_invoice.id = payable_invoice_group_booking.payable_invoice_id
			   left join bookings on payable_invoice.booking_id = bookings.id
               left join users on users.id = bookings.user_id
			   left join activepropertylist on activepropertylist."EANHotelID" = bookings.hotel_id
			   left join hotel on hotel.id = bookings.hotel_id
			   left join payable_invoice_group on payable_invoice_group.id = payable_invoice_group_booking.payable_invoice_group_id
			   left join agencies on agencies.id = payable_invoice_group.agency_id
			   `)
	res.Where("payable_invoice_group_id=?", payableInvoiceGroupId).Find(&payableInvoiceGroupBookings)
	return payableInvoiceGroupBookings

}

func (m *PayableInvoiceGroupBookingRepository) GetPositiveInvoicesByGroupId(payableInvoiceGroupId int) []*PayableInvoiceGroupBookingView {

	ormDb := m.GetConnection()
	var payableInvoiceGroupBookings []*PayableInvoiceGroupBookingView
	res := ormDb.Model(&PayableInvoiceGroupBookingView{})
	res = res.Select(`bookings.customer_name as customername, bookings.gst_type as gsttype, activepropertylist."Name" as hotelname, payable_invoice_group_booking.*,agencies.name as agencyname, payable_invoice.booking_id as booking_id, payable_invoice.amount as amount, payable_invoice.paid_at as paid_at`).
		Joins(`left join payable_invoice on payable_invoice.id = payable_invoice_group_booking.payable_invoice_id
			   left join bookings on payable_invoice.booking_id = bookings.id
			   left join activepropertylist on activepropertylist."EANHotelID" = bookings.hotel_id
			   left join hotel on hotel.id = bookings.hotel_id
			   left join payable_invoice_group on payable_invoice_group.id = payable_invoice_group_booking.payable_invoice_group_id
			   left join agencies on agencies.id = payable_invoice_group.agency_id
			   `)
	res.Where("payable_invoice_group_id=? and amount > 0", payableInvoiceGroupId).Find(&payableInvoiceGroupBookings)
	return payableInvoiceGroupBookings

}

func (m *PayableInvoiceGroupBookingRepository) GetNegativeInvoicesByGroupId(payableInvoiceGroupId int) []*PayableInvoiceGroupBookingView {

	ormDb := m.GetConnection()
	var payableInvoiceGroupBookings []*PayableInvoiceGroupBookingView
	res := ormDb.Model(&PayableInvoiceGroupBookingView{})
	res = res.Select(`bookings.customer_name as customername, bookings.gst_type as gsttype, activepropertylist."Name" as hotelname, payable_invoice_group_booking.*,agencies.name as agencyname, payable_invoice.booking_id as booking_id, payable_invoice.amount as amount, payable_invoice.paid_at as paid_at`).
		Joins(`left join payable_invoice on payable_invoice.id = payable_invoice_group_booking.payable_invoice_id
			   left join bookings on payable_invoice.booking_id = bookings.id
			   left join activepropertylist on activepropertylist."EANHotelID" = bookings.hotel_id
			   left join hotel on hotel.id = bookings.hotel_id
			   left join payable_invoice_group on payable_invoice_group.id = payable_invoice_group_booking.payable_invoice_group_id
			   left join agencies on agencies.id = payable_invoice_group.agency_id
			   `)
	res.Where("payable_invoice_group_id=? and amount <= 0", payableInvoiceGroupId).Find(&payableInvoiceGroupBookings)
	return payableInvoiceGroupBookings

}

func (m *PayableInvoiceGroupBookingRepository) GetRefundInvoice(agencyId int, completedAt time.Time) []*PayableInvoiceGroupBookingView {

	ormDb := m.GetConnection()
	var payableInvoiceGroupBookings []*PayableInvoiceGroupBookingView
	ormDb.Raw(`select b.id as booking_id, b.customer_name as customername, b.gst_type as gsttype, -sum(amount) as amount,  activepropertylist."Name" as hotelname, agencies.name as agencyname
	from bookings b
		join refunds r on b.id = r.booking_id
		join activepropertylist on activepropertylist."EANHotelID" = b.hotel_id
		join hotel on hotel.id = b.hotel_id
		join agencies on agencies.id = ?
	where r.completed_at >= '2021-01-31' and b.status in (10, 5, 14) and b.agency_id = ?
	group by b.id, b.gst_type, activepropertylist."Name", agencies.name
	having sum(amount) > 0`, agencyId, agencyId).Find(&payableInvoiceGroupBookings)
	return payableInvoiceGroupBookings

}

func (m *PayableInvoiceGroupBookingRepository) Save(payableInvoiceGroupBooking *PayableInvoiceGroupBooking) *PayableInvoiceGroupBooking {

	ormDb := m.GetConnection()

	currentRecord := m.GetByInvoiceIdAndGroupId(payableInvoiceGroupBooking.PayableInvoiceID, payableInvoiceGroupBooking.PayableInvoiceGroupID)

	if currentRecord == nil {
		ormDb.Create(payableInvoiceGroupBooking)
	} else {
		ormDb.Save(payableInvoiceGroupBooking)
	}

	return payableInvoiceGroupBooking
}

func NewPayableInvoiceGroupBookingRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *PayableInvoiceGroupBookingRepository {

	rep := &PayableInvoiceGroupBookingRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}
