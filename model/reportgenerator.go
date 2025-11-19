package model

import (
	"encoding/csv"
	"io"
	"roomres/repository"
	"roomres/utils"

	"github.com/xuri/excelize/v2"
)

var (
	ReportConfigurationJson string = `
	{	
		"reports" : [
			{
				"name" : "zoho1-agents",
				"settings" : { "dateFormat" : "01-02-2006 15:04:05" },
				"query": {
					"sql" : "select  case   when a.profile_id = 1 then 'AU' when a.profile_id = 2 then 'US' when a.profile_id = 3 then 'NZ' else ''  end as profile,  a.id,  u.id as \"agent id\",  a.name,   a.status,   u.firstname, u.lastname, u.status, u.email, u.created_at as \"Agent Created Date\", a.created_at as \"Agency Created Date\",    array_to_json(array[a.settings::json->'referral'])->>0 as \"referral\",  u.role from users u  join agencies a on u.agency_id = a.id where a.status != 10 and u.status =1 order by a.name"
				}
			},
			{
				"name" : "zoho1-agencies",
				"settings" : { "dateFormat" : "01-02-2006 15:04:05" },
				"query": {
					"sql" : "select id, name, created_at, case  when profile_id = 1 then 'AU'  when profile_id = 2 then 'US' when profile_id = 3 then 'NZ'  else '' end as profile, array_to_json(array[a.settings::json->'referral'])->>0 as \"referral\", att.agency_type as \"Agency Categorisation\" from agencies a  left outer join agency_type att on a.agency_type_id = att.agency_type_id where status = 1"
				}
			},
			{
				"name" : "zoho1-bookings-au",
				"settings" : { "dateFormat" : "01-02-2006 15:04:05" },
				"query": {
					"sql" : "SET timezone TO 'UTC'; select  b.id,  b.agency_id as AgencyId,  a.name as AgencyName,  b.user_id as AgentId,   u.firstname || ' ' || u.lastname as \"agent\",  '' as \"booking reference\",  case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as itinerary_builder_code,  p.name as \"supplier\",  '' as \"guest\",  h.\"Name\" as \"hotel name\",  h.\"Address1\" || ', ' || h.\"City\" || ', ' || coalesce(h.\"StateProvince\" || ', ', '') ||   coalesce(h.\"PostalCode\" || ', ', '') || h.\"Country\" as \"Address\",  cl.\"CountryName\" as \"Country Of Hotel\",  replace(b.room_type, '\"', '') as \"room type\",  json_array_length(b.details::json->'rooms') as \"number of rooms\",  (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as \"guests\",  b.check_in as \"Check-in\",  date_part('day', b.check_out - b.check_in) as \"duration\",  array_to_json(array[b.details::json->'freeCancellation'])->>0 as \"Free Cancellation\",  b.Total,  case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as \"Breakfast Included\",  cast(cast(b.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"bookingdate\",  to_char(cast(cast(b.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as \"bookingweekday\",  b.status,  b.provider_total as ProviderTotal,  b.Total,  b.commission,  b.commission_payout,  case   when b.provider_id in (1, 5) then b.commission_rr   else 0  end as \"RR Exp Commission\",  b.commission_rr,  b.payment_type as \"Payment Method\",  array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\",  cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Date agency signed up\",  att.agency_type as \"Agency Categorisation\" from bookings b  join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h.\"EANHotelID\"  left outer join countrylist cl on h.\"Country\" = cl.\"CountryCode\" where b.status in (5) and b.profile_id = 1 and b.product_type_id = 1  /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/ order by b.id;"
				}
			},
			{
				"name" : "zoho1-bookings-us",
				"settings" : { "dateFormat" : "01-02-2006 15:04:05" },
				"query": {
					"sql" : "SET timezone TO 'UTC'; select  b.id,  b.agency_id as AgencyId,  a.name as AgencyName,  b.user_id as AgentId,   u.firstname || ' ' || u.lastname as \"agent\",  '' as \"booking reference\",  case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as itinerary_builder_code,  p.name as \"supplier\",  '' as \"guest\",  h.\"Name\" as \"hotel name\",  h.\"Address1\" || ', ' || h.\"City\" || ', ' || coalesce(h.\"StateProvince\" || ', ', '') ||   coalesce(h.\"PostalCode\" || ', ', '') || h.\"Country\" as \"Address\",  cl.\"CountryName\" as \"Country Of Hotel\",  replace(b.room_type, '\"', '') as \"room type\",  json_array_length(b.details::json->'rooms') as \"number of rooms\",  (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as \"guests\",  b.check_in as \"Check-in\",  date_part('day', b.check_out - b.check_in) as \"duration\",  array_to_json(array[b.details::json->'freeCancellation'])->>0 as \"Free Cancellation\",  b.Total,  case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as \"Breakfast Included\",  cast(cast(b.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"bookingdate\",  to_char(cast(cast(b.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as \"bookingweekday\",  b.status,  b.provider_total as ProviderTotal,  b.Total,  b.commission,  b.commission_payout,  case   when b.provider_id in (1, 5) then b.commission_rr   else 0  end as \"RR Exp Commission\",  b.commission_rr,  b.payment_type as \"Payment Method\",  array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\",  cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Date agency signed up\",  att.agency_type as \"Agency Categorisation\" from bookings b  join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h.\"EANHotelID\"  left outer join countrylist cl on h.\"Country\" = cl.\"CountryCode\" where b.status in (5) and b.profile_id = 2 and b.product_type_id = 1  /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/ order by b.id;"
				}
			},
			{
				"name" : "zoho-agents",
				"settings" : { "dateFormat" : "01/02/2006 15:04:05", "dateFormat_old" : "02/01/2006 15:04:05" },
				"query": {
					"sql_old" : "select  case   when a.profile_id = 1 then 'AU'   when a.profile_id = 2 then 'US' when a.profile_id = 3 then 'NZ'  else ''  end as \"Country Profile\",  a.id as \"Agency ID\",  u.id as \"Agent ID\",  a.name as \"Agency Name\",   a.status as \"Agency Status\",   u.firstname as \"Agent First Name\",   u.lastname as \"Agent Second Name\",   u.status as \"Agent Satus\",   u.email as \"Agent email\", a.created_at as \"Agency Sign-Up Date\",  u.created_at as \"Agent Sign-Up Date\",    array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquiring Source\",  u.role as \"Agent Type\" from users u  join agencies a on u.agency_id = a.id where a.status != 10 and u.status =1 and u.updated_at > (now() - interval '7 day') order by a.name",
					"sql" : "` + PrepareSqlStatement(report_zoho_agents) + `"
				}
			},
			{
				"name" : "zoho-agencies",
				"settings" : { "dateFormat" : "01/02/2006 15:04:05", "dateFormat_old" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "select a.id as \"Agency ID\", a.name as \"Agency Name\", created_at as \"Acquisition Date\", case  when profile_id = 1 then 'AU'  when profile_id = 2 then 'US' when profile_id = 3 then 'NZ'  else '' end as \"Country Profile\", array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\", att.agency_type as \"Agency Type\", ap.name as \"Agency Profile\" from agencies a  left outer join agency_type att on a.agency_type_id = att.agency_type_id join affiliate_profile ap on a.affiliate_profile_id = ap.id where a.status = 1 and a.updated_at > (now() - interval '7 day')"
				}
			},
			{
				"name" : "zoho-bookings-au",
				"settings" : { "dateFormat" : "01/02/2006 15:04:05", "dateFormat_old" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "01/02/2006"}]},
				"query": {
					"sql_custom_date" : "SET timezone TO 'UTC'; select  b.id as \"ID\",  b.agency_id as \"agency id\",  a.name as \"Agency\",  b.user_id as \"AgentId\",   u.firstname || ' ' || u.lastname as \"Agent\",  /*b.booking_ref as \"booking reference\",*/  /*case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as itinerary_builder_code,*/  p.name as \"Supplier\",  /*b.customer_name as \"guest\",*/  h.\"Name\" as \"Hotel\",  h.\"Address1\" || ', ' || h.\"City\" || ', ' || coalesce(h.\"StateProvince\" || ', ', '') ||   coalesce(h.\"PostalCode\" || ', ', '') || h.\"Country\" as \"Destination\",  cl.\"CountryName\" as \"Country\",  replace(b.room_type, '\"', '') as \"Room Type\",  json_array_length(b.details::json->'rooms') as \"No. Rooms\",  (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as \"No. Guests\",  b.check_in as \"Check In\",  date_part('day', b.check_out - b.check_in) as \"No. Nights\",  array_to_json(array[b.details::json->'freeCancellation'])->>0 as \"Free Cancel\",  b.Total as \"Paid\",  case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as \"Breakfast\",  cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Booking Date\",  to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as \"bookingday\",  b.status as \"Status\",  b.provider_total as \"Our Cost (AUD)\",  b.Total as \"RR Revenue (AUD)\",  b.commission as \"Total Commission (EAN)\",  b.commission_payout as \"Agent Commission\",  case   when b.provider_id in (1, 5) then b.commission_rr   else 0  end as \"RR Commission\",  (b.commission_rr - b.points_earned*0.01) as \"RR Profit (AUD)\",  b.payment_type as \"Payment Method\",  array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\",  cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Agency Acquisition Date\",  att.agency_type as \"Agency Categorisation\" from bookings b  join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h.\"EANHotelID\"  left outer join countrylist cl on h.\"Country\" = cl.\"CountryCode\" left outer join (select distinct object_id from objecthistory where object_type_id = 1 and field_id =1 and value = '5') oh on b.id = oh.object_id  where b.status in (5,10) and not b.paid_at is null and b.profile_id = 1 and b.product_type_id = 1 and ((b.status = 5 and b.paid_at > '2019-07-01') or (b.status = 10 and b.cancelled_at > '2019-07-01' and not oh.object_id is null))   /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/ order by (case when b.status = 10 then b.cancelled_at else b.paid_at end) desc ;",
					"sql_old" : "SET timezone TO 'UTC'; select  b.id as \"ID\",  b.agency_id as \"agency id\",  a.name as \"Agency\",  b.user_id as \"AgentId\",   u.firstname || ' ' || u.lastname as \"Agent\",  /*b.booking_ref as \"booking reference\",*/  /*case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as itinerary_builder_code,*/  p.name as \"Supplier\",  /*b.customer_name as \"guest\",*/  h.\"Name\" as \"Hotel\",  h.\"Address1\" || ', ' || h.\"City\" || ', ' || coalesce(h.\"StateProvince\" || ', ', '') ||   coalesce(h.\"PostalCode\" || ', ', '') || h.\"Country\" as \"Destination\",  cl.\"CountryName\" as \"Country\",  replace(b.room_type, '\"', '') as \"Room Type\",  json_array_length(b.details::json->'rooms') as \"No. Rooms\",  (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as \"No. Guests\",  b.check_in as \"Check In\",  date_part('day', b.check_out - b.check_in) as \"No. Nights\",  array_to_json(array[b.details::json->'freeCancellation'])->>0 as \"Free Cancel\",  b.Total as \"Paid\",  case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as \"Breakfast\",  cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Booking Date\",  to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as \"bookingday\",  b.status as \"Status\",  b.provider_total as \"Our Cost (AUD)\",  b.Total as \"RR Revenue (AUD)\",  b.commission as \"Total Commission (EAN)\",  b.commission_payout as \"Agent Commission\",  case   when b.provider_id in (1, 5) then b.commission_rr   else 0  end as \"RR Commission\",  (b.commission_rr - b.points_earned*0.01) as \"RR Profit (AUD)\",  b.payment_type as \"Payment Method\",  array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\",  cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Agency Acquisition Date\",  att.agency_type as \"Agency Categorisation\" from bookings b  join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h.\"EANHotelID\"  left outer join countrylist cl on h.\"Country\" = cl.\"CountryCode\" left outer join (select distinct object_id from objecthistory where object_type_id = 1 and field_id =1 and value in ('5', '14')) oh on b.id = oh.object_id  where b.status in (5,10,14) and not b.paid_at is null and b.profile_id = 1 and b.product_type_id = 1 and ((b.status in (5,14) and b.paid_at > (now() - interval '31 day')) or (b.status = 10 and b.cancelled_at > (now() - interval '31 day') and not oh.object_id is null))   /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/ order by (case when b.status = 10 then b.cancelled_at else b.paid_at end) desc limit 5000;",
					"sql" : "` + PrepareSqlStatement(report_zoho_bookings_au) + `"
				}
			},
			{
				"name" : "zoho-bookings-us",
				"settings" : { "dateFormat" : "01/02/2006 15:04:05", "dateFormat_old" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "01/02/2006"}]},
				"query": {
					"sql_custom_date" : "SET timezone TO 'UTC'; select  b.id as \"ID\",  b.agency_id as \"agency id\",  a.name as \"Agency\",  b.user_id as \"AgentId\",   u.firstname || ' ' || u.lastname as \"Agent\",  /*b.booking_ref as \"booking reference\",*/  /*case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as itinerary_builder_code,*/  p.name as \"Supplier\",  /*b.customer_name as \"guest\",*/  h.\"Name\" as \"Hotel\",  h.\"Address1\" || ', ' || h.\"City\" || ', ' || coalesce(h.\"StateProvince\" || ', ', '') ||   coalesce(h.\"PostalCode\" || ', ', '') || h.\"Country\" as \"Destination\",  cl.\"CountryName\" as \"Country\",  replace(b.room_type, '\"', '') as \"Room Type\",  json_array_length(b.details::json->'rooms') as \"No. Rooms\",  (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as \"No. Guests\",  b.check_in as \"Check In\",  date_part('day', b.check_out - b.check_in) as \"No. Nights\",  array_to_json(array[b.details::json->'freeCancellation'])->>0 as \"Free Cancel\",  b.Total as \"Paid\",  case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as \"Breakfast\",  cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Booking Date\",  to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as \"bookingday\",  b.status as \"Status\",  b.provider_total as \"Our Cost (AUD)\",  b.Total as \"RR Revenue (AUD)\",  b.commission as \"Total Commission (EAN)\",  b.commission_payout as \"Agent Commission\",  case   when b.provider_id in (1, 5) then b.commission_rr   else 0  end as \"RR Commission\",  (b.commission_rr - b.points_earned*0.01) as \"RR Profit (AUD)\",  b.payment_type as \"Payment Method\",  array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\",  cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Agency Acquisition Date\",  att.agency_type as \"Agency Categorisation\" from bookings b  join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h.\"EANHotelID\"  left outer join countrylist cl on h.\"Country\" = cl.\"CountryCode\" left outer join (select distinct object_id from objecthistory where object_type_id = 1 and field_id =1 and value = '5') oh on b.id = oh.object_id  where b.status in (5,10) and not b.paid_at is null and b.profile_id = 2 and b.product_type_id = 1 and ((b.status = 5 and b.paid_at > '2019-07-01') or (b.status = 10 and b.cancelled_at > '2019-07-01' and not oh.object_id is null))   /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/ order by (case when b.status = 10 then b.cancelled_at else b.paid_at end) desc ;",
					"sql_old" : "SET timezone TO 'UTC'; select  b.id as \"ID\",  b.agency_id as \"agency id\",  a.name as \"Agency\",  b.user_id as \"AgentId\",   u.firstname || ' ' || u.lastname as \"Agent\",  /*b.booking_ref as \"booking reference\",*/  /*case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as itinerary_builder_code,*/  p.name as \"Supplier\",  /*b.customer_name as \"guest\",*/  h.\"Name\" as \"Hotel\",  h.\"Address1\" || ', ' || h.\"City\" || ', ' || coalesce(h.\"StateProvince\" || ', ', '') ||   coalesce(h.\"PostalCode\" || ', ', '') || h.\"Country\" as \"Destination\",  cl.\"CountryName\" as \"Country\",  replace(b.room_type, '\"', '') as \"Room Type\",  json_array_length(b.details::json->'rooms') as \"No. Rooms\",  (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as \"No. Guests\",  b.check_in as \"Check In\",  date_part('day', b.check_out - b.check_in) as \"No. Nights\",  array_to_json(array[b.details::json->'freeCancellation'])->>0 as \"Free Cancel\",  b.Total as \"Paid\",  case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as \"Breakfast\",  cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Booking Date\",  to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as \"bookingday\",  b.status as \"Status\",  b.provider_total as \"Our Cost (AUD)\",  b.Total as \"RR Revenue (AUD)\",  b.commission as \"Total Commission (EAN)\",  b.commission_payout as \"Agent Commission\",  case   when b.provider_id in (1, 5) then b.commission_rr   else 0  end as \"RR Commission\",  (b.commission_rr - b.points_earned*0.01) as \"RR Profit (AUD)\",  b.payment_type as \"Payment Method\",  array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\",  cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Agency Acquisition Date\",  att.agency_type as \"Agency Categorisation\" from bookings b  join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h.\"EANHotelID\"  left outer join countrylist cl on h.\"Country\" = cl.\"CountryCode\" left outer join (select distinct object_id from objecthistory where object_type_id = 1 and field_id =1 and value in ('5', '14')) oh on b.id = oh.object_id  where b.status in (5,10,14) and not b.paid_at is null and b.profile_id = 2 and b.product_type_id = 1 and ((b.status in (5,14) and b.paid_at > (now() - interval '31 day')) or (b.status = 10 and b.cancelled_at > (now() - interval '31 day') and not oh.object_id is null))   /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/ order by (case when b.status = 10 then b.cancelled_at else b.paid_at end) desc limit 5000;",
					"sql" : "` + PrepareSqlStatement(report_zoho_bookings_us) + `"
				}
			},
			{
				"name" : "zoho-held",
				"settings" : { "dateFormat" : "01/02/2006 15:04:05", "dateFormat_old" : "02/01/2006 15:04:05", "fields" : [{"name":"Held Itinerary First Check-in Date", "dateFormat" : "01/02/2006"},{"name":"Held Cancellation Date", "dateFormat" : "01/02/2006"}]},
				"query": {
					"sql" : "` + PrepareSqlStatement(report_zoho_held) + `"
				}
			},
			{
				"name" : "zoho-deferred",
				"settings" : { "dateFormat" : "01/02/2006 15:04:05", "dateFormat_old" : "02/01/2006 15:04:05", "fields" : [{"name":"Booking Date", "dateFormat" : "01/02/2006"},{"name":"Transfer Date", "dateFormat" : "01/02/2006"},{"name":"Activity Date", "dateFormat" : "01/02/2006"},{"name":"Car Rental Pickup Date", "dateFormat" : "01/02/2006"},{"name":"Multi-day Tour Check-in Date", "dateFormat" : "01/02/2006"}]},
				"query": {
					"sql" : "` + PrepareSqlStatement(report_zoho_deferred) + `"
				}
			},
			{
				"name" : "zoho-bookings-au-test",
				"settings" : { "dateFormat" : "01/02/2006 15:04:05", "dateFormat_old" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "01/02/2006"}]},
				"query": {
					"sql" : "` + PrepareSqlStatement(report_zoho_bookings_au_test) + `"
				}
			},
			{
				"name" : "zoho-bookings-us-test",
				"settings" : { "dateFormat" : "01/02/2006 15:04:05", "dateFormat_old" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "01/02/2006"}]},
				"query": {
					"sql" : "` + PrepareSqlStatement(report_zoho_bookings_us_test) + `"
				}
			},
			{
				"name" : "zoho-bookings-au-dest",
				"settings" : { "dateFormat" : "01/02/2006 15:04:05", "dateFormat_old" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "01/02/2006"}]},
				"query": {
					"sql" : "` + PrepareSqlStatement(report_zoho_bookings_au_dest) + `"
				}
			},
			{
				"name" : "zoho-bookings-us-dest",
				"settings" : { "dateFormat" : "01/02/2006 15:04:05", "dateFormat_old" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "01/02/2006"}]},
				"query": {
					"sql" : "` + PrepareSqlStatement(report_zoho_bookings_us_dest) + `"
				}
			},
			{
				"name" : "zoho-bookings-au-dest-all",
				"settings" : { "dateFormat" : "01/02/2006 15:04:05", "dateFormat_old" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "01/02/2006"}]},
				"query": {
					"sql" : "` + PrepareSqlStatement(report_zoho_bookings_au_dest_all) + `"
				}
			},
			{
				"name" : "zoho-analytics-bookings-au-dest-all",
				"settings" : { "dateFormat" : "2006-01-02 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "2006-01-02"}]},
				"query": {
					"sql" : "` + PrepareSqlStatement(report_zoho_bookings_au_dest_all) + `"
				}
			},
			{
				"name" : "zoho-analytics-bookings-au-dest-all-product",
				"settings" : { "dateFormat" : "2006-01-02 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "2006-01-02"}]},
				"query": {
					"sql" : "` + PrepareSqlStatement(report_zoho_bookings_au_dest_all_product) + `"
				}
			},
			{
				"name" : "zoho-analytics-bookings-us-dest-all-product",
				"settings" : { "dateFormat" : "2006-01-02 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "2006-01-02"}]},
				"query": {
					"sql" : "` + PrepareSqlStatement(report_zoho_bookings_us_dest_all_product) + `"
				}
			},
			{
				"name" : "zoho-bookings-us-dest-all",
				"settings" : { "dateFormat" : "01/02/2006 15:04:05", "dateFormat_old" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "01/02/2006"}]},
				"query": {
					"sql" : "` + PrepareSqlStatement(report_zoho_bookings_us_dest_all) + `"
				}
			},
			{
				"name" : "zoho-analytics-bookings-us-dest-all",
				"settings" : { "dateFormat" : "2006-01-02 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "2006-01-02"}]},
				"query": {
					"sql" : "` + PrepareSqlStatement(report_zoho_bookings_us_dest_all) + `"
				}
			},
			{
				"name" : "zoho-agents-all",
				"settings" : { "dateFormat" : "01/02/2006 15:04:05", "dateFormat_old" : "02/01/2006 15:04:05" },
				"query": {
					"sql_old" : "select  case   when a.profile_id = 1 then 'AU'   when a.profile_id = 2 then 'US'  when a.profile_id = 3 then 'NZ'  else ''  end as \"Country Profile\",  a.id as \"Agency ID\",  u.id as \"Agent ID\",  a.name as \"Agency Name\",   a.status as \"Agency Status\",   u.firstname as \"Agent First Name\",   u.lastname as \"Agent Second Name\",   u.status as \"Agent Satus\",   u.email as \"Agent email\",   u.created_at as \"Agent Sign-Up Date\",  a.created_at as \"Agency Sign-Up Date\",    array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquiring Source\",  u.role as \"Agent Type\" from users u  join agencies a on u.agency_id = a.id where a.status != 10 and u.status =1 order by a.name",
					"sql" : "` + PrepareSqlStatement(report_zoho_agents_all) + `"
				}
			},
			{
				"name" : "zoho-analytics-agents-all",
				"settings" : { "dateFormat" : "2006-01-02 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_zoho_agents_all) + `"
				}
			},
			{
				"name" : "zoho-analytics-agents-all-extend",
				"settings" : { "dateFormat" : "2006-01-02 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(Report_zoho_agents_all_extend) + `"
				}
			},
			{
				"name" : "zoho-analytics-agents-all-extend-moddate",
				"settings" : { "dateFormat" : "2006-01-02 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(Report_zoho_agents_all_extend_moddate) + `"
				}
			},
			{
				"name" : "zoho-agencies-all",
				"settings" : { "dateFormat" : "01/02/2006 15:04:05", "dateFormat_old" : "02/01/2006 15:04:05" },
				"query": {
					"sql_old" : "select a.id as \"Agency ID\", a.name as \"Agency Name\", created_at as \"Acquisition Date\", case  when profile_id = 1 then 'AU'  when profile_id = 2 then 'US' when profile_id = 3 then 'NZ' else '' end as \"Country Profile\", array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\", att.agency_type as \"Agency Type\", ap.name as \"Agency Profile\" from agencies a  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join affiliate_profile ap on a.affiliate_profile_id = ap.id where a.status = 1",
					"sql" : "` + PrepareSqlStatement(report_zoho_agencies_all) + `"
				}
			},
			{
				"name" : "zoho-analytics-agencies-all",
				"settings" : { "dateFormat" : "2006-01-02 15:04:05"},
				"query": {
					"sql" : "` + PrepareSqlStatement(report_zoho_agencies_all) + `"
				}
			},
			{
				"name" : "zoho-bookings-au-all",
				"settings" : { "dateFormat" : "01/02/2006 15:04:05", "dateFormat_old" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "01/02/2006"}]},
				"query": {
					"sql_old" : "SET timezone TO 'UTC'; select  b.id as \"ID\",  b.agency_id as \"agency id\",  a.name as \"Agency\",  b.user_id as \"AgentId\",   u.firstname || ' ' || u.lastname as \"Agent\",  /*b.booking_ref as \"booking reference\",*/  /*case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as itinerary_builder_code,*/  p.name as \"Supplier\",  /*b.customer_name as \"guest\",*/  h.\"Name\" as \"Hotel\",  h.\"Address1\" || ', ' || h.\"City\" || ', ' || coalesce(h.\"StateProvince\" || ', ', '') ||   coalesce(h.\"PostalCode\" || ', ', '') || h.\"Country\" as \"Destination\",  cl.\"CountryName\" as \"Country\",  replace(b.room_type, '\"', '') as \"Room Type\",  json_array_length(b.details::json->'rooms') as \"No. Rooms\",  (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as \"No. Guests\",  b.check_in as \"Check In\",  date_part('day', b.check_out - b.check_in) as \"No. Nights\",  array_to_json(array[b.details::json->'freeCancellation'])->>0 as \"Free Cancel\",  b.Total as \"Paid\",  case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as \"Breakfast\",  cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Booking Date\",  to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as \"bookingday\",  b.status as \"Status\",  b.provider_total as \"Our Cost (AUD)\",  b.Total as \"RR Revenue (AUD)\",  b.commission as \"Total Commission (EAN)\",  b.commission_payout as \"Agent Commission\",  case   when b.provider_id in (1, 5, 18, 19) then b.commission_rr   else 0  end as \"RR Commission\",  (b.commission_rr - b.points_earned*0.01) as \"RR Profit (AUD)\",  b.payment_type as \"Payment Method\",  array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\",  cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Agency Acquisition Date\",  att.agency_type as \"Agency Categorisation\" from bookings b  join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h.\"EANHotelID\"  left outer join countrylist cl on h.\"Country\" = cl.\"CountryCode\" left outer join (select distinct object_id from objecthistory where object_type_id = 1 and field_id =1 and value in ('5', '14')) oh on b.id = oh.object_id where b.status in (5, 10, 14) and not b.paid_at is null and b.profile_id = 1 and b.product_type_id = 1 and (b.status in (5,14) or (b.status = 10 and not oh.object_id is null)) /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/ order by b.id;",
					"sql" : "` + PrepareSqlStatement(report_zoho_bookings_au_all) + `"
				}
			},
			{
				"name" : "zoho-bookings-us-all",
				"settings" : { "dateFormat" : "01/02/2006 15:04:05", "dateFormat_old" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "01/02/2006"}]},
				"query": {
					"sql_old" : "SET timezone TO 'UTC'; select  b.id as \"ID\",  b.agency_id as \"agency id\",  a.name as \"Agency\",  b.user_id as \"AgentId\",   u.firstname || ' ' || u.lastname as \"Agent\",  /*b.booking_ref as \"booking reference\",*/  /*case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as itinerary_builder_code,*/  p.name as \"Supplier\",  /*b.customer_name as \"guest\",*/  h.\"Name\" as \"Hotel\",  h.\"Address1\" || ', ' || h.\"City\" || ', ' || coalesce(h.\"StateProvince\" || ', ', '') ||   coalesce(h.\"PostalCode\" || ', ', '') || h.\"Country\" as \"Destination\",  cl.\"CountryName\" as \"Country\",  replace(b.room_type, '\"', '') as \"Room Type\",  json_array_length(b.details::json->'rooms') as \"No. Rooms\",  (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as \"No. Guests\",  b.check_in as \"Check In\",  date_part('day', b.check_out - b.check_in) as \"No. Nights\",  array_to_json(array[b.details::json->'freeCancellation'])->>0 as \"Free Cancel\",  b.Total as \"Paid\",  case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as \"Breakfast\",  cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Booking Date\",  to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as \"bookingday\",  b.status as \"Status\",  b.provider_total as \"Our Cost (AUD)\",  b.Total as \"RR Revenue (AUD)\",  b.commission as \"Total Commission (EAN)\",  b.commission_payout as \"Agent Commission\",  case   when b.provider_id in (1, 5, 18, 19) then b.commission_rr   else 0  end as \"RR Commission\",  (b.commission_rr - b.points_earned*0.01) as \"RR Profit (AUD)\",  b.payment_type as \"Payment Method\",  array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\",  cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Agency Acquisition Date\",  att.agency_type as \"Agency Categorisation\" from bookings b  join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h.\"EANHotelID\"  left outer join countrylist cl on h.\"Country\" = cl.\"CountryCode\" left outer join (select distinct object_id from objecthistory where object_type_id = 1 and field_id =1 and value in ('5', '14')) oh on b.id = oh.object_id where b.status in (5, 10, 14) and not b.paid_at is null and b.profile_id = 2 and b.product_type_id = 1 and (b.status in (5,14) or (b.status = 10 and not oh.object_id is null)) /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/ order by b.id;",
					"sql" : "` + PrepareSqlStatement(report_zoho_bookings_us_all) + `"
				}
			},
			{
				"name" : "rr-agents",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql_old" : "select  case   when a.profile_id = 1 then 'AU'   when a.profile_id = 2 then 'US'  when a.profile_id = 3 then 'NZ'  else ''  end as \"Country Profile\",  a.id as \"Agency ID\",  u.id as \"Agent ID\",  a.name as \"Agency Name\",   a.status as \"Agency Status\",   u.firstname as \"Agent First Name\",   u.lastname as \"Agent Second Name\",   u.status as \"Agent Satus\",   u.email as \"Agent email\",   a.created_at as \"Agency Sign-Up Date\",   u.created_at as \"Agent Sign-Up Date\",    array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquiring Source\",  u.role as \"Agent Type\",  ap.name as \"Affiliate Profile\" from users u  join agencies a on u.agency_id = a.id  join affiliate_profile ap on a.affiliate_profile_id = ap.id where a.status != 10 and u.status =1 order by a.name",
					"sql" : "` + PrepareSqlStatement(report_rr_agents) + `"
				}
			},
			{
				"name" : "rr-agents-all",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql_old" : "select  case   when a.profile_id = 1 then 'AU'   when a.profile_id = 2 then 'US'  when a.profile_id = 3 then 'NZ'  else ''  end as \"Country Profile\",  a.id as \"Agency ID\",  u.id as \"Agent ID\",  a.name as \"Agency Name\",   a.status as \"Agency Status\",   u.firstname as \"Agent First Name\",   u.lastname as \"Agent Second Name\",   u.status as \"Agent Satus\",   u.email as \"Agent email\",   a.created_at as \"Agency Sign-Up Date\",   u.created_at as \"Agent Sign-Up Date\",    array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquiring Source\",  u.role as \"Agent Type\",  ap.name as \"Affiliate Profile\" from users u  join agencies a on u.agency_id = a.id  join affiliate_profile ap on a.affiliate_profile_id = ap.id where a.status != 10 and u.status =1 order by a.name",
					"sql" : "` + PrepareSqlStatement(report_rr_agents_all) + `"
				}
			},
			{
				"name" : "rr-agencies",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "select a.id as \"Agency ID\", a.name as \"Agency Name\", a.created_at as \"Acquisition Date\", case  when profile_id = 1 then 'AU'  when profile_id = 2 then 'US' when profile_id = 3 then 'NZ'  else '' end as \"Country Profile\", array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\", att.agency_type as \"Agency Type\", ap.name as \"Affiliate Profile\" from agencies a  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join affiliate_profile ap on a.affiliate_profile_id = ap.id where status = 1"
				}
			},
			{
				"name" : "rr-bookings-au",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "02/01/2006"}]},
				"query": {
					"sql_old" : "SET timezone TO 'UTC'; select  b.id as \"ID\",  b.agency_id as \"agency id\",  a.name as \"Agency\",  b.user_id as \"AgentId\",   u.firstname || ' ' || u.lastname as \"Agent\",  b.booking_ref as \"Customer Ref\",  case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as \"itinerary_builder_code\",  p.name as \"Supplier\",  b.customer_name as \"Customer Name\",  h.\"Name\" as \"Hotel\",  h.\"Address1\" || ', ' || h.\"City\" || ', ' || coalesce(h.\"StateProvince\" || ', ', '') ||   coalesce(h.\"PostalCode\" || ', ', '') || h.\"Country\" as \"Destination\",  cl.\"CountryName\" as \"Country\",  replace(b.room_type, '\"', '') as \"Room Type\",  json_array_length(b.details::json->'rooms') as \"No. Rooms\",  (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as \"No. Guests\",  b.check_in as \"Check In\",  date_part('day', b.check_out - b.check_in) as \"No. Nights\",  array_to_json(array[b.details::json->'freeCancellation'])->>0 as \"Free Cancel\",  b.Total as \"Paid\",  case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as \"Breakfast\",  cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Booking Date\", cast(cast(b.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Booking Creation Date\",  to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as \"bookingday\",  b.status as \"Status\",  b.provider_total as \"Our Cost (AUD)\",  b.Total as \"RR Revenue (AUD)\",  b.commission as \"Total Commission (EAN)\",  b.commission_payout as \"Agent Commission\",  case   when b.provider_id in (1, 5, 18, 19) then b.commission_rr   else 0  end as \"RR Commission\",  (b.commission_rr - b.points_earned*0.01) as \"RR Profit (AUD)\",  b.payment_type as \"Payment Method\",  array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\",  cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Acquisition Date\",  att.agency_type as \"Agency Categorisation\",  ap.name as \"Affiliate Profile\", b.points_earned as \"Points Earned\", b.paid_by_points as \"Points Used\", b.payment_ref as \"Payment Reference\", atc.\"City\" as Place, case when deferred_bookings.booking_id is null then 'N' else 'Y' end as OnceWasDeferred,case when held_bookings.booking_id is null then 'N' else 'Y' end as OnceWasHeld, case when ssb.booking_id is null then '' else ssb.paid_to_supplier::varchar(20) end as \"Aggregated Statement Total\", case when b.status = 5 then 'Confirmed' when b.status = 14 then 'Cancelled with Charges' when b.status = 12 then 'Agent Requested Cancellation' else '' end as \"Booking Status\", sg.name as \"Test Group\", b.unica_mapping_id as \"Unica Mapping Id\", b.provider_hotel_id as \"Unica Provider Hotel Id\", (select string_agg(sg.name, ', ')from (select unnest(string_to_array(strategy_group_ids, '-')) as sg_id) a join strategygroup sg on sg.id = cast(a.sg_id as int) join strategy s on sg.strategy_id = s.id where s.type_id = 2 ) as \"Hotel Page Testing Group\" from bookings b left outer join autocomplete atc on b.hotel_id = cast(atc.\"EANHotelIDList\" as int) and atc.\"Type\" = 'Hotels' join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  join affiliate_profile ap on b.affiliate_profile_id = ap.id  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h.\"EANHotelID\"  left outer join countrylist cl on h.\"Country\" = cl.\"CountryCode\" left outer join (select distinct object_id as booking_id from objecthistory where object_type_id = 1 and field_id = 1 and value = '109') deferred_bookings on b.id = deferred_bookings.booking_id left outer join (select distinct object_id as booking_id from objecthistory where object_type_id = 1 and field_id = 1 and value = '104') held_bookings on b.id = held_bookings.booking_id left outer join (select ssb.booking_id, sum(amount_paid) as paid_to_supplier from supplierstatementbooking ssb group by ssb.booking_id) ssb on b.id = ssb.booking_id left outer join strategygroup sg on b.strategy_group_id = sg.id where b.status in (5,12,14) and b.profile_id = 1 and b.product_type_id = 1  /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/ order by b.id;",
					"sql" : "` + PrepareSqlStatement(report_rr_bookings_au) + `"
				}
			},
			{
				"name" : "rr-bookings-us",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "02/01/2006"}]},
				"query": {
					"sql_old" : "SET timezone TO 'UTC'; select  b.id as \"ID\",  b.agency_id as \"agency id\",  a.name as \"Agency\",  b.user_id as \"AgentId\",   u.firstname || ' ' || u.lastname as \"Agent\",  b.booking_ref as \"Customer Ref\",  case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as \"itinerary_builder_code\",  p.name as \"Supplier\",  b.customer_name as \"Customer Name\",  h.\"Name\" as \"Hotel\",  h.\"Address1\" || ', ' || h.\"City\" || ', ' || coalesce(h.\"StateProvince\" || ', ', '') ||   coalesce(h.\"PostalCode\" || ', ', '') || h.\"Country\" as \"Destination\",  cl.\"CountryName\" as \"Country\",  replace(b.room_type, '\"', '') as \"Room Type\",  json_array_length(b.details::json->'rooms') as \"No. Rooms\",  (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as \"No. Guests\",  b.check_in as \"Check In\",  date_part('day', b.check_out - b.check_in) as \"No. Nights\",  array_to_json(array[b.details::json->'freeCancellation'])->>0 as \"Free Cancel\",  b.Total as \"Paid\",  case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as \"Breakfast\",  cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Booking Date\", cast(cast(b.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Booking Creation Date\",  to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as \"bookingday\",  b.status as \"Status\",  b.provider_total as \"Our Cost (AUD)\",  b.Total as \"RR Revenue (AUD)\",  b.commission as \"Total Commission (EAN)\",  b.commission_payout as \"Agent Commission\",  case   when b.provider_id in (1, 5, 18, 19) then b.commission_rr   else 0  end as \"RR Commission\",  (b.commission_rr - b.points_earned*0.01) as \"RR Profit (AUD)\",  b.payment_type as \"Payment Method\",  array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\",  cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Acquisition Date\",  att.agency_type as \"Agency Categorisation\",  ap.name as \"Affiliate Profile\", b.points_earned as \"Points Earned\", b.paid_by_points as \"Points Used\", b.payment_ref as \"Payment Reference\", atc.\"City\" as Place, case when deferred_bookings.booking_id is null then 'N' else 'Y' end as OnceWasDeferred,case when held_bookings.booking_id is null then 'N' else 'Y' end as OnceWasHeld, case when ssb.booking_id is null then '' else ssb.paid_to_supplier::varchar(20) end as \"Aggregated Statement Total\", case when b.status = 5 then 'Confirmed' when b.status = 14 then 'Cancelled with Charges' when b.status = 12 then 'Agent Requested Cancellation' else '' end as \"Booking Status\", sg.name as \"Test Group\", b.unica_mapping_id as \"Unica Mapping Id\", b.provider_hotel_id as \"Unica Provider Hotel Id\", (select string_agg(sg.name, ', ')from (select unnest(string_to_array(strategy_group_ids, '-')) as sg_id) a join strategygroup sg on sg.id = cast(a.sg_id as int) join strategy s on sg.strategy_id = s.id where s.type_id = 2 ) as \"Hotel Page Testing Group\" from bookings b left outer join autocomplete atc on b.hotel_id = cast(atc.\"EANHotelIDList\" as int) and atc.\"Type\" = 'Hotels' join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  join affiliate_profile ap on b.affiliate_profile_id = ap.id  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h.\"EANHotelID\"  left outer join countrylist cl on h.\"Country\" = cl.\"CountryCode\" left outer join (select distinct object_id as booking_id from objecthistory where object_type_id = 1 and field_id = 1 and value = '109') deferred_bookings on b.id = deferred_bookings.booking_id left outer join (select distinct object_id as booking_id from objecthistory where object_type_id = 1 and field_id = 1 and value = '104') held_bookings on b.id = held_bookings.booking_id left outer join (select ssb.booking_id, sum(amount_paid) as paid_to_supplier from supplierstatementbooking ssb group by ssb.booking_id) ssb on b.id = ssb.booking_id left outer join strategygroup sg on b.strategy_group_id = sg.id where b.status in (5,12,14) and b.profile_id = 2 and b.product_type_id = 1  /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/ order by b.id;",
					"sql" : "` + PrepareSqlStatement(report_rr_bookings_us) + `"
				}
			},
			{
				"name" : "report-rr-bookings-josh-custom-au",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "02/01/2006"}]},
				"query": {
					"sql" : "` + PrepareSqlStatement(report_rr_bookings_josh_custom_au) + `"
				}
			},
			{
				"name" : "report-rr-bookings-xmas-au",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "02/01/2006"}]},
				"query": {
					"sql" : "` + PrepareSqlStatement(report_rr_bookings_xmas_au) + `"
				}
			},
			{
				"name" : "report-rr-bookings-xmas-us",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "02/01/2006"}]},
				"query": {
					"sql" : "` + PrepareSqlStatement(report_rr_bookings_xmas_us) + `"
				}
			},
			{
				"name" : "rr-bookings-fraud-au",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "02/01/2006"}]},
				"query": {
					"sql" : "SET timezone TO 'UTC'; select  b.id as \"ID\",  b.agency_id as \"agency id\",  a.name as \"Agency\",  b.user_id as \"AgentId\",   u.firstname || ' ' || u.lastname as \"Agent\",  b.booking_ref as \"Customer Ref\",  case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as \"itinerary_builder_code\",  p.name as \"Supplier\",  b.customer_name as \"Customer Name\",  h.\"Name\" as \"Hotel\",  h.\"Address1\" || ', ' || h.\"City\" || ', ' || coalesce(h.\"StateProvince\" || ', ', '') ||   coalesce(h.\"PostalCode\" || ', ', '') || h.\"Country\" as \"Destination\",  cl.\"CountryName\" as \"Country\",  replace(b.room_type, '\"', '') as \"Room Type\",  json_array_length(b.details::json->'rooms') as \"No. Rooms\",  (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as \"No. Guests\",  b.check_in as \"Check In\",  date_part('day', b.check_out - b.check_in) as \"No. Nights\",  array_to_json(array[b.details::json->'freeCancellation'])->>0 as \"Free Cancel\",  b.Total as \"Paid\",  case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as \"Breakfast\",  cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Booking Date\",  to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as \"bookingday\",  b.status as \"Status\",  b.provider_total as \"Our Cost (AUD)\",  b.Total as \"RR Revenue (AUD)\",  b.commission as \"Total Commission (EAN)\",  b.commission_payout as \"Agent Commission\",  case   when b.provider_id in (1, 5, 18, 19) then b.commission_rr   else 0  end as \"RR Commission\",  (b.commission_rr - b.points_earned*0.01) as \"RR Profit (AUD)\",  b.payment_type as \"Payment Method\",  array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\",  cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Acquisition Date\",  att.agency_type as \"Agency Categorisation\",  ap.name as \"Affiliate Profile\", b.points_earned as \"Points Earned\", b.paid_by_points as \"Points Used\", b.payment_ref as \"Payment Reference\", atc.\"City\" as Place, case when deferred_bookings.booking_id is null then 'N' else 'Y' end as OnceWasDeferred,case when held_bookings.booking_id is null then 'N' else 'Y' end as OnceWasHeld, case when ssb.booking_id is null then '' else ssb.paid_to_supplier::varchar(20) end as \"Aggregated Statement Total\", case when b.status = 5 then 'Confirmed' when b.status = 14 then 'Cancelled with Charges' when b.status = 12 then 'Agent Requested Cancellation' else '' end as \"Booking Status\", sg.name as \"Test Group\", b.unica_mapping_id as \"Unica Mapping Id\", b.provider_hotel_id as \"Unica Provider Hotel Id\", DATE_PART('day', now() - COALESCE(u.activated, u.created_at)) as \"how many days ago was the agent added\" from bookings b left outer join autocomplete atc on b.hotel_id = cast(atc.\"EANHotelIDList\" as int) and atc.\"Type\" = 'Hotels' join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  join affiliate_profile ap on b.affiliate_profile_id = ap.id  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h.\"EANHotelID\"  left outer join countrylist cl on h.\"Country\" = cl.\"CountryCode\" left outer join (select distinct object_id as booking_id from objecthistory where object_type_id = 1 and field_id = 1 and value = '109') deferred_bookings on b.id = deferred_bookings.booking_id left outer join (select distinct object_id as booking_id from objecthistory where object_type_id = 1 and field_id = 1 and value = '104') held_bookings on b.id = held_bookings.booking_id left outer join (select ssb.booking_id, sum(amount_paid) as paid_to_supplier from supplierstatementbooking ssb group by ssb.booking_id) ssb on b.id = ssb.booking_id left outer join strategygroup sg on b.strategy_group_id = sg.id where b.status in (5,12,14,10,104) and b.profile_id = 1 and b.product_type_id = 1 and DATE_PART('day', COALESCE(b.paid_at, b.created_at)-COALESCE(u.activated, u.created_at)) <= 28 and DATE_PART('day', now() - COALESCE(b.paid_at, b.created_at)) <= 28 order by b.id;"
				}
			},
			{
				"name" : "rr-bookings-fraud-us",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "02/01/2006"}]},
				"query": {
					"sql" : "SET timezone TO 'UTC'; select  b.id as \"ID\",  b.agency_id as \"agency id\",  a.name as \"Agency\",  b.user_id as \"AgentId\",   u.firstname || ' ' || u.lastname as \"Agent\",  b.booking_ref as \"Customer Ref\",  case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as \"itinerary_builder_code\",  p.name as \"Supplier\",  b.customer_name as \"Customer Name\",  h.\"Name\" as \"Hotel\",  h.\"Address1\" || ', ' || h.\"City\" || ', ' || coalesce(h.\"StateProvince\" || ', ', '') ||   coalesce(h.\"PostalCode\" || ', ', '') || h.\"Country\" as \"Destination\",  cl.\"CountryName\" as \"Country\",  replace(b.room_type, '\"', '') as \"Room Type\",  json_array_length(b.details::json->'rooms') as \"No. Rooms\",  (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as \"No. Guests\",  b.check_in as \"Check In\",  date_part('day', b.check_out - b.check_in) as \"No. Nights\",  array_to_json(array[b.details::json->'freeCancellation'])->>0 as \"Free Cancel\",  b.Total as \"Paid\",  case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as \"Breakfast\",  cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Booking Date\",  to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as \"bookingday\",  b.status as \"Status\",  b.provider_total as \"Our Cost (AUD)\",  b.Total as \"RR Revenue (AUD)\",  b.commission as \"Total Commission (EAN)\",  b.commission_payout as \"Agent Commission\",  case   when b.provider_id in (1, 5, 18, 19) then b.commission_rr   else 0  end as \"RR Commission\",  (b.commission_rr - b.points_earned*0.01) as \"RR Profit (AUD)\",  b.payment_type as \"Payment Method\",  array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\",  cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Acquisition Date\",  att.agency_type as \"Agency Categorisation\",  ap.name as \"Affiliate Profile\", b.points_earned as \"Points Earned\", b.paid_by_points as \"Points Used\", b.payment_ref as \"Payment Reference\", atc.\"City\" as Place, case when deferred_bookings.booking_id is null then 'N' else 'Y' end as OnceWasDeferred,case when held_bookings.booking_id is null then 'N' else 'Y' end as OnceWasHeld, case when ssb.booking_id is null then '' else ssb.paid_to_supplier::varchar(20) end as \"Aggregated Statement Total\", case when b.status = 5 then 'Confirmed' when b.status = 14 then 'Cancelled with Charges' when b.status = 12 then 'Agent Requested Cancellation' else '' end as \"Booking Status\", sg.name as \"Test Group\", b.unica_mapping_id as \"Unica Mapping Id\", b.provider_hotel_id as \"Unica Provider Hotel Id\", DATE_PART('day', now() - COALESCE(u.activated, u.created_at)) as \"how many days ago was the agent added\" from bookings b left outer join autocomplete atc on b.hotel_id = cast(atc.\"EANHotelIDList\" as int) and atc.\"Type\" = 'Hotels' join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  join affiliate_profile ap on b.affiliate_profile_id = ap.id  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h.\"EANHotelID\"  left outer join countrylist cl on h.\"Country\" = cl.\"CountryCode\" left outer join (select distinct object_id as booking_id from objecthistory where object_type_id = 1 and field_id = 1 and value = '109') deferred_bookings on b.id = deferred_bookings.booking_id left outer join (select distinct object_id as booking_id from objecthistory where object_type_id = 1 and field_id = 1 and value = '104') held_bookings on b.id = held_bookings.booking_id left outer join (select ssb.booking_id, sum(amount_paid) as paid_to_supplier from supplierstatementbooking ssb group by ssb.booking_id) ssb on b.id = ssb.booking_id left outer join strategygroup sg on b.strategy_group_id = sg.id where b.status in (5,12,14,10,104) and b.profile_id = 2 and b.product_type_id = 1 and DATE_PART('day', COALESCE(b.paid_at, b.created_at)-COALESCE(u.activated, u.created_at)) <= 28 and DATE_PART('day', now() - COALESCE(b.paid_at, b.created_at)) <= 28 order by b.id;"
				}
			},
			{
				"name" : "rr-agent-requested-cancellation",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "02/01/2006"}]},
				"query": {
					"sql" : "SET timezone TO 'UTC'; select  b.id as \"ID\", b.profile_id as \"ProfileId\",  b.agency_id as \"agency id\",  a.name as \"Agency\",  b.user_id as \"AgentId\",   u.firstname || ' ' || u.lastname as \"Agent\",  b.booking_ref as \"Customer Ref\",  case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as \"itinerary_builder_code\",  p.name as \"Supplier\",  b.customer_name as \"Customer Name\",  h.\"Name\" as \"Hotel\",  h.\"Address1\" || ', ' || h.\"City\" || ', ' || coalesce(h.\"StateProvince\" || ', ', '') ||   coalesce(h.\"PostalCode\" || ', ', '') || h.\"Country\" as \"Destination\",  cl.\"CountryName\" as \"Country\",  replace(b.room_type, '\"', '') as \"Room Type\",  json_array_length(b.details::json->'rooms') as \"No. Rooms\",  (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as \"No. Guests\",  b.check_in as \"Check In\",  date_part('day', b.check_out - b.check_in) as \"No. Nights\",  array_to_json(array[b.details::json->'freeCancellation'])->>0 as \"Free Cancel\",  b.Total as \"Paid\",  case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as \"Breakfast\",  cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Booking Date\",  to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as \"bookingday\",  b.status as \"Status\",  b.provider_total as \"Our Cost (Profile Currency)\",  b.Total as \"RR Revenue (Profile Currency)\",  b.commission as \"Total Commission (EAN)\",  b.commission_payout as \"Agent Commission\",  case   when b.provider_id in (1, 5) then b.commission_rr   else 0  end as \"RR Commission\",  (b.commission_rr - b.points_earned*0.01) as \"RR Profit (Profile Currency)\",  b.payment_type as \"Payment Method\",  array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\",  cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Acquisition Date\",  att.agency_type as \"Agency Categorisation\",  ap.name as \"Affiliate Profile\", b.points_earned as \"Points Earned\", b.paid_by_points as \"Points Used\", b.payment_ref as \"Payment Reference\", atc.\"City\" as Place, case when deferred_bookings.booking_id is null then 'N' else 'Y' end as OnceWasDeferred,case when held_bookings.booking_id is null then 'N' else 'Y' end as OnceWasHeld, case when ssb.booking_id is null then '' else ssb.paid_to_supplier::varchar(20) end as \"Aggregated Statement Total\", array_to_json(array[b.details::json->'notes'])->>0 as \"Notes\", case when bsi.booking_id is null then '' else cast(bsi.supplier_total as varchar(30)) end \"Supplier Total\", case when bsi.booking_id is null then '' else bsi.supplier_status end \"Supplier Status\" from bookings b left outer join autocomplete atc on b.hotel_id = cast(atc.\"EANHotelIDList\" as int) and atc.\"Type\" = 'Hotels' join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  join affiliate_profile ap on b.affiliate_profile_id = ap.id  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h.\"EANHotelID\"  left outer join countrylist cl on h.\"Country\" = cl.\"CountryCode\" left outer join (select distinct object_id as booking_id from objecthistory where object_type_id = 1 and field_id = 1 and value = '109') deferred_bookings on b.id = deferred_bookings.booking_id left outer join (select distinct object_id as booking_id from objecthistory where object_type_id = 1 and field_id = 1 and value = '104') held_bookings on b.id = held_bookings.booking_id left outer join (select ssb.booking_id, sum(amount_paid) as paid_to_supplier from supplierstatementbooking ssb group by ssb.booking_id) ssb on b.id = ssb.booking_id left outer join bookingsupplierinfo bsi on b.id = bsi.booking_id where b.status in (12) and b.product_type_id = 1  /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/ order by b.id;"
				}
			},
			{
				"name" : "failed-cancellations",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05"},
				"query": {
					"sql" : "select b.id as BookingId, b.created_at as CreatedAt from bookings b join itinerary i on b.itinerary_id = i.id where b.status = 5 and i.status = 104;"
				}
			},
			{
				"name" : "rr-bookings-held-au",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "02/01/2006"}]},
				"query": {
					"sql" : "SET timezone TO 'UTC'; select  b.id as \"ID\",  b.agency_id as \"agency id\",  a.name as \"Agency\",  b.user_id as \"AgentId\",   u.firstname || ' ' || u.lastname as \"Agent\",  b.booking_ref as \"Customer Ref\",  case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as \"itinerary_builder_code\",  p.name as \"Supplier\",  b.customer_name as \"Customer Name\",  h.\"Name\" as \"Hotel\",  h.\"Address1\" || ', ' || h.\"City\" || ', ' || coalesce(h.\"StateProvince\" || ', ', '') ||   coalesce(h.\"PostalCode\" || ', ', '') || h.\"Country\" as \"Destination\",  cl.\"CountryName\" as \"Country\",  replace(b.room_type, '\"', '') as \"Room Type\",  json_array_length(b.details::json->'rooms') as \"No. Rooms\",  (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as \"No. Guests\",  b.check_in as \"Check In\",  date_part('day', b.check_out - b.check_in) as \"No. Nights\",  array_to_json(array[b.details::json->'freeCancellation'])->>0 as \"Free Cancel\",  b.Total as \"Paid\",  case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as \"Breakfast\",  cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Booking Date\",  to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as \"bookingday\",  b.status as \"Status\",  b.provider_total as \"Our Cost (AUD)\",  b.Total as \"RR Revenue (AUD)\",  b.commission as \"Total Commission (EAN)\",  b.commission_payout as \"Agent Commission\",  case   when b.provider_id in (1, 5) then b.commission_rr   else 0  end as \"RR Commission\",  (b.commission_rr - b.points_earned*0.01) as \"RR Profit (AUD)\",  b.payment_type as \"Payment Method\",  array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\",  cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Acquisition Date\",  att.agency_type as \"Agency Categorisation\",  ap.name as \"Affiliate Profile\", b.points_earned as \"Points Earned\", b.paid_by_points as \"Points Used\" from bookings b  join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  join affiliate_profile ap on b.affiliate_profile_id = ap.id  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h.\"EANHotelID\"  left outer join countrylist cl on h.\"Country\" = cl.\"CountryCode\" where b.status in (104) and b.profile_id = 1 and b.product_type_id = 1  /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/ order by b.id;"
				}
			},
			{
				"name" : "rr-bookings-held-us",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "02/01/2006"}]},
				"query": {
					"sql" : "SET timezone TO 'UTC'; select  b.id as \"ID\",  b.agency_id as \"agency id\",  a.name as \"Agency\",  b.user_id as \"AgentId\",   u.firstname || ' ' || u.lastname as \"Agent\",  b.booking_ref as \"Customer Ref\",  case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as \"itinerary_builder_code\",  p.name as \"Supplier\",  b.customer_name as \"Customer Name\",  h.\"Name\" as \"Hotel\",  h.\"Address1\" || ', ' || h.\"City\" || ', ' || coalesce(h.\"StateProvince\" || ', ', '') ||   coalesce(h.\"PostalCode\" || ', ', '') || h.\"Country\" as \"Destination\",  cl.\"CountryName\" as \"Country\",  replace(b.room_type, '\"', '') as \"Room Type\",  json_array_length(b.details::json->'rooms') as \"No. Rooms\",  (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as \"No. Guests\",  b.check_in as \"Check In\",  date_part('day', b.check_out - b.check_in) as \"No. Nights\",  array_to_json(array[b.details::json->'freeCancellation'])->>0 as \"Free Cancel\",  b.Total as \"Paid\",  case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as \"Breakfast\",  cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Booking Date\",  to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as \"bookingday\",  b.status as \"Status\",  b.provider_total as \"Our Cost (AUD)\",  b.Total as \"RR Revenue (AUD)\",  b.commission as \"Total Commission (EAN)\",  b.commission_payout as \"Agent Commission\",  case   when b.provider_id in (1, 5) then b.commission_rr   else 0  end as \"RR Commission\",  (b.commission_rr - b.points_earned*0.01) as \"RR Profit (AUD)\",  b.payment_type as \"Payment Method\",  array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\",  cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Acquisition Date\",  att.agency_type as \"Agency Categorisation\",  ap.name as \"Affiliate Profile\", b.points_earned as \"Points Earned\", b.paid_by_points as \"Points Used\" from bookings b  join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  join affiliate_profile ap on b.affiliate_profile_id = ap.id  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h.\"EANHotelID\"  left outer join countrylist cl on h.\"Country\" = cl.\"CountryCode\" where b.status in (104) and b.profile_id = 2 and b.product_type_id = 1  /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/ order by b.id;"
				}
			},
			{
				"name" : "rr-bookings-cancel-held-au",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "02/01/2006"}]},
				"query": {
					"sql" : "SET timezone TO 'UTC'; select  b.id as \"ID\",  b.agency_id as \"agency id\",  a.name as \"Agency\",  b.user_id as \"AgentId\",   u.firstname || ' ' || u.lastname as \"Agent\",  b.booking_ref as \"Customer Ref\",  case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as \"itinerary_builder_code\",  p.name as \"Supplier\",  b.customer_name as \"Customer Name\",  h.\"Name\" as \"Hotel\",  h.\"Address1\" || ', ' || h.\"City\" || ', ' || coalesce(h.\"StateProvince\" || ', ', '') ||   coalesce(h.\"PostalCode\" || ', ', '') || h.\"Country\" as \"Destination\",  cl.\"CountryName\" as \"Country\",  replace(b.room_type, '\"', '') as \"Room Type\",  json_array_length(b.details::json->'rooms') as \"No. Rooms\",  (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as \"No. Guests\",  b.check_in as \"Check In\",  date_part('day', b.check_out - b.check_in) as \"No. Nights\",  array_to_json(array[b.details::json->'freeCancellation'])->>0 as \"Free Cancel\",  b.Total as \"Paid\",  case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as \"Breakfast\",  cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Booking Date\",  to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as \"bookingday\",  b.status as \"Status\",  b.provider_total as \"Our Cost (AUD)\",  b.Total as \"RR Revenue (AUD)\",  b.commission as \"Total Commission (EAN)\",  b.commission_payout as \"Agent Commission\",  case   when b.provider_id in (1, 5) then b.commission_rr   else 0  end as \"RR Commission\",  (b.commission_rr - b.points_earned*0.01) as \"RR Profit (AUD)\",  b.payment_type as \"Payment Method\",  array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\",  cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Acquisition Date\",  att.agency_type as \"Agency Categorisation\",  ap.name as \"Affiliate Profile\", b.points_earned as \"Points Earned\", b.paid_by_points as \"Points Used\", cast(cast(i.hold_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Held Date\", cast(cast(b.cancelled_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Hold Cancel Date\" from bookings b join itinerary i on b.itinerary_id = i.id join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  join affiliate_profile ap on b.affiliate_profile_id = ap.id  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h.\"EANHotelID\"  left outer join countrylist cl on h.\"Country\" = cl.\"CountryCode\" where b.status in (106) and b.profile_id = 1 and b.product_type_id = 1  /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/ order by b.id;"
				}
			},
			{
				"name" : "rr-bookings-cancel-held-us",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "02/01/2006"}]},
				"query": {
					"sql" : "SET timezone TO 'UTC'; select  b.id as \"ID\",  b.agency_id as \"agency id\",  a.name as \"Agency\",  b.user_id as \"AgentId\",   u.firstname || ' ' || u.lastname as \"Agent\",  b.booking_ref as \"Customer Ref\",  case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as \"itinerary_builder_code\",  p.name as \"Supplier\",  b.customer_name as \"Customer Name\",  h.\"Name\" as \"Hotel\",  h.\"Address1\" || ', ' || h.\"City\" || ', ' || coalesce(h.\"StateProvince\" || ', ', '') ||   coalesce(h.\"PostalCode\" || ', ', '') || h.\"Country\" as \"Destination\",  cl.\"CountryName\" as \"Country\",  replace(b.room_type, '\"', '') as \"Room Type\",  json_array_length(b.details::json->'rooms') as \"No. Rooms\",  (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as \"No. Guests\",  b.check_in as \"Check In\",  date_part('day', b.check_out - b.check_in) as \"No. Nights\",  array_to_json(array[b.details::json->'freeCancellation'])->>0 as \"Free Cancel\",  b.Total as \"Paid\",  case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as \"Breakfast\",  cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Booking Date\",  to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as \"bookingday\",  b.status as \"Status\",  b.provider_total as \"Our Cost (AUD)\",  b.Total as \"RR Revenue (AUD)\",  b.commission as \"Total Commission (EAN)\",  b.commission_payout as \"Agent Commission\",  case   when b.provider_id in (1, 5) then b.commission_rr   else 0  end as \"RR Commission\",  (b.commission_rr - b.points_earned*0.01) as \"RR Profit (AUD)\",  b.payment_type as \"Payment Method\",  array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\",  cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Acquisition Date\",  att.agency_type as \"Agency Categorisation\",  ap.name as \"Affiliate Profile\", b.points_earned as \"Points Earned\", b.paid_by_points as \"Points Used\", cast(cast(i.hold_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Held Date\", cast(cast(b.cancelled_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Hold Cancel Date\" from bookings b join itinerary i on b.itinerary_id = i.id join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  join affiliate_profile ap on b.affiliate_profile_id = ap.id  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h.\"EANHotelID\"  left outer join countrylist cl on h.\"Country\" = cl.\"CountryCode\" where b.status in (106) and b.profile_id = 2 and b.product_type_id = 1  /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/ order by b.id;"
				}
			},
			{
				"name" : "rr-bookings-defer-au",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "02/01/2006"}]},
				"query": {
					"sql_old" : "SET timezone TO 'UTC'; select  b.id as \"ID\",  b.agency_id as \"agency id\",  a.name as \"Agency\",  b.user_id as \"AgentId\",   u.firstname || ' ' || u.lastname as \"Agent\",  b.booking_ref as \"Customer Ref\",  case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as \"itinerary_builder_code\",  p.name as \"Supplier\",  b.customer_name as \"Customer Name\",  h.\"Name\" as \"Hotel\",  h.\"Address1\" || ', ' || h.\"City\" || ', ' || coalesce(h.\"StateProvince\" || ', ', '') ||   coalesce(h.\"PostalCode\" || ', ', '') || h.\"Country\" as \"Destination\",  cl.\"CountryName\" as \"Country\",  replace(b.room_type, '\"', '') as \"Room Type\",  json_array_length(b.details::json->'rooms') as \"No. Rooms\",  (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as \"No. Guests\",  b.check_in as \"Check In\",  date_part('day', b.check_out - b.check_in) as \"No. Nights\",  array_to_json(array[b.details::json->'freeCancellation'])->>0 as \"Free Cancel\",  b.Total as \"Paid\",  case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as \"Breakfast\",  cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Booking Date\",  to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as \"bookingday\",  b.status as \"Status\",  b.provider_total as \"Our Cost (AUD)\",  b.Total as \"RR Revenue (AUD)\",  b.commission as \"Total Commission (EAN)\",  b.commission_payout as \"Agent Commission\",  case   when b.provider_id in (1, 5) then b.commission_rr   else 0  end as \"RR Commission\",  (b.commission_rr - b.points_earned*0.01) as \"RR Profit (AUD)\",  b.payment_type as \"Payment Method\",  array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\",  cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Acquisition Date\",  att.agency_type as \"Agency Categorisation\",  ap.name as \"Affiliate Profile\", b.points_earned as \"Points Earned\", b.paid_by_points as \"Points Used\" from bookings b  join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  join affiliate_profile ap on b.affiliate_profile_id = ap.id  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h.\"EANHotelID\"  left outer join countrylist cl on h.\"Country\" = cl.\"CountryCode\" where b.status in (109) and b.profile_id = 1 and b.product_type_id = 1  /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/ order by b.id;",
					"sql" : "SET timezone TO 'UTC'; select  b.id as \"ID\",  b.agency_id as \"agency id\",  a.name as \"Agency\",  b.user_id as \"AgentId\",   u.firstname || ' ' || u.lastname as \"Agent\",  b.booking_ref as \"Customer Ref\",  case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as \"itinerary_builder_code\",  p.name as \"Supplier\",  b.customer_name as \"Customer Name\",  h.\"Name\" as \"Hotel\",  h.\"Address1\" || ', ' || h.\"City\" || ', ' || coalesce(h.\"StateProvince\" || ', ', '') ||   coalesce(h.\"PostalCode\" || ', ', '') || h.\"Country\" as \"Destination\",  cl.\"CountryName\" as \"Country\",  replace(b.room_type, '\"', '') as \"Room Type\",  json_array_length(b.details::json->'rooms') as \"No. Rooms\",  (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as \"No. Guests\",  b.check_in as \"Check In\",  date_part('day', b.check_out - b.check_in) as \"No. Nights\",  array_to_json(array[b.details::json->'freeCancellation'])->>0 as \"Free Cancel\",  b.Total as \"Paid\",  case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as \"Breakfast\",  cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Booking Date\",  to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as \"bookingday\",  b.status as \"Status\",  b.provider_total as \"Our Cost (AUD)\",  b.Total as \"RR Revenue (AUD)\",  b.commission as \"Total Commission (EAN)\",  b.commission_payout as \"Agent Commission\",  case   when b.provider_id in (1, 5) then b.commission_rr   else 0  end as \"RR Commission\",  (b.commission_rr - b.points_earned*0.01) as \"RR Profit (AUD)\",  b.payment_type as \"Payment Method\",  array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\",  cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Acquisition Date\",  att.agency_type as \"Agency Categorisation\",  ap.name as \"Affiliate Profile\", b.points_earned as \"Points Earned\", b.paid_by_points as \"Points Used\", i.cancellation_deadline - interval '4 DAY' as \"Future Payment Date\" from bookings b join itinerary i on b.itinerary_id = i.id join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  join affiliate_profile ap on b.affiliate_profile_id = ap.id  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h.\"EANHotelID\"  left outer join countrylist cl on h.\"Country\" = cl.\"CountryCode\" where b.status in (109) and b.profile_id = 1 and b.product_type_id = 1  /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/ order by b.id;"
				}
			},
			{
				"name" : "rr-bookings-defer-us",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "02/01/2006"}]},
				"query": {
					"sql" : "SET timezone TO 'UTC'; select  b.id as \"ID\",  b.agency_id as \"agency id\",  a.name as \"Agency\",  b.user_id as \"AgentId\",   u.firstname || ' ' || u.lastname as \"Agent\",  b.booking_ref as \"Customer Ref\",  case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as \"itinerary_builder_code\",  p.name as \"Supplier\",  b.customer_name as \"Customer Name\",  h.\"Name\" as \"Hotel\",  h.\"Address1\" || ', ' || h.\"City\" || ', ' || coalesce(h.\"StateProvince\" || ', ', '') ||   coalesce(h.\"PostalCode\" || ', ', '') || h.\"Country\" as \"Destination\",  cl.\"CountryName\" as \"Country\",  replace(b.room_type, '\"', '') as \"Room Type\",  json_array_length(b.details::json->'rooms') as \"No. Rooms\",  (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as \"No. Guests\",  b.check_in as \"Check In\",  date_part('day', b.check_out - b.check_in) as \"No. Nights\",  array_to_json(array[b.details::json->'freeCancellation'])->>0 as \"Free Cancel\",  b.Total as \"Paid\",  case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as \"Breakfast\",  cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Booking Date\",  to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as \"bookingday\",  b.status as \"Status\",  b.provider_total as \"Our Cost (AUD)\",  b.Total as \"RR Revenue (AUD)\",  b.commission as \"Total Commission (EAN)\",  b.commission_payout as \"Agent Commission\",  case   when b.provider_id in (1, 5) then b.commission_rr   else 0  end as \"RR Commission\",  (b.commission_rr - b.points_earned*0.01) as \"RR Profit (AUD)\",  b.payment_type as \"Payment Method\",  array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\",  cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Acquisition Date\",  att.agency_type as \"Agency Categorisation\",  ap.name as \"Affiliate Profile\", b.points_earned as \"Points Earned\", b.paid_by_points as \"Points Used\", i.cancellation_deadline - interval '4 DAY' as \"Future Payment Date\" from bookings b join itinerary i on b.itinerary_id = i.id join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  join affiliate_profile ap on b.affiliate_profile_id = ap.id  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h.\"EANHotelID\"  left outer join countrylist cl on h.\"Country\" = cl.\"CountryCode\" where b.status in (109) and b.profile_id = 2 and b.product_type_id = 1  /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/ order by b.id;"
				}
			},
			{
				"name" : "rr-bookings-cancel-au",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "02/01/2006"}]},
				"query": {
					"sql" : "SET timezone TO 'UTC'; select  b.id as \"ID\",  b.agency_id as \"agency id\",  a.name as \"Agency\",  b.user_id as \"AgentId\",   u.firstname || ' ' || u.lastname as \"Agent\",  b.booking_ref as \"Customer Ref\",  case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as \"itinerary_builder_code\",  p.name as \"Supplier\",  b.customer_name as \"Customer Name\",  h.\"Name\" as \"Hotel\",  h.\"Address1\" || ', ' || h.\"City\" || ', ' || coalesce(h.\"StateProvince\" || ', ', '') ||   coalesce(h.\"PostalCode\" || ', ', '') || h.\"Country\" as \"Destination\",  cl.\"CountryName\" as \"Country\",  replace(b.room_type, '\"', '') as \"Room Type\",  json_array_length(b.details::json->'rooms') as \"No. Rooms\",  (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as \"No. Guests\",  b.check_in as \"Check In\",  date_part('day', b.check_out - b.check_in) as \"No. Nights\",  array_to_json(array[b.details::json->'freeCancellation'])->>0 as \"Free Cancel\",  b.Total as \"Paid\",  case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as \"Breakfast\",  cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Booking Date\",  to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as \"bookingday\",  b.status as \"Status\",  b.provider_total as \"Our Cost (AUD)\",  b.Total as \"RR Revenue (AUD)\",  b.commission as \"Total Commission (EAN)\",  b.commission_payout as \"Agent Commission\",  case   when b.provider_id in (1, 5) then b.commission_rr   else 0  end as \"RR Commission\",  (b.commission_rr - b.points_earned*0.01) as \"RR Profit (AUD)\",  b.payment_type as \"Payment Method\",  array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\",  cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Acquisition Date\",  att.agency_type as \"Agency Categorisation\",  ap.name as \"Affiliate Profile\", b.points_earned as \"Points Earned\", b.paid_by_points as \"Points Used\", b.cancelled_at as \"Cancellation Date\", case when deferred_bookings.booking_id is null then 'N' else 'Y' end as OnceWasDeferred,case when held_bookings.booking_id is null then 'N' else 'Y' end as OnceWasHeld, case when ssb.booking_id is null then '' else ssb.paid_to_supplier::varchar(20) end as \"Aggregated Statement Total\"  from bookings b  join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  join affiliate_profile ap on b.affiliate_profile_id = ap.id  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h.\"EANHotelID\"  left outer join countrylist cl on h.\"Country\" = cl.\"CountryCode\" left outer join (select distinct object_id as booking_id from objecthistory where object_type_id = 1 and field_id = 1 and value = '109') deferred_bookings on b.id = deferred_bookings.booking_id left outer join (select distinct object_id as booking_id from objecthistory where object_type_id = 1 and field_id = 1 and value = '104') held_bookings on b.id = held_bookings.booking_id left outer join (select ssb.booking_id, sum(amount_paid) as paid_to_supplier from supplierstatementbooking ssb group by ssb.booking_id) ssb on b.id = ssb.booking_id where b.status in (10) and b.profile_id = 1 and b.product_type_id = 1  /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/ order by b.id;"
				}
			},
			{
				"name" : "rr-bookings-cancel-us",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05", "fields" : [{"name":"Check In", "dateFormat" : "02/01/2006"}]},
				"query": {
					"sql" : "SET timezone TO 'UTC'; select  b.id as \"ID\",  b.agency_id as \"agency id\",  a.name as \"Agency\",  b.user_id as \"AgentId\",   u.firstname || ' ' || u.lastname as \"Agent\",  b.booking_ref as \"Customer Ref\",  case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as \"itinerary_builder_code\",  p.name as \"Supplier\",  b.customer_name as \"Customer Name\",  h.\"Name\" as \"Hotel\",  h.\"Address1\" || ', ' || h.\"City\" || ', ' || coalesce(h.\"StateProvince\" || ', ', '') ||   coalesce(h.\"PostalCode\" || ', ', '') || h.\"Country\" as \"Destination\",  cl.\"CountryName\" as \"Country\",  replace(b.room_type, '\"', '') as \"Room Type\",  json_array_length(b.details::json->'rooms') as \"No. Rooms\",  (select sum(json_array_length(value::json->'guests')) from json_array_elements(b.details::json->'rooms')) as \"No. Guests\",  b.check_in as \"Check In\",  date_part('day', b.check_out - b.check_in) as \"No. Nights\",  array_to_json(array[b.details::json->'freeCancellation'])->>0 as \"Free Cancel\",  b.Total as \"Paid\",  case   when array_to_json(array[b.details::json->'roomBreakfast'])->>0 = 'true' then 'Yes'   else 'No'  end as \"Breakfast\",  cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Booking Date\",  to_char(cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT', 'day') as \"bookingday\",  b.status as \"Status\",  b.provider_total as \"Our Cost (AUD)\",  b.Total as \"RR Revenue (AUD)\",  b.commission as \"Total Commission (EAN)\",  b.commission_payout as \"Agent Commission\",  case   when b.provider_id in (1, 5) then b.commission_rr   else 0  end as \"RR Commission\",  (b.commission_rr - b.points_earned*0.01) as \"RR Profit (AUD)\",  b.payment_type as \"Payment Method\",  array_to_json(array[a.settings::json->'referral'])->>0 as \"Acquisition Source\",  cast(cast(a.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as \"Acquisition Date\",  att.agency_type as \"Agency Categorisation\",  ap.name as \"Affiliate Profile\", b.points_earned as \"Points Earned\", b.paid_by_points as \"Points Used\", b.cancelled_at as \"Cancellation Date\", case when deferred_bookings.booking_id is null then 'N' else 'Y' end as OnceWasDeferred,case when held_bookings.booking_id is null then 'N' else 'Y' end as OnceWasHeld, case when ssb.booking_id is null then '' else ssb.paid_to_supplier::varchar(20) end as \"Aggregated Statement Total\"  from bookings b  join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  join affiliate_profile ap on b.affiliate_profile_id = ap.id  left outer join agency_type att on a.agency_type_id = att.agency_type_id  join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h.\"EANHotelID\"  left outer join countrylist cl on h.\"Country\" = cl.\"CountryCode\" left outer join (select distinct object_id as booking_id from objecthistory where object_type_id = 1 and field_id = 1 and value = '109') deferred_bookings on b.id = deferred_bookings.booking_id left outer join (select distinct object_id as booking_id from objecthistory where object_type_id = 1 and field_id = 1 and value = '104') held_bookings on b.id = held_bookings.booking_id left outer join (select ssb.booking_id, sum(amount_paid) as paid_to_supplier from supplierstatementbooking ssb group by ssb.booking_id) ssb on b.id = ssb.booking_id where b.status in (10) and b.profile_id = 2 and b.product_type_id = 1  /*and b.check_out between '2017-05-31 14:00' and '2017-07-01 14:00'*/ order by b.id;"
				}
			},
			{
				"name" : "rr-loyalty-earning",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_loyalty_earning) + `"
				}
			},
			{
				"name" : "rr-loyalty-spending",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_loyalty_spending) + `"
				}
			},
			{
				"name" : "rr-loyalty-booking-marketing-spending",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_loyalty_booking_marketing_spending) + `"
				}
			},
			{
				"name" : "rr-transfers",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_transfers) + `"
				}
			},
			{
				"name" : "rr-transfers-held",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_transfers_held) + `"
				}
			},
			{
				"name" : "rr-transfers-cancelled",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_transfers_cancel) + `"
				}
			},
			{
				"name" : "rr-transfers-cancelled-held",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_transfers_cancel_held) + `"
				}
			},
			{
				"name" : "rr-tripadeal-hotel-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_tripadeal_hotel_bookings) + `"
				}
			},
			{
				"name" : "rr-tripadeal-transfer-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_tripadeal_transfer_bookings) + `"
				}
			},
			{
				"name" : "rr-tripadeal-all-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_tripadeal_all_bookings) + `"
				}
			},
			{
				"name" : "rr-tripadeal-itineraries",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_tripadeal_itineraries) + `"
				}
			},
			{
				"name" : "rr-etg-hotel-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_etg_hotel_bookings) + `"
				}
			},
			{
				"name" : "rr-etg-transfer-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_etg_transfer_bookings) + `"
				}
			},
			{
				"name" : "rr-etg-all-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_etg_all_bookings) + `"
				}
			},
			{
				"name" : "rr-etg-itineraries",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_etg_itineraries) + `"
				}
			},
			{
				"name" : "rr-orbit-hotel-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_orbit_hotel_bookings) + `"
				}
			},
			{
				"name" : "rr-orbit-transfer-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_orbit_transfer_bookings) + `"
				}
			},
			{
				"name" : "rr-orbit-all-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_orbit_all_bookings) + `"
				}
			},
			{
				"name" : "rr-orbit-itineraries",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_orbit_itineraries) + `"
				}
			},
			{
				"name" : "rr-ovc-hotel-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_ovc_hotel_bookings) + `"
				}
			},
			{
				"name" : "rr-ovc-transfer-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_ovc_transfer_bookings) + `"
				}
			},
			{
				"name" : "rr-ovc-all-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_ovc_all_bookings) + `"
				}
			},
			{
				"name" : "rr-ovc-itineraries",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_ovc_itineraries) + `"
				}
			},
			{
				"name" : "rr-westa-hotel-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_westa_hotel_bookings) + `"
				}
			},
			{
				"name" : "rr-westa-transfer-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_westa_transfer_bookings) + `"
				}
			},
			{
				"name" : "rr-westa-all-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_westa_all_bookings) + `"
				}
			},
			{
				"name" : "rr-westa-itineraries",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_westa_itineraries) + `"
				}
			},
			{
				"name" : "rr-travelmanager-hotel-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_travelmanager_hotel_bookings) + `"
				}
			},
			{
				"name" : "rr-travelmanager-transfer-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_travelmanager_transfer_bookings) + `"
				}
			},
			{
				"name" : "rr-travelmanager-all-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_travelmanager_all_bookings) + `"
				}
			},
			{
				"name" : "rr-travelmanager-itineraries",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_travelmanager_itineraries) + `"
				}
			},
			{
				"name" : "rr-mast-hotel-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_mast_hotel_bookings) + `"
				}
			},
			{
				"name" : "rr-mast-transfer-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_mast_transfer_bookings) + `"
				}
			},
			{
				"name" : "rr-mast-all-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_mast_all_bookings) + `"
				}
			},
			{
				"name" : "rr-mast-itineraries",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_mast_itineraries) + `"
				}
			},
			{
				"name" : "rr-supplierstatement-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_supplierstatement_bookings) + `"
				}
			},
			{
				"name" : "rr-supplierstatement-bookings-no-comments",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_supplierstatement_bookings_no_comments) + `"
				}
			},
			{
				"name" : "rr-supplierstatement-unmatchedbookingstatements",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_supplierstatement_unmatchedbookingstatements) + `"
				}
			},
			{
				"name" : "rr-refund-requests",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_refund_requests) + `"
				}
			},
			{
				"name" : "rr-transfers-agent-cancelled",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_transfers_agent_cancelled) + `"
				}
			},
			{
				"name" : "rr-refund-approval-queue",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(refund_approval_queue) + `"
				}
			},
			{
				"name" : "rr-refund_completed",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(refund_completed) + `"
				}
			},
			{
				"name" : "rr-agent_requested_cancellation_itineraries_free",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_agent_requested_cancellation_itineraries) + `"
				}
			},
			{
				"name" : "rr-report_agent_requested_cancellation_non_itineraries_free",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_agent_requested_cancellation_non_itineraries) + `"
				}
			},
			{
				"name" : "rr-report_dashboard_statuses",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_dashboard_statuses) + `"
				}
			},
			{
				"name" : "rr-report_attractions",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_attractions) + `"
				}
			},
			{
				"name" : "rr-report_quote_agency_all",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_agency_quotes_all) + `"
				}
			},
			{
				"name" : "rr-report_quote_agency_24h",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_agency_quotes_24h) + `"
				}
			},
			{
				"name" : "rr-report_quote_agency_7d",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_agency_quotes_7d) + `"
				}
			},
			{
				"name" : "rr-report_quote_shared_templates",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_shared_templates) + `"
				}
			},
			{
				"name" : "rr-report_quote_shared_templates_agency_level",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_shared_templates_agency_level) + `"
				}
			},
			{
				"name" : "rr-refund_log",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_refund_log) + `"
				}
			},
			{
				"name" : "rr-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05", "fields" : [{"name":"Check-In Date", "dateFormat" : "02/01/2006"}]},
				"query": {
					"sql" : "` + PrepareSqlStatement(report_bookings) + `"
				}
			},
			{
				"name" : "rr-future-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05", "fields" : [{"name":"Check-In Date", "dateFormat" : "02/01/2006"}]},
				"query": {
					"sql" : "` + PrepareSqlStatement(report_future_bookings) + `"
				}
			},
			{
				"name" : "rr-poa-bookings",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_poa_bookings) + `"
				}
			},
			{
				"name" : "rr-carhire",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_carhire) + `"
				}
			},
			{
				"name" : "reconcilation-fitruums",
				"settings" : { "dateFormat" : "02/01/2006 15:04:05" },
				"query": {
					"sql" : "` + PrepareSqlStatement(report_reconcilation_fitruums) + `"
				}
			}
		]
	}`
)

func PrepareSqlStatement(originalSql string) string {
	return utils.MultiReplaceAll(originalSql, []string{"\n", "\t", `"`}, []string{" ", " ", `\"`})
}

type ReportGeneratorConfiguration struct {
	Reports []*ReportConfiguration `json:"reports"`
}

type ReportConfiguration struct {
	Name     string          `json:"name"`
	Settings *ReportSettings `json:"settings"`
	Query    *ReportQuery    `json:"query"`
}

type ReportSettings struct {
	DateFormat string         `json:"dateFormat"`
	Fields     []*ReportField `json:"fields"`
}

type ReportField struct {
	Name       string `json:"name"`
	DateFormat string `json:"dateFormat"`
}

type ReportQuery struct {
	SqlStatement string `json:"sql"`
}

type IReportProcessor interface {
	Process(reportConfig *ReportConfiguration, report *repository.GenericReport, rowIndex int, row []interface{}) []interface{}
}

type IReportWriter interface {
	Write(reportConfig *ReportConfiguration, report *repository.GenericReport, rowIndex int, row []interface{})
	Flush()
}

type StringReportProcessor struct {
}

func NewStringReportProcessor() *StringReportProcessor {
	return &StringReportProcessor{}
}

func (m *StringReportProcessor) Process(reportConfig *ReportConfiguration, report *repository.GenericReport, rowIndex int, row []interface{}) []interface{} {

	items := []interface{}{}

	for columnIndex, c := range row {

		columnName := report.Columns[columnIndex]

		//fmt.Printf("%v \n", c)

		//"2006-01-02 15:04:05"  excel

		dateFormat := reportConfig.Settings.DateFormat

		for _, field := range reportConfig.Settings.Fields {
			if utils.StringsEqualIgnoreCase(field.Name, columnName) {
				dateFormat = field.DateFormat
			}
		}

		items = append(items, utils.ConvertString(dateFormat, c))
	}

	return items
}

type CsvReportWriter struct {
	Writer *csv.Writer
}

func NewCsvReportWriter(writer io.Writer) *CsvReportWriter {

	return &CsvReportWriter{Writer: csv.NewWriter(writer)}
}

func (m *CsvReportWriter) Write(reportConfig *ReportConfiguration, report *repository.GenericReport, rowIndex int, row []interface{}) {

	if rowIndex == 0 {
		m.Writer.Write(report.Columns)
	}

	m.Writer.Write(utils.ArrayInterfaceToString(row))
}

func (m *CsvReportWriter) Flush() {
	m.Writer.Flush()
}

type ExcelReportWriter struct {
	Writer io.Writer
	File   *excelize.File
}

func NewExcelReportWriter(writer io.Writer) *ExcelReportWriter {

	return &ExcelReportWriter{
		Writer: writer,
		File:   excelize.NewFile(),
	}
}

func (m *ExcelReportWriter) Write(reportConfig *ReportConfiguration, report *repository.GenericReport, rowIndex int, row []interface{}) {

	if rowIndex == 0 {
		for columnIndex, columnName := range report.Columns {
			m.File.SetCellValue("Sheet1", utils.GetExcelIndex(string('A'+columnIndex), 1), columnName)
		}
	}

	for columnIndex, columnName := range utils.ArrayInterfaceToString(row) {
		m.File.SetCellValue("Sheet1", utils.GetExcelIndex(string('A'+columnIndex), rowIndex+2), columnName)
	}
}

func (m *ExcelReportWriter) Flush() {
	m.File.WriteTo(m.Writer)
}
