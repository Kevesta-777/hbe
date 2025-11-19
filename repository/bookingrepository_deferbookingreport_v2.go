package repository

import (
	"roomres/utils"
	"time"
)

type DeferBookingReportV2 struct {
	BookingId            int            `gorm:"column:id"`
	BookingRef           string         `gorm:"column:booking_ref"`
	BookingPayByDate     utils.NullTime `gorm:"column:booking_pay_by_date"`
	ProviderName         string         `gorm:"column:provider_name"`
	AgencyName           string         `gorm:"column:agency_name"`
	AgentName            string         `gorm:"column:agent_name"`
	UserName             string         `gorm:"column:username"`
	Total                float32        `gorm:"column:total"`
	DeferDays            int            `gorm:"column:defer_days"`
	CancellationDeadline *time.Time     `gorm:"column:cancellation_deadline"`
	ProfileId            int            `gorm:"column:profile_id"`
}

func (m *BookingRepository) GetDeferBookingsV2() []*DeferBookingReportV2 {

	ormDb := m.GetConnection()

	var bookings []*DeferBookingReportV2

	ormDb.Raw(`
	select bookings.id, providers.name as provider_name, bookings.booking_ref, bookings.pay_by_date as booking_pay_by_date, agencies.name as agency_name, users.firstname || ' ' || users.lastname as agent_name, users.username, bookings.total,
		agencies.defer_days, itinerary.cancellation_deadline, bookings.profile_id
	from bookings, agencies, itinerary, providers, users
	where bookings.status=109 and bookings.itinerary_id = itinerary.id and 
	bookings.agency_id = agencies.id and bookings.provider_id = providers.id and bookings.user_id = users.id
	and   (itinerary.cancellation_deadline is null or (itinerary.cancellation_deadline - agencies.defer_days * INTERVAL '1 day') < (CURRENT_DATE - INTERVAL '1 day'))
	and bookings.pay_by_date IS NOT NULL
	order by id
    	`).Find(&bookings)

	return bookings
}
