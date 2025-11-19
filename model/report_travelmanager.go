package model

const (
	report_travelmanager_hotel_bookings string = `
SET timezone TO 'UTC';
select
	b.id as "Room-Res Booking ID",
	b.booking_group_code as "Room-Res Itinerary Code",
	a.name as "Agency",
	u.firstname || ' ' || u.lastname as "Agent",
	b.customer_name as "Customer Name",
	cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEST' as "Booking Date",
	b.Total as "Paid",
	b.check_in as "Check In or Transfer Date",
	case when b.product_type_id = 1 then 'Hotel' else 'Transfer' end as "Hotel or Transfer",
	h."Name" as "Hotel",
	h."Address1" || ', ' || h."City" || ', ' || coalesce(h."StateProvince" || ', ', '') ||
		coalesce(h."PostalCode" || ', ', '') || h."Country" as "Destination",
	cl."CountryName" as "Country",
	json_array_length(b.details::json->'rooms') as "No. Rooms",
	(select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as "No. Guests",
	json_array_length(b.details::json->'rooms') as "No. Nights",
	case when b.provider_id in (1,18) then 'Online Rate' else 'Net Rate' end as "Booking Type",
	case when b.status = 5 then 'Confirmed' when b.status = 14 then 'Cancelled with Charges' else '' end as "Booking Status"
from bookings b
	join users u on b.user_id = u.id
	join agencies a on b.agency_id = a.id
	left outer join agency_type att on a.agency_type_id = att.agency_type_id
	join providers p on b.provider_id = p.id
	join activepropertylist h on b.hotel_id = h."EANHotelID"
	left outer join countrylist cl on h."Country" = cl."CountryCode"
where b.status in (5,14) and b.profile_id = 1 and b.affiliate_profile_id = 15 and b.product_type_id = 1  /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/
order by b.id;
`

	report_travelmanager_transfer_bookings string = `
SET timezone TO 'UTC';
select
	b.id as "Room-Res Booking ID",
	b.booking_group_code as "Room-Res Itinerary Code",
	a.name as "Agency",
	u.firstname || ' ' || u.lastname as "Agent",
	b.customer_name as "Customer Name",
	cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEST' as "Booking Date",
	b.Total as "Paid",
	b.check_in as "Check In or Transfer Date",
	case when b.product_type_id = 1 then 'Hotel' else 'Transfer' end as "Hotel or Transfer",
	case when b.provider_id in (1,18) then 'Online Rate' else 'Net Rate' end as "Booking Type",
	case when b.status = 5 then 'Confirmed' when b.status = 14 then 'Cancelled with Charges' else '' end as "Booking Status"
from bookings b
	join users u on b.user_id = u.id
	join agencies a on b.agency_id = a.id
	left outer join agency_type att on a.agency_type_id = att.agency_type_id
	join providers p on b.provider_id = p.id
	join activepropertylist h on b.hotel_id = h."EANHotelID"
	left outer join countrylist cl on h."Country" = cl."CountryCode"
where b.status in (5,14) and b.profile_id = 1 and b.affiliate_profile_id = 15 and b.product_type_id = 2  /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/
order by b.id;
`

	report_travelmanager_all_bookings string = `
SET timezone TO 'UTC';
select
	b.id as "Room-Res Booking ID",
	b.booking_group_code as "Room-Res Itinerary Code",
	a.name as "Agency",
	u.firstname || ' ' || u.lastname as "Agent",
	b.customer_name as "Customer Name",
	cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEST' as "Booking Date",
	b.Total as "Paid",
	b.check_in as "Check In or Transfer Date",
	case when b.product_type_id = 1 then 'Hotel' when b.product_type_id = 3 then 'Attraction' else 'Transfer' end as "Hotel or Transfer",
	case when b.product_type_id = 1 then h."Name" else '' end as "Hotel",
	case when b.product_type_id = 1 then h."Address1" || ', ' || h."City" || ', ' || coalesce(h."StateProvince" || ', ', '') ||
		coalesce(h."PostalCode" || ', ', '') || h."Country" else '' end as "Destination",
	case when b.product_type_id = 1 then  cl."CountryName" else '' end  as "Country",
	case when b.product_type_id = 1 then cast(json_array_length(b.details::json->'rooms') as varchar(20)) else '' end as "No. Rooms",
	case when b.product_type_id = 1 then cast((select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as varchar(20)) else '' end as "No. Guests",
	case when b.product_type_id = 1 then cast(json_array_length(b.details::json->'rooms')as varchar(20)) else '' end as "No. Nights",
	case when b.provider_id in (1,18) then 'Online Rate' else 'Net Rate' end as "Booking Type",
	case when b.status = 5 then 'Confirmed' when b.status = 14 then 'Cancelled with Charges' else '' end as "Booking Status"
from bookings b
	join users u on b.user_id = u.id
	join agencies a on b.agency_id = a.id
	left outer join agency_type att on a.agency_type_id = att.agency_type_id
	join providers p on b.provider_id = p.id
	join activepropertylist h on b.hotel_id = h."EANHotelID"
	left outer join countrylist cl on h."Country" = cl."CountryCode"
where b.status in (5,14) and b.profile_id = 1 and b.affiliate_profile_id = 15 /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/
order by b.id;
`

	report_travelmanager_itineraries string = `
SET timezone TO 'UTC';
select
	b.booking_group_code as "Room-Res Itinerary Code",
	sum(b.total) as "Sum - Paid"
from bookings b
	join agencies a on b.agency_id = a.id
where b.status in (5,14)  and /*b.paid_at between '2019-07-31 14:00' and '2019-08-31 14:00' and*/ b.affiliate_profile_id = 15
group by b.booking_group_code;
`
)
