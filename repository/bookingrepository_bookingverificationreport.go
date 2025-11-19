package repository

import (
	"database/sql"
	"time"
)

type BookingVerificationReport struct {
	UnicaId            sql.NullInt64  `gorm:"column:UnicaId"`
	BookingReferenceId string         `gorm:"column:BookingReferenceId"`
	BookingClientName  string         `gorm:"column:BookingClientName"`
	ProviderName       string         `gorm:"column:ProviderName"`
	ProviderHotelId    sql.NullString `gorm:"column:ProviderHotelId"`
	CheckInDate        string         `gorm:"column:CheckInDate"`
	CheckOutDate       string         `gorm:"column:CheckOutDate"`
}

const (
	BookingVerificationReportSql_old string = `
select
	hpm_provider.mapping_id as "UnicaId",
	b.booking_ref as "BookingReferenceId",
	case
		when b.profile_id = 1 then 'Room-Res AU'
		when b.profile_id = 2 then 'Room-Res US'
		when b.profile_id = 3 then 'Room-Res NZ'
		when b.profile_id = 4 then 'Room-Res IN'
		else ''
	end as "BookingClientName",
	p.mapping_provider_name as "ProviderName",
	hpm_provider.provider_hotel_id as "ProviderHotelId",
	to_char(b.check_in, 'DDMMYYYY') as "CheckInDate",
	to_char(b.check_out, 'DDMMYYYY') as "CheckOutDate"
from bookings b
	join providers p on b.provider_id = p.id
	left outer join hotelprovidermapping hpm_ean on b.hotel_id = cast(hpm_ean.provider_hotel_id as int) and hpm_ean.provider_id = 1
	left outer join hotelprovidermapping hpm_provider on hpm_ean.mapping_id = hpm_provider.mapping_id and hpm_provider.provider_id = b.provider_id
where b.created_at > ? and b.check_in > ? and b.status in (5, 104, 109) and not hpm_provider.mapping_id is null
`

	BookingVerificationReportSql string = `
select
	b.unica_mapping_id as "UnicaId",
	b.booking_ref as "BookingReferenceId",
	case
		when b.profile_id = 1 then 'Room-Res AU'
		when b.profile_id = 2 then 'Room-Res US'
		else ''
	end as "BookingClientName",
	p.mapping_provider_name as "ProviderName",
	b.provider_hotel_id as "ProviderHotelId",
	to_char(b.check_in, 'DDMMYYYY') as "CheckInDate",
	to_char(b.check_out, 'DDMMYYYY') as "CheckOutDate"
from bookings b
	join providers p on b.provider_id = p.id
where b.created_at > ? and b.check_in > ? and b.status in (5, 104, 109) and not b.provider_hotel_id is null and not b.unica_mapping_id is null
`
)

func (m *BookingRepository) ListBookingVerificationReport(createdAtFrom, checkInFrom time.Time) []*BookingVerificationReport {

	ormDb := m.GetConnection()

	var items []*BookingVerificationReport

	ormDb.Raw(BookingVerificationReportSql, createdAtFrom, checkInFrom).Find(&items)

	return items
}
