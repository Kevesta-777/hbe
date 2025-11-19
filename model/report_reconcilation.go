package model

const (
	report_reconcilation_fitruums string = `
SET timezone TO 'UTC';

select
    b.id as "Room-Res ID",
    case
        when b.provider_id = 14 then 'FitRuums'
        when b.provider_id = 9 then 'DOTW'
        when b.provider_id = 25 then 'DOTW Promo'
    end as "Supplier",
    b.booking_ref as "Supplier Booking ID",
    pf.currency_code as "Booking Currency",
    b.provider_total as "Supplier Cost",
    h."Name" as "Hotel",
    h."Address1" || ', ' || h."City" || ', ' || coalesce(h."StateProvince" || ', ', '') ||   coalesce(h."PostalCode" || ', ', '') || h."Country" as "Destination",
    cl."CountryName" as "Country",
    replace(b.room_type, '"', '') as "Room Type",
    json_array_length(coalesce(b.details::json->>'rooms', '[]')::json) as "No. Rooms",
    (select sum(json_array_length(coalesce(value::json->>'guests', '[]')::json)) from json_array_elements(coalesce(b.details::json->>'rooms', '[]')::json)) as "No. Guests",
    b.check_in as "Check In",
    date_part('day', b.check_out - b.check_in) as "No. Nights",
    b.check_out as "Check-out",
    case
        when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'
        else 'No'
    end as "Breakfast",
    cast(cast(b.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as "Booking Date",
    b.updated_at as "Last Modified",
    case
        when b.status in (5,104,14,109, 111, 12) then 'Confirmed'
        when b.status in (106,10) then 'Cancelled'
    end as "Status (with WebBeds)"
from bookings b
	join profile pf on b.profile_id = pf.id
	join activepropertylist h on b.hotel_id = h."EANHotelID"
	left outer join countrylist cl on h."Country" = cl."CountryCode"
	join itinerary i on i.id = b.itinerary_id 
where
    (
        (b.status in (5, 14, 12) and COALESCE(b.paid_at, b.created_at) >= NOW() - INTERVAL '2 days') or
        (b.status in (104, 109, 111) and COALESCE(i.hold_at, b.created_at) >= NOW() - INTERVAL '2 days') or
        (b.status in (10, 106) and COALESCE(b.cancelled_at, b.created_at) >= NOW() - INTERVAL '2 days')
    )
    and b.provider_id in (14, 9, 25)
    and b.status in (5, 104, 14, 109, 111, 12, 106, 10)
    and b.booking_ref != ''
order by b.created_at desc
`
)
