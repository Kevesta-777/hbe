package model

import "roomres/utils"

const (
	report_zoho_bookings_base string = `
SET timezone TO 'UTC';
select
    b.id as "ID",
    b.agency_id as "agency id",
    a.name as "Agency",
    b.user_id as "AgentId",
    u.firstname || ' ' || u.lastname as "Agent",
    /*b.booking_ref as "booking reference",*/  
    /*case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as itinerary_builder_code,*/  
    p.name as "Supplier",  
    /*b.customer_name as "guest",*/ 
    h."Name" as "Hotel",
    h."Address1" || ', ' || h."City" || ', ' || coalesce(h."StateProvince" || ', ', '') ||   coalesce(h."PostalCode" || ', ', '') || h."Country" as "Destination",
    cl."CountryName" as "Country",
    replace(b.room_type, '"', '') as "Room Type",
    json_array_length(b.details::json->'rooms') as "No. Rooms", 
    (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as "No. Guests",
    b.check_in as "Check In",
    date_part('day', b.check_out - b.check_in) as "No. Nights",
    array_to_json(array[b.details::json->'freeCancellation'])->>0 as "Free Cancel",
    b.Total as "Paid",
    case
        when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'
        else 'No'
    end as "Breakfast",
    cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as "Booking Date",
    to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as "bookingday",
    b.status as "Status",
    b.provider_total as "Our Cost (AUD)",
    b.Total as "RR Revenue (AUD)",
    b.commission as "Total Commission (EAN)",
    b.commission_payout as "Agent Commission",
    case
        when b.provider_id in (1, 5, 18, 19) then b.commission_rr 
        else 0
    end as "RR Commission",
    (b.commission_rr - b.points_earned*0.01) as "RR Profit (AUD)",
    b.payment_type as "Payment Method",
    array_to_json(array[a.settings::json->'referral'])->>0 as "Acquisition Source",
    cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as "Agency Acquisition Date",
    att.agency_type as "Agency Categorisation",
    case 
        when i_iq.itinerary_id is null then 'N'
        else 'Y'
    end as "Quote Created"
from bookings b
    join users u on b.user_id = u.id
    join agencies a on b.agency_id = a.id
    left outer join agency_type att on a.agency_type_id = att.agency_type_id
    join providers p on b.provider_id = p.id
    join activepropertylist h on b.hotel_id = h."EANHotelID"
    left outer join countrylist cl on h."Country" = cl."CountryCode"
    left outer join (
        select 
            distinct object_id 
        from objecthistory 
        where object_type_id = 1 and field_id =1 and value in ('5', '14')
    ) oh on b.id = oh.object_id
    left outer join (
        select i.id as itinerary_id, max(iq.id)
        from itinerary i
            join itinerary_quota iq on i.id = iq.itinerary_id
        group by i.id
    ) i_iq on b.itinerary_id = i_iq.itinerary_id
where 
    b.status in (5,10,14) and 
    not b.paid_at is null and 
    b.profile_id = <<profile_id>> and 
    b.product_type_id = 1 and 
    (
        (b.status in (5,14) and b.paid_at > (now() - interval '31 day')) or 
        (b.status = 10 and b.cancelled_at > (now() - interval '31 day') and 
        not oh.object_id is null)
    )   
    /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/ 
order by 
    (
        case 
            when b.status = 10 then b.cancelled_at 
            else b.paid_at end
    ) desc
<<limit>>;
`

	report_zoho_booking_all_base string = `
SET timezone TO 'UTC';
select
    b.id as "ID",
    b.agency_id as "agency id",
    a.name as "Agency",
    b.user_id as "AgentId",
    u.firstname || ' ' || u.lastname as "Agent",
    /*b.booking_ref as "booking reference",*/
    /*case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as itinerary_builder_code,*/
    p.name as "Supplier",
    /*b.customer_name as "guest",*/
    h."Name" as "Hotel",
    h."Address1" || ', ' || h."City" || ', ' || coalesce(h."StateProvince" || ', ', '') ||   coalesce(h."PostalCode" || ', ', '') || h."Country" as "Destination",
    cl."CountryName" as "Country",
    replace(b.room_type, '"', '') as "Room Type",
    json_array_length(b.details::json->'rooms') as "No. Rooms",
    (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as "No. Guests",
    b.check_in as "Check In",
    date_part('day', b.check_out - b.check_in) as "No. Nights",
    array_to_json(array[b.details::json->'freeCancellation'])->>0 as "Free Cancel",
    b.Total as "Paid",
    case
        when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'
        else 'No'
    end as "Breakfast",
    cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as "Booking Date",
    to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as "bookingday",
    b.status as "Status",
    b.provider_total as "Our Cost (AUD)",
    b.Total as "RR Revenue (AUD)",
    b.commission as "Total Commission (EAN)",
    b.commission_payout as "Agent Commission",
    case
        when b.provider_id in (1, 5, 18, 19) then b.commission_rr
        else 0
    end as "RR Commission",
    (b.commission_rr - b.points_earned*0.01) as "RR Profit (AUD)",
    b.payment_type as "Payment Method",
    array_to_json(array[a.settings::json->'referral'])->>0 as "Acquisition Source",
    cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as "Agency Acquisition Date",
    att.agency_type as "Agency Categorisation",
    case 
        when i_iq.itinerary_id is null then 'N'
        else 'Y'
    end as "Quote Created"
from bookings b
    join users u on b.user_id = u.id
    join agencies a on b.agency_id = a.id
    left outer join agency_type att on a.agency_type_id = att.agency_type_id
    join providers p on b.provider_id = p.id
    join activepropertylist h on b.hotel_id = h."EANHotelID"
    left outer join countrylist cl on h."Country" = cl."CountryCode"
    left outer join (
        select 
            distinct object_id 
        from objecthistory 
        where object_type_id = 1 and field_id =1 and value in ('5', '14')
    ) oh on b.id = oh.object_id
    left outer join (
        select i.id as itinerary_id, max(iq.id)
        from itinerary i
            join itinerary_quota iq on i.id = iq.itinerary_id
        group by i.id
    ) i_iq on b.itinerary_id = i_iq.itinerary_id    
where 
    b.status in (5, 10, 14) and 
    not b.paid_at is null and 
    b.profile_id = <<profile_id>> and 
    b.product_type_id = 1 and 
    (
        b.status in (5,14) or 
        (b.status = 10 and not oh.object_id is null)
    ) 
        /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/
order by b.id;
`

	report_zoho_booking_test_base_inefficient_no_use string = `
SET timezone TO 'UTC';
select
    b.id as "ID",
    b.agency_id as "agency id",
    a.name as "Agency",
    b.user_id as "AgentId",
    u.firstname || ' ' || u.lastname as "Agent",
    /*b.booking_ref as "booking reference",*/
    /*case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as itinerary_builder_code,*/
    p.name as "Supplier",
    /*b.customer_name as "guest",*/
    h."Name" as "Hotel",
    h."StarRating" as "Star Rating",
    h."Address1" || ', ' || h."City" || ', ' || coalesce(h."StateProvince" || ', ', '') ||   coalesce(h."PostalCode" || ', ', '') || h."Country" as "Destination",
    cl."CountryName" as "Country",
    h."StateProvince" as "State",
    h."City" as "City",
    hotel_location."RegionName" as "Neighbourhood",
    replace(b.room_type, '"', '') as "Room Type",
    json_array_length(b.details::json->'rooms') as "No. Rooms",
    (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as "No. Guests",
    b.check_in as "Check In",
    date_part('day', b.check_out - b.check_in) as "No. Nights",
    array_to_json(array[b.details::json->'freeCancellation'])->>0 as "Free Cancel",
    b.Total as "Paid",
    case
        when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'
        else 'No'
    end as "Breakfast",
    cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as "Booking Date",
    to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as "bookingday",
    b.status as "Status",
    b.provider_total as "Our Cost (AUD)",
    b.Total as "RR Revenue (AUD)",
    b.commission as "Total Commission (EAN)",
    b.commission_payout as "Agent Commission",
    case
        when b.provider_id in (1, 5, 18, 19) then b.commission_rr
        else 0
    end as "RR Commission",
    (b.commission_rr - b.points_earned*0.01) as "RR Profit (AUD)",
    b.payment_type as "Payment Method",
    array_to_json(array[a.settings::json->'referral'])->>0 as "Acquisition Source",
    cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as "Agency Acquisition Date",
    att.agency_type as "Agency Categorisation",
    case
        when i_iq.itinerary_id is null then 'N'
        else 'Y'
    end as "Quote Created"
from bookings b
    join users u on b.user_id = u.id
    join agencies a on b.agency_id = a.id
    left outer join agency_type att on a.agency_type_id = att.agency_type_id
    join providers p on b.provider_id = p.id
    join activepropertylist h on b.hotel_id = h."EANHotelID"
    left outer join countrylist cl on h."Country" = cl."CountryCode"
    left outer join (
        select
            distinct object_id
        from objecthistory
        where object_type_id = 1 and field_id =1 and value in ('5', '14')
    ) oh on b.id = oh.object_id
    left outer join (
        select i.id as itinerary_id, max(iq.id)
        from itinerary i
            join itinerary_quota iq on i.id = iq.itinerary_id
        group by i.id
    ) i_iq on b.itinerary_id = i_iq.itinerary_id
    left outer join
    (
	select hotel_region."EANHotelID", rrl1."RegionName"
	from ParentRegionList rrl1
		join
		(
			select min(rrl."RegionID") as region_id, rhm."EANHotelID"
			from ParentRegionList rrl
				join RegionEANHotelIDMapping rhm on rrl."RegionID" = rhm."RegionID"
			where rrl."RegionType" = 'Neighborhood'
			group by rhm."EANHotelID"
		) as hotel_region on rrl1."RegionID" = hotel_region.region_id
    ) hotel_location on h."EANHotelID" = hotel_location."EANHotelID"
where
    b.status in (5,10,14) and
    not b.paid_at is null and
    b.profile_id = <<profile_id>> and
    b.product_type_id = 1 and
    (
        (b.status in (5,14) and (b.paid_at > (now() - interval '31 day') <<days_limit>>)) or
        (b.status = 10 and (b.cancelled_at > (now() - interval '31 day') <<days_limit>>) and
        not oh.object_id is null)
    )
    /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/
order by
    (
        case
            when b.status = 10 then b.cancelled_at
            else b.paid_at end
    ) desc
<<limit>>;
`

	report_zoho_booking_test_base string = `
SET timezone TO 'UTC';
select
    b.id as "ID",
    b.agency_id as "agency id",
    a.name as "Agency",
    b.user_id as "AgentId",
    u.firstname || ' ' || u.lastname as "Agent",
    /*b.booking_ref as "booking reference",*/
    /*case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as itinerary_builder_code,*/
    p.name as "Supplier",
    /*b.customer_name as "guest",*/
    h."Name" as "Hotel",
    h."StarRating" as "Star Rating",
    h."Address1" || ', ' || h."City" || ', ' || coalesce(h."StateProvince" || ', ', '') ||   coalesce(h."PostalCode" || ', ', '') || h."Country" as "Destination",
    cl."CountryName" as "Country",
    h."StateProvince" as "State",
    h."City" as "City",
    h.region_name as "Neighbourhood",
    replace(b.room_type, '"', '') as "Room Type",
    json_array_length(b.details::json->'rooms') as "No. Rooms",
    (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as "No. Guests",
    b.check_in as "Check In",
    date_part('day', b.check_out - b.check_in) as "No. Nights",
    array_to_json(array[b.details::json->'freeCancellation'])->>0 as "Free Cancel",
    b.Total as "Paid",
    case
        when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'
        else 'No'
    end as "Breakfast",
    cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as "Booking Date",
    to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as "bookingday",
    b.status as "Status",
    b.provider_total as "Our Cost (AUD)",
    b.Total as "RR Revenue (AUD)",
    b.commission as "Total Commission (EAN)",
    b.commission_payout as "Agent Commission",
    case
        when b.provider_id in (1, 5, 18, 19) then b.commission_rr
        else 0
    end as "RR Commission",
    (b.commission_rr - b.points_earned*0.01) as "RR Profit (AUD)",
    b.payment_type as "Payment Method",
    a.referral as "Acquisition Source",
    cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as "Agency Acquisition Date",
    att.agency_type as "Agency Categorisation",
    case
        when i_iq.itinerary_id is null then 'N'
        else 'Y'
    end as "Quote Created",
    b.updated_at as "Last Modified Date"
from bookings b
    join users u on b.user_id = u.id
    join (
        select
            a.id,
            a.name,
            a.agency_type_id,
            a.created_at,
            array_to_json(array[a.settings::json->'referral'])->>0 as referral
        from agencies a
        order by a.id
    ) a on b.agency_id = a.id
    left outer join agency_type att on a.agency_type_id = att.agency_type_id
    join providers p on b.provider_id = p.id
    join activepropertylist h on b.hotel_id = h."EANHotelID"
    left outer join countrylist cl on h."Country" = cl."CountryCode"
    left outer join (
        select
            distinct object_id
        from objecthistory
        where object_type_id = 1 and field_id =1 and value in ('5', '14')
    ) oh on b.id = oh.object_id
    left outer join (
        select i.id as itinerary_id, max(iq.id)
        from itinerary i
            join itinerary_quota iq on i.id = iq.itinerary_id
        group by i.id
    ) i_iq on b.itinerary_id = i_iq.itinerary_id
where
    b.status in (5,10,14) and
    not b.paid_at is null and
    b.profile_id = <<profile_id>> and
    b.product_type_id = 1 and
    (
        (b.status in (5,14) and (b.paid_at > (now() - interval '31 day') <<days_limit>> )) or
        (b.status = 10 and (b.cancelled_at > (now() - interval '31 day') <<days_limit>> ) and
        not oh.object_id is null)
    )
    /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/
order by
    (
        case
            when b.status = 10 then b.cancelled_at
            else b.paid_at end
    ) desc
<<limit>>;
`
	report_zoho_booking_all_product_test_base string = `
SET timezone TO 'UTC';
select
    b.id as "ID",
    b.agency_id as "agency id",
    a.name as "Agency",
    b.user_id as "AgentId",
    u.firstname || ' ' || u.lastname as "Agent",
    /*b.booking_ref as "booking reference",*/
    /*case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as itinerary_builder_code,*/
    p.name as "Supplier",
    /*b.customer_name as "guest",*/
    case
    	when b.product_type_id = 1 then h."Name" 
    	when b.product_type_id = 2 then tb.details::json->'bookingRequest'->'request'->'transfers'->0->'fromdetails'->>'name'::text
    	when b.product_type_id = 3 then b.activity_details ::json->'activityDetail'->>'name'::text
    	when b.product_type_id = 4 then b.activity_details ::json->'rateDetail'->'LocationDetails'->0->>'Name'::text
    	else h."Name" 
    end as "Hotel",
    case
    	when b.product_type_id = 1 then h."StarRating" 
    	else 0 
    end as "Star Rating",
    case
    	when b.product_type_id = 1 then h."Address1" || ', ' || h."City" || ', ' || coalesce(h."StateProvince" || ', ', '') ||   coalesce(h."PostalCode" || ', ', '') || h."Country"
    	else ''
    end as "Destination",    
    case
    	when b.product_type_id = 1 then cl."CountryName"
    	else ''
    end as "Country",    
    case
    	when b.product_type_id = 1 then h."StateProvince"
    	else ''
    end as "State",    
    case
    	when b.product_type_id = 1 then h."City"
    	else ''
    end as "City",    
    '' as "Neighbourhood",
    case
    	when b.product_type_id = 1 then replace(b.room_type, '"', '')
    	else ''
    end as "Room Type",  
    case
    	when b.product_type_id = 1 and b.details::json->>'rooms' is not null then json_array_length(b.details::json->'rooms')
    	else 0
    end as "No.Rooms",
    case
    	when b.product_type_id = 1 and b.details::json->>'rooms' is not null then (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms'))
    	when b.product_type_id = 2 then (select sum((value::json->>'noadults')::numeric + (value::json->>'nochildren')::numeric + (value::json->>'noinfants')::numeric) from json_array_elements(tb.details::json->'bookingRequest'->'request'->'transfers'))
    	when b.product_type_id = 3 then json_array_length(b.activity_details ::json->'bookingRequest'->'paxes')
    	when b.product_type_id = 4 then 0
    	else 0
    end as "No. Guests",
    b.check_in as "Check In",
    date_part('day', b.check_out - b.check_in) as "No. Nights",
    case
    	when b.product_type_id = 1 then array_to_json(array[b.details::json->'freeCancellation'])->>0
    	when b.product_type_id = 2 then concat('FREE Cancellation till ', to_char(tb.pickup_oneway - INTERVAL '4 day', 'mm/dd/yyyy hh24:mi'))
    	when b.product_type_id = 3 then b.activity_details ::json->>'cancellationPolicyText'::text
    	when b.product_type_id = 4 then b.activity_details ::json->>'cancellationPolicyText'::text
    	else h."Name" 
    end as "Free Cancel",
    b.Total as "Paid",
    case
        when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'
        else 'No'
    end as "Breakfast",
    cast(cast(COALESCE(b.paid_at, i.hold_at, b.created_at) as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as "Booking Date",
    to_char(cast(cast(COALESCE(b.paid_at, i.hold_at, b.created_at) as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as "bookingday",
    b.status as "Status",
    b.provider_total as "Our Cost (AUD)",
    b.Total as "RR Revenue (AUD)",
    b.commission as "Total Commission (EAN)",
    b.commission_payout as "Agent Commission",
    case
        when b.provider_id in (1, 5, 18, 19) then b.commission_rr
        else 0
    end as "RR Commission",
    (b.commission_rr - b.points_earned*0.01) as "RR Profit (AUD)",
    b.payment_type as "Payment Method",
    a.referral as "Acquisition Source",
    cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as "Agency Acquisition Date",
    att.agency_type as "Agency Categorisation",
    case
        when i_iq.itinerary_id is null then 'N'
        else 'Y'
    end as "Quote Created",
    b.updated_at as "Last Modified Date"
from bookings b
    join users u on b.user_id = u.id
	left outer join itinerary i on b.itinerary_id = i.id
    join (
        select
            a.id,
            a.name,
            a.agency_type_id,
            a.created_at,
            array_to_json(array[a.settings::json->'referral'])->>0 as referral
        from agencies a
        order by a.id
    ) a on b.agency_id = a.id
    left outer join agency_type att on a.agency_type_id = att.agency_type_id
    join providers p on b.provider_id = p.id
    join activepropertylist h on b.hotel_id = h."EANHotelID"
    left outer join countrylist cl on h."Country" = cl."CountryCode"
    left outer join transfer_bookings tb on b.id = tb.id
    left outer join (
        select
            distinct object_id
        from objecthistory
        where object_type_id = 1 and field_id =1 and value in ('5', '14')
    ) oh on b.id = oh.object_id
    left outer join (
        select i.id as itinerary_id, max(iq.id)
        from itinerary i
            join itinerary_quota iq on i.id = iq.itinerary_id
        group by i.id
    ) i_iq on b.itinerary_id = i_iq.itinerary_id
where
    b.status in (5,10,14,104,106,109) and
    b.profile_id = <<profile_id>>
order by b.id desc
<<limit>>;
`

	report_zoho_booking_transfers_test = `
SET timezone TO 'UTC';
select
    b.id as "ID",
    b.agency_id as "agency id",
    a.name as "Agency",
    b.user_id as "AgentId",
    u.firstname || ' ' || u.lastname as "Agent",
    /*b.booking_ref as "booking reference",*/
    /*case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as itinerary_builder_code,*/
    p.name as "Supplier",
    /*b.customer_name as "guest",*/
    h."Name" as "Hotel",
    h."Address1" || ', ' || h."City" || ', ' || coalesce(h."StateProvince" || ', ', '') ||   coalesce(h."PostalCode" || ', ', '') || h."Country" as "Destination",
    cl."CountryName" as "Country",
    replace(b.room_type, '"', '') as "Room Type",
    0 as "No. Rooms",
    (select sum((value::json->>'noadults')::numeric + (value::json->>'nochildren')::numeric + (value::json->>'noinfants')::numeric) from json_array_elements(tb.details::json->'bookingRequest'->'request'->'transfers')) as "No. Guests",
    b.check_in as "Check In",
    date_part('day', b.check_out - b.check_in) as "No. Nights",
    concat('FREE Cancellation till ', to_char(tb.pickup_oneway - INTERVAL '4 day', 'mm/dd/yyyy hh24:mi')) as "Free Cancel",
    b.Total as "Paid",
    '' as "Breakfast",
    cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as "Booking Date",
    to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as "bookingday",
    b.status as "Status",
    b.provider_total as "Our Cost (AUD)",
    b.Total as "RR Revenue (AUD)",
    b.commission as "Total Commission (EAN)",
    b.commission_payout as "Agent Commission",
    case
        when b.provider_id in (1, 5, 18, 19) then b.commission_rr
        else 0
    end as "RR Commission",
    (b.commission_rr - b.points_earned*0.01) as "RR Profit (AUD)",
    b.payment_type as "Payment Method",
    array_to_json(array[a.settings::json->'referral'])->>0 as "Acquisition Source",
    cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as "Agency Acquisition Date",
    att.agency_type as "Agency Categorisation",
    case 
        when i_iq.itinerary_id is null then 'N'
        else 'Y'
    end as "Quote Created",
    concat(tb.details::json->'bookingRequest'->'request'->'contact'->>'firstname', ' ', tb.details::json->'bookingRequest'->'request'->'contact'->>'lastname') as "Passenger Name",
	tb.details::json->'bookingRequest'->'request'->'contact'->>'email'::text as "Passenger Email",
	tb.details::json->'bookingRequest'->'request'->'transfers'->0->'fromdetails'->>'name'::text as "From Location",
	tb.details::json->'bookingRequest'->'request'->'transfers'->0->'todetails'->>'name'::text as "To Location",
	to_char(to_timestamp(tb.details::json->'bookingRequest'->'request'->'transfers'->0->'fromdetails'->'flight'->>'arrivaldatetime'::text, 'yyyy-mm-ddThh24:mi:ss'), 'mm/dd/yyyy hh24:mi') as "Flight Arrival Date",
	tb.details::json->'bookingRequest'->'request'->'transfers'->0->'fromdetails'->'flight'->>'flightnumber'::text as "Flight Number(Arrival)",
	tb.details::json->'bookingRequest'->'request'->'transfers'->0->'fromdetails'->'flight'->>'originairport'::text as "Original Airport",
	to_char(to_timestamp(tb.details::json->'bookingRequest'->'request'->'transfers'->0->'todetails'->'flight'->>'departuredatetime'::text, 'yyyy-mm-ddThh24:mi:ss'), 'mm/dd/yyyy hh24:mi') as "Flight Departure Date",
	tb.details::json->'bookingRequest'->'request'->'transfers'->0->'todetails'->'flight'->>'flightnumber'::text as "Flight Number(Departure)",
	tb.details::json->'bookingRequest'->'request'->'transfers'->0->'todetails'->'flight'->>'destinationairport'::text as "Departure Airport"
from bookings b
    join users u on b.user_id = u.id
    join agencies a on b.agency_id = a.id
    join transfer_bookings tb on b.id = tb.id
    left outer join agency_type att on a.agency_type_id = att.agency_type_id
    join providers p on b.provider_id = p.id
    join activepropertylist h on b.hotel_id = h."EANHotelID"
    left outer join countrylist cl on h."Country" = cl."CountryCode"
    left outer join (
        select 
            distinct object_id 
        from objecthistory 
        where object_type_id = 1 and field_id =1 and value in ('5', '14')
    ) oh on b.id = oh.object_id
    left outer join (
        select i.id as itinerary_id, max(iq.id)
        from itinerary i
            join itinerary_quota iq on i.id = iq.itinerary_id
        group by i.id
    ) i_iq on b.itinerary_id = i_iq.itinerary_id    
where 
    b.status in (5, 10, 14) and 
    not b.paid_at is null and 
    b.profile_id = <<profile_id>> and 
    b.product_type_id = 2 and 
    (
        b.status in (5,14) or 
        (b.status = 10 and not oh.object_id is null)
    ) 
        /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/
order by b.id`

	report_zoho_booking_attraction_test = `
SET timezone TO 'UTC';
select
    b.id as "ID",
    b.agency_id as "agency id",
    a.name as "Agency",
    b.user_id as "AgentId",
    u.firstname || ' ' || u.lastname as "Agent",
    /*b.booking_ref as "booking reference",*/
    /*case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as itinerary_builder_code,*/
    p.name as "Supplier",
    /*b.customer_name as "guest",*/
    h."Name" as "Hotel",
    h."Address1" || ', ' || h."City" || ', ' || coalesce(h."StateProvince" || ', ', '') ||   coalesce(h."PostalCode" || ', ', '') || h."Country" as "Destination",
    cl."CountryName" as "Country",
    '' as "Room Type",
    0 as "No. Rooms",
    json_array_length(b.activity_details ::json->'bookingRequest'->'paxes') as "No. Guests",
    b.check_in as "Check In",
    0 as "No. Nights",
    b.activity_details ::json->>'cancellationPolicyText'::text as "Free Cancel",
    b.Total as "Paid",
    '' as "Breakfast",
    cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as "Booking Date",
    to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as "bookingday",
    b.status as "Status",
    b.provider_total as "Our Cost (AUD)",
    b.Total as "RR Revenue (AUD)",
    b.commission as "Total Commission (EAN)",
    b.commission_payout as "Agent Commission",
    case
        when b.provider_id in (1, 5, 18, 19) then b.commission_rr
        else 0
    end as "RR Commission",
    (b.commission_rr - b.points_earned*0.01) as "RR Profit (AUD)",
    b.payment_type as "Payment Method",
    array_to_json(array[a.settings::json->'referral'])->>0 as "Acquisition Source",
    cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as "Agency Acquisition Date",
    att.agency_type as "Agency Categorisation",
    case 
        when i_iq.itinerary_id is null then 'N'
        else 'Y'
    end as "Quote Created",
    b.activity_details ::json->'activityDetail'->>'name'::text as "Activity Name",
    concat(b.activity_details ::json->'activityDetail'->'modalities'->0->>'durationValue'::text, ' ', b.activity_details ::json->'activityDetail'->'modalities'->0->>'durationMetric'::text) as "Duration"
from bookings b
    join users u on b.user_id = u.id
    join agencies a on b.agency_id = a.id
    left outer join agency_type att on a.agency_type_id = att.agency_type_id
    join providers p on b.provider_id = p.id
    join activepropertylist h on b.hotel_id = h."EANHotelID"
    left outer join countrylist cl on h."Country" = cl."CountryCode"
    left outer join (
        select 
            distinct object_id 
        from objecthistory 
        where object_type_id = 1 and field_id =1 and value in ('5', '14')
    ) oh on b.id = oh.object_id
    left outer join (
        select i.id as itinerary_id, max(iq.id)
        from itinerary i
            join itinerary_quota iq on i.id = iq.itinerary_id
        group by i.id
    ) i_iq on b.itinerary_id = i_iq.itinerary_id    
where 
    b.status in (5, 10, 14) and 
    not b.paid_at is null and 
    b.profile_id = 1 and 
    b.product_type_id = 3 and 
    (
        b.status in (5,14) or 
        (b.status = 10 and not oh.object_id is null)
    ) 
        /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/
order by b.id`

	report_zoho_booking_carrental_test = `
SET timezone TO 'UTC';
select
    b.id as "ID",
    b.agency_id as "agency id",
    a.name as "Agency",
    b.user_id as "AgentId",
    u.firstname || ' ' || u.lastname as "Agent",
    /*b.booking_ref as "booking reference",*/
    /*case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as itinerary_builder_code,*/
    p.name as "Supplier",
    /*b.customer_name as "guest",*/
    h."Name" as "Hotel",
    h."Address1" || ', ' || h."City" || ', ' || coalesce(h."StateProvince" || ', ', '') ||   coalesce(h."PostalCode" || ', ', '') || h."Country" as "Destination",
    cl."CountryName" as "Country",
    '' as "Room Type",
    0 as "No. Rooms",
    0 as "No. Guests",
    b.check_in as "Check In",
    0 as "No. Nights",
    b.activity_details ::json->>'cancellationPolicyText'::text as "Free Cancel",
    b.Total as "Paid",
    '' as "Breakfast",
    cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as "Booking Date",
    to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as "bookingday",
    b.status as "Status",
    b.provider_total as "Our Cost (AUD)",
    b.Total as "RR Revenue (AUD)",
    b.commission as "Total Commission (EAN)",
    b.commission_payout as "Agent Commission",
    case
        when b.provider_id in (1, 5, 18, 19) then b.commission_rr
        else 0
    end as "RR Commission",
    (b.commission_rr - b.points_earned*0.01) as "RR Profit (AUD)",
    b.payment_type as "Payment Method",
    array_to_json(array[a.settings::json->'referral'])->>0 as "Acquisition Source",
    cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as "Agency Acquisition Date",
    att.agency_type as "Agency Categorisation",
    case 
        when i_iq.itinerary_id is null then 'N'
        else 'Y'
    end as "Quote Created",
    b.activity_details ::json->'rateDetail'->'LocationDetails'->0->>'Name'::text as "From Location",
    b.activity_details ::json->'rateDetail'->'LocationDetails'->1->>'Name'::text as "To Location",
    concat(b.activity_details ::json->'rateDetail'->'Vehicle'->>'Code'::text, ' ', b.activity_details ::json->'rateDetail'->'Vehicle'->>'VendorCarType'::text)  as "Vehicle Type",
    concat(b.activity_details ::json->'bookingRequest'->>'firstname'::text, ' ', b.activity_details ::json->'bookingRequest'->>'lastname'::text) as "Driver Name",
    b.activity_details ::json->'bookingRequest'->>'birthdate'::text as "Driver Birthday"
from bookings b
    join users u on b.user_id = u.id
    join agencies a on b.agency_id = a.id
    left outer join agency_type att on a.agency_type_id = att.agency_type_id
    join providers p on b.provider_id = p.id
    join activepropertylist h on b.hotel_id = h."EANHotelID"
    left outer join countrylist cl on h."Country" = cl."CountryCode"
    left outer join (
        select 
            distinct object_id 
        from objecthistory 
        where object_type_id = 1 and field_id =1 and value in ('5', '14')
    ) oh on b.id = oh.object_id
    left outer join (
        select i.id as itinerary_id, max(iq.id)
        from itinerary i
            join itinerary_quota iq on i.id = iq.itinerary_id
        group by i.id
    ) i_iq on b.itinerary_id = i_iq.itinerary_id    
where 
    b.status in (5, 10, 14) and 
    not b.paid_at is null and 
    b.profile_id = 1 and 
    b.product_type_id = 4 and 
    (
        b.status in (5,14) or 
        (b.status = 10 and not oh.object_id is null)
    ) 
        /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/
order by b.id`
)

var (
	report_zoho_bookings_au string = utils.MultiReplaceAll(
		report_zoho_bookings_base,
		[]string{"<<profile_id>>", "<<limit>>"},
		[]string{"1", "limit 5000"},
	)
	report_zoho_bookings_us string = utils.MultiReplaceAll(
		report_zoho_bookings_base,
		[]string{"<<profile_id>>", "<<limit>>"},
		[]string{"2", "limit 5000"},
	)
	report_zoho_bookings_au_all string = utils.MultiReplaceAll(
		report_zoho_booking_all_base,
		[]string{"<<profile_id>>"},
		[]string{"1"},
	)
	report_zoho_bookings_us_all string = utils.MultiReplaceAll(
		report_zoho_booking_all_base,
		[]string{"<<profile_id>>"},
		[]string{"2"},
	)
	report_zoho_bookings_au_test string = utils.MultiReplaceAll(
		report_zoho_booking_test_base,
		[]string{"<<profile_id>>", "<<limit>>", "<<days_limit>>"},
		[]string{"1", "limit 5000", ""},
	)
	report_zoho_bookings_us_test string = utils.MultiReplaceAll(
		report_zoho_booking_test_base,
		[]string{"<<profile_id>>", "<<limit>>", "<<days_limit>>"},
		[]string{"2", "limit 5000", ""},
	)
	report_zoho_bookings_au_dest string = utils.MultiReplaceAll(
		report_zoho_booking_test_base,
		[]string{"<<profile_id>>", "<<limit>>", "<<days_limit>>"},
		[]string{"1", "limit 5000", ""},
	)
	report_zoho_bookings_us_dest string = utils.MultiReplaceAll(
		report_zoho_booking_test_base,
		[]string{"<<profile_id>>", "<<limit>>", "<<days_limit>>"},
		[]string{"2", "limit 5000", ""},
	)
	report_zoho_bookings_au_dest_all string = utils.MultiReplaceAll(
		report_zoho_booking_test_base,
		[]string{"<<profile_id>>", "<<limit>>", "<<days_limit>>"},
		[]string{"1", "", "or true"},
	)
	report_zoho_bookings_us_dest_all string = utils.MultiReplaceAll(
		report_zoho_booking_test_base,
		[]string{"<<profile_id>>", "<<limit>>", "<<days_limit>>"},
		[]string{"2", "", "or true"},
	)
	report_zoho_bookings_au_dest_all_product string = utils.MultiReplaceAll(
		report_zoho_booking_all_product_test_base,
		[]string{"<<profile_id>>", "<<limit>>", "<<days_limit>>"},
		[]string{"1", "", "or true"},
	)
	report_zoho_bookings_us_dest_all_product string = utils.MultiReplaceAll(
		report_zoho_booking_all_product_test_base,
		[]string{"<<profile_id>>", "<<limit>>", "<<days_limit>>"},
		[]string{"2", "", "or true"},
	)
)
