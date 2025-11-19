package model

import roomresutils "roomres/utils"

const (
	report_rr_bookings = `
	SET timezone TO 'UTC'; 
	
	select
		b.id as "ID",  
		b.agency_id as "agency id",  
		a.name as "Agency",  
		b.user_id as "AgentId",   
		u.firstname || ' ' || u.lastname as "Agent",  
		b.booking_ref || '\t' as "Customer Ref",  
		case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as "itinerary_builder_code",
		i.code as "Itinerary Code",
		p.name as "Supplier",  
		b.customer_name as "Customer Name",  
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
		case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as "Breakfast",  
		cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as "Booking Date", 
		cast(cast(b.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as "Booking Creation Date",  
		to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as "bookingday",  
		b.status as "Status",  
		b.provider_total as "Our Cost (AUD)",  
		b.Total as "RR Revenue (AUD)",  
		b.commission as "Total Commission (EAN)",  b.commission_payout as "Agent Commission",  
		case   when b.provider_id in (1, 5, 18, 19) then b.commission_rr   else 0  end as "RR Commission",  
		(b.commission_rr - b.points_earned*0.01) as "RR Profit (AUD)",  
		b.payment_type as "Payment Method",  
		array_to_json(array[a.settings::json->'referral'])->>0 as "Acquisition Source",  
		cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as "Acquisition Date",  
		att.agency_type as "Agency Categorisation",  
		ap.name as "Affiliate Profile", 
		b.points_earned as "Points Earned", 
		b.paid_by_points as "Points Used", 
		b.payment_ref as "Payment Reference", 
		atc."City" as Place, 
		case when deferred_bookings.booking_id is null then 'N' else 'Y' end as OnceWasDeferred,
		case when held_bookings.booking_id is null then 'N' else 'Y' end as OnceWasHeld, 
		case when ssb.booking_id is null then '' else ssb.paid_to_supplier::varchar(20) end as "Aggregated Statement Total", 
		case when b.status = 109 then 'BNPL - Confirmed' when b.status = 5 then 'Confirmed' when b.status = 14 then 'Cancelled with Charges' when b.status = 12 then 'Agent Requested Cancellation' else '' end as "Booking Status", 
		sg.name as "Test Group", 
		b.unica_mapping_id as "Unica Mapping Id", 
		b.provider_hotel_id as "Unica Provider Hotel Id", 
		(select string_agg(sg.name, ', ')from (select unnest(string_to_array(b.strategy_group_ids, '-')) as sg_id) a join strategygroup sg on sg.id = cast(a.sg_id as int) join strategy s on sg.strategy_id = s.id where s.type_id = 2 ) as "Hotel Page Testing Group" 
	from bookings b
		left outer join itinerary i on b.itinerary_id = i.id
		left outer join autocomplete atc on b.hotel_id = cast(atc."EANHotelIDList" as int) and atc."Type" = 'Hotels' 
		join users u on b.user_id = u.id  
		join agencies a on b.agency_id = a.id  
		join affiliate_profile ap on b.affiliate_profile_id = ap.id  
		left outer join agency_type att on a.agency_type_id = att.agency_type_id  
		join providers p on b.provider_id = p.id  
		join activepropertylist h on b.hotel_id = h."EANHotelID"  
		left outer join countrylist cl on h."Country" = cl."CountryCode" 
		left outer join 
			(
				select distinct object_id as booking_id 
				from objecthistory 
				where object_type_id = 1 and field_id = 1 and value = '109'
			) deferred_bookings on b.id = deferred_bookings.booking_id 
		left outer join 
			(
				select distinct object_id as booking_id 
				from objecthistory 
				where object_type_id = 1 and field_id = 1 and value = '104'
			) held_bookings on b.id = held_bookings.booking_id 
		left outer join 
			(
				select ssb.booking_id, sum(amount_paid) as paid_to_supplier 
				from supplierstatementbooking ssb 
				group by ssb.booking_id
			) ssb on b.id = ssb.booking_id 
		left outer join strategygroup sg on b.strategy_group_id = sg.id 
	where b.status in (<<booking_status>>) and b.profile_id = <<profile_id>> and b.product_type_id = 1
		and (b.check_in between <<check_in_range_from>> and <<check_in_range_to>> <<check_in_range>>)
	/*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/
	order by b.id;
`
)

var (
	report_rr_bookings_au = roomresutils.MultiReplaceAll(
		report_rr_bookings,
		[]string{"<<profile_id>>", "<<booking_status>>", "<<check_in_range>>", "<<check_in_range_from>>", "<<check_in_range_to>>"},
		[]string{"1", "5,12,14,109", "or true", "now()", "now()"},
	)
	report_rr_bookings_us = roomresutils.MultiReplaceAll(
		report_rr_bookings,
		[]string{"<<profile_id>>", "<<booking_status>>", "<<check_in_range>>", "<<check_in_range_from>>", "<<check_in_range_to>>"},
		[]string{"2", "5,12,14,109", "or true", "now()", "now()"},
	)
	report_rr_bookings_xmas_au = roomresutils.MultiReplaceAll(
		report_rr_bookings,
		[]string{"<<profile_id>>", "<<booking_status>>", "<<check_in_range>>", "<<check_in_range_from>>", "<<check_in_range_to>>"},
		[]string{"1", "5", "", "cast(cast(DATE_PART('year', now()) as varchar) || '-12-16' as timestamp)", "cast(cast(DATE_PART('year', now())+1 as varchar) || '-01-03' as timestamp)"},
	)
	report_rr_bookings_xmas_us = roomresutils.MultiReplaceAll(
		report_rr_bookings,
		[]string{"<<profile_id>>", "<<booking_status>>", "<<check_in_range>>", "<<check_in_range_from>>", "<<check_in_range_to>>"},
		[]string{"2", "5", "", "cast(cast(DATE_PART('year', now()) as varchar) || '-12-16' as timestamp)", "cast(cast(DATE_PART('year', now())+1 as varchar) || '-01-03' as timestamp)"},
	)
	report_rr_bookings_josh_custom_au = roomresutils.MultiReplaceAll(
		report_rr_bookings,
		[]string{"<<profile_id>>", "<<booking_status>>", "<<check_in_range>>", "<<check_in_range_from>>", "<<check_in_range_to>>"},
		[]string{"1", "5,12,14,109", "", "'2024-07-01'", "'2054-07-01'"},
	)
)
