package model

import "roomres/repository"

const (
	report_zoho_agents string = `
select  
    case
        when a.profile_id = 1 then 'AU'
        when a.profile_id = 2 then 'US'
        when a.profile_id = 3 then 'NZ'
        when a.profile_id = 4 then 'IN'
        else ''
    end as "Country Profile",
    a.id as "Agency ID",
    u.id as "Agent ID",
    a.name as "Agency Name",
    a.status as "Agency Status",
    u.firstname as "Agent First Name",
    u.lastname as "Agent Second Name",
    u.status as "Agent Satus",
    u.email as "Agent email",
    a.created_at as "Agency Sign-Up Date",
    u.created_at as "Agent Sign-Up Date",
    array_to_json(array[a.settings::json->'referral'])->>0 as "Acquiring Source",
    u.role as "Agent Type",
    u.quotes_created_p24h as "Itinerary Quotes Created P24H",
    u.quotes_created_ever as "Itinerary Quotes Created Ever"
from users u
    join agencies a on u.agency_id = a.id
where a.status != 10 and u.status in (1,10) and u.updated_at > (now() - interval '7 day')
order by u.updated_at
`

	report_zoho_agents_all string = `
select
    case
        when a.profile_id = 1 then 'AU'
        when a.profile_id = 2 then 'US'
        when a.profile_id = 3 then 'NZ'
        when a.profile_id = 4 then 'IN'
        else ''
    end as "Country Profile",
    a.id as "Agency ID",
    u.id as "Agent ID",
    a.name as "Agency Name",
    a.status as "Agency Status",
    u.firstname as "Agent First Name",
    u.lastname as "Agent Second Name",
    u.status as "Agent Satus",
    u.email as "Agent email",
    u.created_at as "Agent Sign-Up Date",
    a.created_at as "Agency Sign-Up Date",
    a.referral as "Acquiring Source",
    u.role as "Agent Type",
    u.quotes_created_p24h as "Itinerary Quotes Created P24H",
    u.quotes_created_ever as "Itinerary Quotes Created Ever",
	u.updated_at as "Last Modified Date"
from users u
    join
     (
         select
                a.id,
                a.profile_id,
                a.name,
                a.status,
                a.created_at,
                array_to_json(array[a.settings::json->'referral'])->>0 as referral
         from agencies a
         where a.status != 10
         order by a.id
     )  a on u.agency_id = a.id
where u.status in (1,10)
`
	Report_zoho_agents_all_extend string = `
    select
    case
        when a.profile_id = 1 then 'AU'
        when a.profile_id = 2 then 'US'
        else ''
    end as "Country Profile",
    a.id as "Agency ID",
    u.id as "Agent ID",
    a.name as "Agency Name",
    a.status as "Agency Status",
    u.firstname as "Agent First Name",
    u.lastname as "Agent Second Name",
    u.status as "Agent Satus",
    u.email as "Agent email",
    u.created_at as "Agent Sign-Up Date",
    a.created_at as "Agency Sign-Up Date",
    a.referral as "Acquiring Source",
    u.role as "Agent Type",
    u.quotes_created_p24h as "Itinerary Quotes Created P24H",
    u.quotes_created_ever as "Itinerary Quotes Created Ever",
	u.updated_at as "Last Modified Date",
	coalesce(us.last30days_searches, 0) as "Past 30 Day Searches",
	coalesce(us.last30days_hotelbookings, 0) as "Past 30 Day Hotel Bookings",
	coalesce(us.last30days_transferbookings, 0) as "Past 30 Day Transfer Bookings",
	coalesce(us.last30days_attractionbookings, 0) as "Past 30 Day Attraction Bookings",
	coalesce(us.last30days_carrentalbookings, 0) as "Past 30 Day Car Rental Bookings",
	coalesce(us.last30days_quotes, 0) as "Past 30 Day Quotes Created",
	case
		when u.loyalty_tier_level_id = 1 then 'Silver'
		when u.loyalty_tier_level_id = 2 then 'Gold'
		when u.loyalty_tier_level_id = 3 then 'Platinum'
		else ''
	end as "Current Loyalty Tier",
	u.bookings_to_next_tier as "Bookings to next Tier",
	/*case
		when a.loyalty_activated_at is null then null
		when a.loyalty_activated_at < u.created_at then u.created_at
		when a.loyalty_activated_at >= u.created_at then a.loyalty_activated_at
		else null
	end as "Loyalty Join Date",*/
	activations.user_loyalty_activation_at as "Loyalty Join Date", 
	(
	   select coalesce(sum(le.points), 0.0)
	   from loyalty_earning le
	   join bookings b on le.object_id = b.id and b.status in (5,109) and b.paid_at > date_trunc('month', now())
	   where u.id = le.user_id and le.agency_id = a.id and le.status in (1,2) and le.object_id != 0
	) as "Points Earned from bookings made this month",
	(select coalesce(sum(ut.amount) * 100.0, 0.0)
    from user_transaction ut
    join bookings b on ut.object_id = b.id
    where ut.user_id = u.id and ut.agency_id = a.id and ut.status = 1 and ut.transaction_type = 3 and b.check_in < current_date) as "Points ever spent (Checked-in)",
	(select coalesce(sum(ut.amount) * 100.0, 0.0)
	from user_transaction ut
	join bookings b on ut.object_id = b.id
	where ut.user_id = u.id and ut.agency_id = a.id and ut.status = 1 and ut.transaction_type = 3 and b.check_in >= current_date) as "Points ever spent (Future check-in)",
	DATE_PART('day', current_date::timestamp - us.last_search_at)::integer as "Days since last search",
	u.days_since_last_booking as "Days since last booking",
	u.total_number_of_bookings as "Total Bookings Since Joining",
	0 as "Total Searches Since Joining",
	u.total_revenue as "Total Revenue Since Joining",
	u.total_profit as "Total Profit Value Since Joining",
	0.0 as "Past 30 Days Total Spend",
	0.0 as "Past 30 Days Total Profit",
	u.loyalty_amount_active as "Rewards Available to Spend",
	u.loyalty_amount_pending as "Rewards Pending",
	to_char(coalesce(u.loyalty_tier_level_date, a.loyalty_activated_at, u.created_at) + interval '1 year', 'yyyy-mm-dd')  as "Date by when bookings to be made for next tier",
    a.affiliate_profile_id as "Affiliate Profile ID",
    ap.name as "Affiliate Profile Name",
	case
		when u.behavioural_loyalty_tier_level_id = 1 then 'Silver'
		when u.behavioural_loyalty_tier_level_id = 2 then 'Gold'
		when u.behavioural_loyalty_tier_level_id = 3 then 'Platinum'
		else ''
	end as "Behavioural Status"
from users u
	join ( ` + repository.Loyalty6NumbersReportSQLActivation + ` ) activations on u.id = activations.id  
    join
     (
         select
                a.id,
                a.profile_id,
                a.affiliate_profile_id,
                a.name,
                a.status,
                a.created_at,
                a.loyalty_activated_at,
                array_to_json(array[a.settings::json->'referral'])->>0 as referral
         from agencies a
         where a.status != 10
         order by a.id
     )  a on u.agency_id = a.id
    join affiliate_profile ap on a.affiliate_profile_id = ap.id
     left outer join users_stats us on u.id = us.user_id
where u.status in (1,10)
`

	Report_zoho_agents_all_extend_moddate string = `
    select
    case
        when a.profile_id = 1 then 'AU'
        when a.profile_id = 2 then 'US'
        else ''
    end as "Country Profile",
    a.id as "Agency ID",
    u.id as "Agent ID",
    a.name as "Agency Name",
    a.status as "Agency Status",
    u.firstname as "Agent First Name",
    u.lastname as "Agent Second Name",
    u.status as "Agent Satus",
    u.email as "Agent email",
    u.created_at as "Agent Sign-Up Date",
    a.created_at as "Agency Sign-Up Date",
    a.referral as "Acquiring Source",
    u.role as "Agent Type",
    u.quotes_created_p24h as "Itinerary Quotes Created P24H",
    u.quotes_created_ever as "Itinerary Quotes Created Ever",
	case 
		when u.status = 1 and cast(TO_CHAR(NOW(), 'HH24') as int) % 8 = u.id % 8 then cast(TO_CHAR(NOW():: DATE, 'YYYY-MM-DD') as date) + 2 * interval '1 hour' 
		else u.updated_at 
	end as "Last Modified Date",
	coalesce(us.last30days_searches, 0) as "Past 30 Day Searches",
	coalesce(us.last30days_hotelbookings, 0) as "Past 30 Day Hotel Bookings",
	coalesce(us.last30days_transferbookings, 0) as "Past 30 Day Transfer Bookings",
	coalesce(us.last30days_attractionbookings, 0) as "Past 30 Day Attraction Bookings",
	coalesce(us.last30days_carrentalbookings, 0) as "Past 30 Day Car Rental Bookings",
	coalesce(us.last30days_quotes, 0) as "Past 30 Day Quotes Created",
	case
		when u.loyalty_tier_level_id = 1 then 'Silver'
		when u.loyalty_tier_level_id = 2 then 'Gold'
		when u.loyalty_tier_level_id = 3 then 'Platinum'
		else ''
	end as "Current Loyalty Tier",
	u.bookings_to_next_tier as "Bookings to next Tier",
	/*case
		when a.loyalty_activated_at is null then null
		when a.loyalty_activated_at < u.created_at then u.created_at
		when a.loyalty_activated_at >= u.created_at then a.loyalty_activated_at
		else null
	end as "Loyalty Join Date",*/
	activations.user_loyalty_activation_at as "Loyalty Join Date", 
	(
	   select coalesce(sum(le.points), 0.0)
	   from loyalty_earning le
	   join bookings b on le.object_id = b.id and b.status in (5,109) and b.paid_at > date_trunc('month', now())
	   where u.id = le.user_id and le.agency_id = a.id and le.status in (1,2) and le.object_id != 0
	) as "Points Earned from bookings made this month",
	(select coalesce(sum(ut.amount) * 100.0, 0.0)
    from user_transaction ut
    join bookings b on ut.object_id = b.id
    where ut.user_id = u.id and ut.agency_id = a.id and ut.status = 1 and ut.transaction_type = 3 and b.check_in < current_date) as "Points ever spent (Checked-in)",
	(select coalesce(sum(ut.amount) * 100.0, 0.0)
	from user_transaction ut
	join bookings b on ut.object_id = b.id
	where ut.user_id = u.id and ut.agency_id = a.id and ut.status = 1 and ut.transaction_type = 3 and b.check_in >= current_date) as "Points ever spent (Future check-in)",
	DATE_PART('day', current_date::timestamp - us.last_search_at)::integer as "Days since last search",
	u.days_since_last_booking as "Days since last booking",
	u.total_number_of_bookings as "Total Bookings Since Joining",
	0 as "Total Searches Since Joining",
	u.total_revenue as "Total Revenue Since Joining",
	u.total_profit as "Total Profit Value Since Joining",
	0.0 as "Past 30 Days Total Spend",
	0.0 as "Past 30 Days Total Profit",
	u.loyalty_amount_active as "Rewards Available to Spend",
	u.loyalty_amount_pending as "Rewards Pending",
	to_char(coalesce(u.loyalty_tier_level_date, a.loyalty_activated_at, u.created_at) + interval '1 year', 'yyyy-mm-dd')  as "Date by when bookings to be made for next tier",
    a.affiliate_profile_id as "Affiliate Profile ID",
    ap.name as "Affiliate Profile Name",
	case
		when u.behavioural_loyalty_tier_level_id = 1 then 'Silver'
		when u.behavioural_loyalty_tier_level_id = 2 then 'Gold'
		when u.behavioural_loyalty_tier_level_id = 3 then 'Platinum'
		else ''
	end as "Behavioural Status"
from users u
	join ( ` + repository.Loyalty6NumbersReportSQLActivation + ` ) activations on u.id = activations.id  
    join
     (
         select
                a.id,
                a.profile_id,
                a.affiliate_profile_id,
                a.name,
                a.status,
                a.created_at,
                a.loyalty_activated_at,
                array_to_json(array[a.settings::json->'referral'])->>0 as referral
         from agencies a
         where a.status != 10
         order by a.id
     )  a on u.agency_id = a.id
    join affiliate_profile ap on a.affiliate_profile_id = ap.id
     left outer join users_stats us on u.id = us.user_id
where u.status in (1,10)
`
)
