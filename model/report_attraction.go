package model

const (
	report_attractions string = `
select
	b.id,
	b.booking_group_code as itinerary_code,
	ag.profile_id,
	ag.id as agency_id,
	ag.name,
	u.id as agent_id,
	u.firstname,u.lastname,u.email,
	b.customer_name,
	b.check_in,
	b.paid_at,
	b.total,
	b.provider_total,
	b.commission_payout,
	b.paid_by_points,
	case when b.status = 5 then 'Confirmed' when b.status = 14 then 'Cancelled with Charges' when b.status = 12 then 'Agent Requested Cancellation' else '' end as "Booking Status",
	case when ssb.booking_id is null then '' else ssb.paid_to_supplier::varchar(20) end as "Aggregated Statement Total",
	b.points_earned as "Points Earned",
	array_to_json(array[b.activity_details::json->'activityDetail'->'name'])->>0 as "Attraction Name",
	array_to_json(array[b.activity_details::json->'activityDetail'->'countryName'])->>0 as "Destination Country",
	array_to_json(array[b.activity_details::json->'activityDetail'->'destinationName'])->>0 as "Destination Name"
from bookings b
	join agencies ag on b.agency_id = ag.id
	join users u on b.user_id = u.id
	left outer join (
		select ssb.booking_id, sum(amount_paid) as paid_to_supplier
		from supplierstatementbooking ssb
		group by ssb.booking_id
	) ssb on b.id = ssb.booking_id
where b.status in (5,12,14) and b.product_type_id = 3
`
)
