package model

const (

	report_agent_requested_cancellation_itineraries string = `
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
	array_to_json(array[b.details::json->'notes'])->>0 as "Notes",
	array_to_json(array[b.details::json->'cancelPolicies'])->>0 as "Cancel Policy",
	i.cancellation_deadline,
    case when bsi.booking_id is null then '' else cast(bsi.supplier_total as varchar(30)) end "Supplier Total",
    case when bsi.booking_id is null then '' else bsi.supplier_status end "Supplier Status"     
from bookings b
	join users u on b.user_id = u.id
	join agencies a on b.agency_id = a.id
	left outer join agency_type att on a.agency_type_id = att.agency_type_id
	join providers p on b.provider_id = p.id
	join activepropertylist h on b.hotel_id = h."EANHotelID"
	left outer join countrylist cl on h."Country" = cl."CountryCode"
	join itinerary i on b.itinerary_id = i.id
    left outer join bookingsupplierinfo bsi on b.id = bsi.booking_id
where b.status in (12) and b.product_type_id = 1  /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/
and i.cancellation_deadline > now()
order by b.id;
`

	report_agent_requested_cancellation_non_itineraries string = `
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
	array_to_json(array[b.details::json->'notes'])->>0 as "Notes",
	array_to_json(array[b.details::json->'cancelPolicies'])->>0 as "Cancel Policy",
    case when bsi.booking_id is null then '' else cast(bsi.supplier_total as varchar(30)) end "Supplier Total",
    case when bsi.booking_id is null then '' else bsi.supplier_status end "Supplier Status"     
from bookings b
	join users u on b.user_id = u.id
	join agencies a on b.agency_id = a.id
	left outer join agency_type att on a.agency_type_id = att.agency_type_id
	join providers p on b.provider_id = p.id
	join activepropertylist h on b.hotel_id = h."EANHotelID"
	left outer join countrylist cl on h."Country" = cl."CountryCode"
	left outer join itinerary i on b.itinerary_id = i.id
    left outer join bookingsupplierinfo bsi on b.id = bsi.booking_id
where b.status in (12) and b.product_type_id = 1  /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/
and i.id is null and not lower(array_to_json(array[b.details::json->'cancelPolicies'])->>0) like '%non-refundable%'
and not array_to_json(array[b.details::json->'cancelPolicies'])->>0 like '%2019%'
and not array_to_json(array[b.details::json->'cancelPolicies'])->>0 like '%2018%'
and not array_to_json(array[b.details::json->'cancelPolicies'])->>0 like '%2017%'
and not array_to_json(array[b.details::json->'cancelPolicies'])->>0 like '%2020-01%'
and not array_to_json(array[b.details::json->'cancelPolicies'])->>0 like '%01/2020%'
and not array_to_json(array[b.details::json->'cancelPolicies'])->>0 like '%02/2020%'
and not array_to_json(array[b.details::json->'cancelPolicies'])->>0 like '%2020-02%'
and array_to_json(array[b.details::json->'cancelPolicies'])->>0 != ''
order by b.id;
`
)
