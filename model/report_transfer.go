package model

const (
	report_transfers string = `
select
	b.id,
	b.booking_group_code as itinerary_code,
	b.booking_ref,
	ag.profile_id,
	ag.id as agency_id,
	ag.name,
	u.id as agenct_id,
	u.firstname,u.lastname,u.email,
	array_to_json(array[(((bt.details::json->'bookingRequest')::json->'request')::json->'contact')::json->'firstname'])->>0 as customer_first_name,
	array_to_json(array[(((bt.details::json->'bookingRequest')::json->'request')::json->'contact')::json->'lastname'])->>0 as customer_last_name,
	b.check_in,
	b.paid_at,
	b.total,
	b.provider_total,
	b.commission_payout,
	b.paid_by_points,
	case when b.status = 5 then 'Confirmed' when b.status = 14 then 'Cancelled with Charges' when b.status = 12 then 'Agent Requested Cancellation' else '' end as "Booking Status",
	case when ssb.booking_id is null then '' else ssb.paid_to_supplier::varchar(20) end as "Aggregated Statement Total",
	b.points_earned as "Points Earned",
	apl."Country" as "Destination Country",
    apl."City" as "Destination Name"
from bookings b
	join transfer_bookings bt on b.id = bt.id
    left outer join activepropertylist apl on cast(array_to_json(array[bt.details::json->'bookingRequest'->'hotelId'])->>0 as int) = apl."EANHotelID"
	join agencies ag on b.agency_id = ag.id
	join users u on b.user_id = u.id
	left outer join (
		select ssb.booking_id, sum(amount_paid) as paid_to_supplier
		from supplierstatementbooking ssb
		group by ssb.booking_id
	) ssb on b.id = ssb.booking_id
where b.status in (5,12,14) and b.product_type_id = 2
`

	report_transfers_held string = `
select
	b.id,
	b.booking_group_code as itinerary_code,
	b.booking_ref,
	ag.profile_id,
	ag.id as agency_id,
	ag.name,
	u.id as agenct_id,
	u.firstname,u.lastname,u.email,
	array_to_json(array[(((bt.details::json->'bookingRequest')::json->'request')::json->'contact')::json->'firstname'])->>0 as customer_first_name,
	array_to_json(array[(((bt.details::json->'bookingRequest')::json->'request')::json->'contact')::json->'lastname'])->>0 as customer_last_name,
	b.check_in,
	b.paid_at,
	b.total,
	b.provider_total,
	b.commission_payout,
	b.paid_by_points,
	case when b.status = 104 then 'Held' when b.status = 5 then 'Confirmed' when b.status = 14 then 'Cancelled with Charges' when b.status = 12 then 'Agent Requested Cancellation' else '' end as "Booking Status",
	case when ssb.booking_id is null then '' else ssb.paid_to_supplier::varchar(20) end as "Aggregated Statement Total",
	b.points_earned as "Points Earned"
from bookings b
	join transfer_bookings bt on b.id = bt.id
	join agencies ag on b.agency_id = ag.id
	join users u on b.user_id = u.id
	left outer join (
		select ssb.booking_id, sum(amount_paid) as paid_to_supplier 
		from supplierstatementbooking ssb 
		group by ssb.booking_id
	) ssb on b.id = ssb.booking_id
where b.status in (104) and b.product_type_id = 2
`

	report_transfers_cancel_held string = `
select
	b.id,
	b.booking_group_code as itinerary_code,
	b.booking_ref,
	ag.profile_id,
	ag.id as agency_id,
	ag.name,
	u.id as agenct_id,
	u.firstname,u.lastname,u.email,
	array_to_json(array[(((bt.details::json->'bookingRequest')::json->'request')::json->'contact')::json->'firstname'])->>0 as customer_first_name,
	array_to_json(array[(((bt.details::json->'bookingRequest')::json->'request')::json->'contact')::json->'lastname'])->>0 as customer_last_name,
	b.check_in,
	b.paid_at,
	b.total,
	b.provider_total,
	b.commission_payout,
	b.paid_by_points,
	case when b.status = 106 then 'Cancelled Held' when b.status = 104 then 'Held' when b.status = 5 then 'Confirmed' when b.status = 14 then 'Cancelled with Charges' when b.status = 12 then 'Agent Requested Cancellation' else '' end as "Booking Status",
	case when ssb.booking_id is null then '' else ssb.paid_to_supplier::varchar(20) end as "Aggregated Statement Total",
	b.points_earned as "Points Earned"
from bookings b
	join transfer_bookings bt on b.id = bt.id
	join agencies ag on b.agency_id = ag.id
	join users u on b.user_id = u.id
	left outer join (
		select ssb.booking_id, sum(amount_paid) as paid_to_supplier 
		from supplierstatementbooking ssb 
		group by ssb.booking_id
	) ssb on b.id = ssb.booking_id
where b.status in (106) and b.product_type_id = 2
`

	report_transfers_cancel string = `
select
	b.id,
	b.booking_group_code as itinerary_code,
	b.booking_ref,
	ag.profile_id,
	ag.id as agency_id,
	ag.name,
	u.id as agenct_id,
	u.firstname,u.lastname,u.email,
	array_to_json(array[(((bt.details::json->'bookingRequest')::json->'request')::json->'contact')::json->'firstname'])->>0 as customer_first_name,
	array_to_json(array[(((bt.details::json->'bookingRequest')::json->'request')::json->'contact')::json->'lastname'])->>0 as customer_last_name,
	b.check_in,
	b.paid_at,
	b.total,
	b.provider_total,
	b.commission_payout,
	b.paid_by_points,
	case when b.status = 106 then 'Cancelled' when b.status = 106 then 'Cancelled Held' when b.status = 104 then 'Held' when b.status = 5 then 'Confirmed' when b.status = 14 then 'Cancelled with Charges' when b.status = 12 then 'Agent Requested Cancellation' else '' end as "Booking Status",
	case when ssb.booking_id is null then '' else ssb.paid_to_supplier::varchar(20) end as "Aggregated Statement Total",
	b.points_earned as "Points Earned"
from bookings b
	join transfer_bookings bt on b.id = bt.id
	join agencies ag on b.agency_id = ag.id
	join users u on b.user_id = u.id
	left outer join (
		select ssb.booking_id, sum(amount_paid) as paid_to_supplier 
		from supplierstatementbooking ssb 
		group by ssb.booking_id
	) ssb on b.id = ssb.booking_id
where b.status in (10) and b.product_type_id = 2
`
)
