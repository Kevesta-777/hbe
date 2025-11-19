package repository

import (
	"log"
)

func (m *UserRepository) UpdateUserQuoteCounters() {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`
update users
set
	quotes_created_p24h = COALESCE(quotes_p24h.num_quotes, 0),
	quotes_created_ever = COALESCE(quotes_ever.num_quotes, 0),
	updated_at = now()
from users u
	left outer join
	(
		select u.id as user_id, count(iq.id) as num_quotes
		from itinerary_quota iq
			join users u on iq.user_id = u.id
		where iq.created_at > (now() - interval '1 day')
		group by u.id	
	) quotes_p24h on u.id = quotes_p24h.user_id
	left outer join
	(
		select u.id as user_id, count(iq.id) as num_quotes
		from itinerary_quota iq
			join users u on iq.user_id = u.id
		group by u.id	
	) quotes_ever on u.id = quotes_ever.user_id
where 
	users.id = u.id and
	(u.quotes_created_p24h != COALESCE(quotes_p24h.num_quotes, 0) or 
	u.quotes_created_ever != COALESCE(quotes_ever.num_quotes, 0))
`)

	if err.Error != nil {
		log.Printf("%s \n", err.Error)
		return
	}

	return
}

func (m *UserRepository) UpdateUserLoyaltyPointsEarned() {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`
update users
set
	loyalty_points_earned = c.loyalty_points_earned
from 
(

select
	u.id as user_id,
	sum(
		case
			when le.status = 1 then le.points
			else 0.0
		end
	) as loyalty_points_earned
from loyalty_earning le
	join agencies ag on le.agency_id = ag.id
	join users u on le.user_id = u.id
	left outer join bookings b on le.object_id = b.id
where le.status in (1,2) and (b.id is null or b.status = 5)
group by u.id

) c 
where users.id = c.user_id and users.loyalty_points_earned != c.loyalty_points_earned
`)

	if err.Error != nil {
		log.Printf("%s \n", err.Error)
		return
	}

	return
}

func (m *UserRepository) UpdateUserLoyaltyPointsSpent() {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`
update users
set
	loyalty_points_spent = c.loyalty_points_spent
from 
(
select
	u.id as user_id,
	sum(ut.amount*100) as loyalty_points_spent
from user_transaction ut
	join agencies ag on ut.agency_id = ag.id
	join users u on ut.user_id = u.id
	join bookings b on ut.object_id = b.id
where ut.transaction_type = 3 and ut.status = 1
group by u.id

) c 
where users.id = c.user_id and users.loyalty_points_spent != c.loyalty_points_spent
`)

	if err.Error != nil {
		log.Printf("%s \n", err.Error)
		return
	}

	return
}

func (m *UserRepository) UpdateUserBookingStats() {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`
update users
set
	total_number_of_bookings = bs.total_number_of_bookings,
	total_revenue = bs.total_revenue,
	total_profit = bs.total_profit
from
(
	select
		u.id,
		count(b.id) as total_number_of_bookings,
		coalesce(cast(sum(b.total) as numeric(12,4)), 0) as total_revenue,
		coalesce(cast(sum(b.commission_rr - b.points_earned/100.00) as numeric(12,4)), 0) as total_profit
	from users u left outer join bookings b on u.id = b.user_id and b.status = 5 and b.product_type_id = 1
	group by u.id
) bs
where users.id = bs.id and 
	(
		users.total_number_of_bookings != bs.total_number_of_bookings or
		users.total_revenue != bs.total_revenue or
		users.total_profit != bs.total_profit
	)
`)

	if err.Error != nil {
		log.Printf("%s \n", err.Error)
		return
	}

	return
}

func (m *UserRepository) UpdateUserBookingStats90Days() {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`
update users
set
	last90days_number_of_bookings = c.last90days_number_of_bookings,
	last90days_revenue = c.last90days_revenue,
	last90days_profit = c.last90days_profit
from 
(

	select 
		bookings.user_id, 
		count(bookings.id) as last90days_number_of_bookings,
		sum(bookings.total) as last90days_revenue,
		cast(sum(bookings.commission_rr - bookings.points_earned/100.00) as numeric(12,4)) as last90days_profit
	from bookings
	where bookings.status = 5 and bookings.created_at > (CURRENT_DATE - INTERVAL '90DAY')
	group by bookings.user_id

) c 
where users.id = c.user_id and (
	users.last90days_number_of_bookings != c.last90days_number_of_bookings or
	users.last90days_revenue != c.last90days_revenue or
	users.last90days_profit != c.last90days_profit
)
`)

	if err.Error != nil {
		log.Printf("%s \n", err.Error)
		return
	}

	return
}

func (m *UserRepository) UpdateUserBookingStats7Days() {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`
update users
set
	last7days_number_of_bookings = c.last7days_number_of_bookings,
	last7days_revenue = c.last7days_revenue,
	last7days_profit = c.last7days_profit
from 
(

	select 
		bookings.user_id, 
		count(bookings.id) as last7days_number_of_bookings,
		sum(bookings.total) as last7days_revenue,
		cast(sum(bookings.commission_rr - bookings.points_earned/100.00) as numeric(12,4)) as last7days_profit
	from bookings
	where bookings.status = 5 and bookings.created_at > (CURRENT_DATE - INTERVAL '7DAY')
	group by bookings.user_id

) c 
where users.id = c.user_id and (
	users.last7days_number_of_bookings != c.last7days_number_of_bookings or
	users.last7days_revenue != c.last7days_revenue or
	users.last7days_profit != c.last7days_profit
)
`)

	if err.Error != nil {
		log.Printf("%s \n", err.Error)
		return
	}

	return
}

func (m *UserRepository) UpdateUserSinceLastBooking() {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`
update users
set
	days_since_last_booking = c.days_since_last_booking
from 
(
select
	bookings.user_id,
	extract(day from (CURRENT_DATE - max(bookings.created_at))) as days_since_last_booking
from bookings 
where bookings.status = 5
group by bookings.user_id

) c 
where users.id = c.user_id and users.days_since_last_booking != c.days_since_last_booking
`)

	if err.Error != nil {
		log.Printf("%s \n", err.Error)
		return
	}

	return
}
