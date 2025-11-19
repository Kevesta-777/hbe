package repository

import (
	"fmt"
	"roomres/utils"
	"time"
)

const (
	UserStats_BookingSum = `
         select b.user_id,
                sum(case when b.product_type_id = 1 then 1 else 0 end) as last30days_hotelbookings,
                sum(case when b.product_type_id = 2 then 1 else 0 end) as last30days_transferbookings,
                sum(case when b.product_type_id = 3 then 1 else 0 end) as last30days_attractionbookings,
                sum(case when b.product_type_id = 4 then 1 else 0 end) as last30days_carrentalbookings,
				sum(case when b.product_type_id = 5 then 1 else 0 end) as last30days_mdtbookings,

                sum(case when b.product_type_id = 1 then b.total else 0 end) as last30days_hotel_ttv,
                sum(case when b.product_type_id = 2 then b.total else 0 end) as last30days_transfer_ttv,
                sum(case when b.product_type_id = 3 then b.total else 0 end) as last30days_attraction_ttv,
                sum(case when b.product_type_id = 4 then b.total else 0 end) as last30days_carhire_ttv,
				sum(case when b.product_type_id = 5 then b.total else 0 end) as last30days_mdt_ttv,

                sum(case when b.product_type_id = 1 then (b.commission_rr - b.points_earned*0.01) else 0 end) as last30days_hotel_profit,
                sum(case when b.product_type_id = 2 then (b.commission_rr - b.points_earned*0.01) else 0 end) as last30days_transfer_profit,
                sum(case when b.product_type_id = 3 then (b.commission_rr - b.points_earned*0.01) else 0 end) as last30days_attraction_profit,
                sum(case when b.product_type_id = 4 then (b.commission_rr - b.points_earned*0.01) else 0 end) as last30days_carhire_profit,
				sum(case when b.product_type_id = 5 then (b.commission_rr - b.points_earned*0.01) else 0 end) as last30days_mdt_profit

         from bookings b
         where b.status in (5, 14)
           and b.paid_at > ?
         group by b.user_id
	`
	UserStats_BookingInsert = `
		insert into users_stats(
		                        user_id, 
		                        last30days_hotelbookings, 
		                        last30days_transferbookings, 
		                        last30days_attractionbookings, 
		                        last30days_carrentalbookings,
		                        last30days_mdtbookings,
		                        
								last30days_hotel_ttv,
								last30days_transfer_ttv,
								last30days_attraction_ttv,
								last30days_carhire_ttv,
								last30days_mdt_ttv,			
		                        
								last30days_hotel_profit,
								last30days_transfer_profit,
								last30days_attraction_profit,
								last30days_carhire_profit,
								last30days_mdt_profit,
		                        		                        
		                        updated_at, bookings_updated_at)
		select 
		    a.user_id, 
		    a.last30days_hotelbookings, 
		    a.last30days_transferbookings, 
		    a.last30days_attractionbookings, 
		    a.last30days_carrentalbookings, 
		    a.last30days_mdtbookings,
		    
			a.last30days_hotel_ttv,
			a.last30days_transfer_ttv,
			a.last30days_attraction_ttv,
			a.last30days_carhire_ttv,
			a.last30days_mdt_ttv,
			
			a.last30days_hotel_profit,
			a.last30days_transfer_profit,
			a.last30days_attraction_profit,
			a.last30days_carhire_profit,
			a.last30days_mdt_profit,
		    
		    now(), now()
		from (<<BOOKING_SUM>>) a
			left outer join users_stats u_s on a.user_id = u_s.user_id
		where u_s.user_id is null
	`

	UserStats_BookingUpdate = `
		update users_stats
		set
			last30days_hotelbookings = a.last30days_hotelbookings,
			last30days_transferbookings = a.last30days_transferbookings,
			last30days_attractionbookings = a.last30days_attractionbookings,
			last30days_carrentalbookings = a.last30days_carrentalbookings,
			last30days_mdtbookings = a.last30days_mdtbookings,
			
			last30days_hotel_ttv  = a.last30days_hotel_ttv,
			last30days_transfer_ttv  = a.last30days_transfer_ttv,
			last30days_attraction_ttv  = a.last30days_attraction_ttv,
			last30days_carhire_ttv  = a.last30days_carhire_ttv,
			last30days_mdt_ttv  = a.last30days_mdt_ttv,
			
			last30days_hotel_profit = a.last30days_hotel_profit,
			last30days_transfer_profit = a.last30days_transfer_profit,
			last30days_attraction_profit = a.last30days_attraction_profit,
			last30days_carhire_profit = a.last30days_carhire_profit,
			last30days_mdt_profit = a.last30days_mdt_profit,
						
			bookings_updated_at = now()
		from users_stats u_s
			join
			(<<BOOKING_SUM>>) a on u_s.user_id = a.user_id
		where users_stats.user_id = u_s.user_id
	`

	UserStats_BookingTotalInsert = `
		insert into users_stats(
		                        user_id, 
		                        total_hotel_bookings, 
		                        total_transfer_bookings, 
		                        total_attraction_bookings, 
		                        total_carhire_bookings,
		                        total_mdt_bookings,
		                        		                        		                        
		                        updated_at, bookings_updated_at)
		select 
		    a.user_id, 
		    a.last30days_hotelbookings, 
		    a.last30days_transferbookings, 
		    a.last30days_attractionbookings, 
		    a.last30days_carrentalbookings, 
		    a.last30days_mdtbookings,
		    		    
		    now(), now()
		from (<<BOOKING_SUM>>) a
			left outer join users_stats u_s on a.user_id = u_s.user_id
		where u_s.user_id is null
	`

	UserStats_BookingTotalUpdate = `
		update users_stats
		set
			total_hotel_bookings = a.last30days_hotelbookings,
			total_transfer_bookings = a.last30days_transferbookings,
			total_attraction_bookings = a.last30days_attractionbookings,
			total_carhire_bookings = a.last30days_carrentalbookings,
			total_mdt_bookings = a.last30days_mdtbookings
			
		from users_stats u_s
			join
			(<<BOOKING_SUM>>) a on u_s.user_id = a.user_id
		where users_stats.user_id = u_s.user_id
	`

	UserStats_QuoteSum = `
        select
            i_q.user_id,
            count(*) as last30days_quotes
        from itinerary_quota i_q
        where created_at > ? and i_q.user_id = i_q.shared_user_id
        group by i_q.user_id
	`

	UserStats_QuoteInsert = `
		insert into users_stats(user_id, last30days_quotes, updated_at, quotes_updated_at)
		select a.user_id, a.last30days_quotes, now(), now()
		from (<<QUOTE_SUM>>) a
			left outer join users_stats u_s on a.user_id = u_s.user_id
		where u_s.user_id is null
	`

	UserStats_QuoteUpdate = `
		update users_stats
		set
			last30days_quotes = a.last30days_quotes,
			quotes_updated_at = now()
		from users_stats u_s
			join
			(<<QUOTE_SUM>>) a on u_s.user_id = a.user_id
		where users_stats.user_id = u_s.user_id
	`
)

var (
	UserStats_BookingInsertSql = utils.MultiReplace(UserStats_BookingInsert, "<<BOOKING_SUM>>", UserStats_BookingSum)
	UserStats_BookingUpdateSql = utils.MultiReplace(UserStats_BookingUpdate, "<<BOOKING_SUM>>", UserStats_BookingSum)

	UserStats_BookingTotalInsertSql = utils.MultiReplace(UserStats_BookingTotalInsert, "<<BOOKING_SUM>>", UserStats_BookingSum)
	UserStats_BookingTotalUpdateSql = utils.MultiReplace(UserStats_BookingTotalUpdate, "<<BOOKING_SUM>>", UserStats_BookingSum)

	UserStats_QuoteInsertSql = utils.MultiReplace(UserStats_QuoteInsert, "<<QUOTE_SUM>>", UserStats_QuoteSum)
	UserStats_QuoteUpdateSql = utils.MultiReplace(UserStats_QuoteUpdate, "<<QUOTE_SUM>>", UserStats_QuoteSum)
)

func (m *UserStatsRepository) UpdateBookings(currentDate time.Time) error {

	currentDate = currentDate.AddDate(0, 0, -30)

	ormDb := m.GetConnection()

	errDb := ormDb.Exec(UserStats_BookingInsertSql, currentDate)
	if errDb.Error != nil {
		fmt.Println("func (m *UserStatsRepository) UpdateBookings UserStats_BookingInsertSql", errDb.Error)
	}

	errDb = ormDb.Exec(UserStats_BookingUpdateSql, currentDate)
	if errDb.Error != nil {
		fmt.Println("func (m *UserStatsRepository) UpdateBookings UserStats_BookingUpdateSql", errDb.Error)
	}

	errDb = ormDb.Exec(UserStats_BookingTotalInsertSql, utils.ConvertISOStringToDateYYYMMDD("2017-01-01"))
	if errDb.Error != nil {
		fmt.Println("func (m *UserStatsRepository) UpdateBookingsTotal UserStats_BookingTotalInsertSql", errDb.Error)
	}

	errDb = ormDb.Exec(UserStats_BookingTotalUpdateSql, utils.ConvertISOStringToDateYYYMMDD("2017-01-01"))
	if errDb.Error != nil {
		fmt.Println("func (m *UserStatsRepository) UpdateBookingsTotal UserStats_BookingTotalUpdateSql", errDb.Error)
	}

	errDb = ormDb.Exec(UserStats_QuoteInsertSql, currentDate)
	if errDb.Error != nil {
		fmt.Println("func (m *UserStatsRepository) UpdateBookings UserStats_QuoteInsertSql", errDb.Error)
	}

	errDb = ormDb.Exec(UserStats_QuoteUpdateSql, currentDate)
	if errDb.Error != nil {
		fmt.Println("func (m *UserStatsRepository) UpdateBookings UserStats_QuoteUpdateSql", errDb.Error)
	}

	return errDb.Error

}

func (m *UserStatsRepository) ResetBookings(resetDate time.Time) error {

	ormDb := m.GetConnection()

	errDb := ormDb.Exec(`
		update users_stats
		set
			last30days_hotelbookings = 0,
			last30days_transferbookings = 0,
			last30days_attractionbookings = 0,
			last30days_carrentalbookings = 0,
			last30days_mdtbookings = 0,
			
			last30days_hotel_ttv = 0.0,
			last30days_transfer_ttv = 0.0,
			last30days_attraction_ttv = 0.0,
			last30days_carhire_ttv = 0.0,
			last30days_mdt_ttv = 0.0,
			
			last30days_hotel_profit = 0.0,
			last30days_transfer_profit = 0.0,
			last30days_attraction_profit = 0.0,
			last30days_carhire_profit = 0.0,
			last30days_mdt_profit = 0.0,
			
			bookings_updated_at = now()
		where bookings_updated_at < now() - 20 * interval '1 minute' 
		`)

	return errDb.Error
}

func (m *UserStatsRepository) ResetQuotes(resetDate time.Time) error {

	ormDb := m.GetConnection()

	errDb := ormDb.Exec(`
		update users_stats
		set
			last30days_quotes = 0,
			quotes_updated_at = now()
		where quotes_updated_at < now() - 20 * interval '1 minute'
		`)

	return errDb.Error
}
