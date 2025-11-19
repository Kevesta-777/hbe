package model

import "roomres/utils"

const (

	report_agency_quotes_base string = `
select 
	a.profile_id, 
	a.id, 
	a.name, 
	i.code, 
	array_to_json(array[iq.quota_details::json->'PackageName'])->>0 as package_name, 
	iq.created_at as quote_date, 
	sum(iq.customer_views) as customer_views, 
	sum(iq.customer_likes) as customer_likes
from itinerary i
	join itinerary_quota iq on i.id = iq.itinerary_id
	join agencies a on i.agency_id = a.id
where i.status != 114 and iq.is_default and i.agency_id = iq.agency_id
<<created_at_condition>>
group by a.profile_id, a.id, a.name, i.code, array_to_json(array[iq.quota_details::json->'PackageName'])->>0, iq.created_at
order by a.profile_id, a.id, a.name, i.code
`
)

var (

	report_agency_quotes_all string = utils.MultiReplace(report_agency_quotes_base, "<<created_at_condition>>", "")

	report_agency_quotes_24h string = utils.MultiReplace(report_agency_quotes_base, "<<created_at_condition>>", " and iq.created_at > (now() - interval '1 day') ")

	report_agency_quotes_7d string = utils.MultiReplace(report_agency_quotes_base, "<<created_at_condition>>", " and iq.created_at > (now() - interval '7 day') ")
)


const (

	report_shared_templates string = `
select 
	a.profile_id, 
	a.id, 
	a.name, 
	i.code, 
	sum(iq.customer_views) as customer_views, 
	sum(iq.customer_likes) as customer_likes
from itinerary i
	join itinerary_quota iq on i.id = iq.itinerary_id
	join agencies a on i.agency_id = a.id
where i.status = 113 and i.agency_id = 6554 and iq.is_default and i.agency_id != iq.agency_id
group by a.profile_id, a.id, a.name, i.code
order by a.profile_id, a.id, a.name, i.code
`

	report_shared_templates_agency_level string = `
select
	a.profile_id, a.id, a.name, i.code, 
	array_to_json(array[iq.quota_details::json->'PackageName'])->>0 as package_name, 
	iq.created_at as quote_date, 
	sum(iq.customer_views) as customer_views, sum(iq.customer_likes) as customer_likes
from itinerary i
	join itinerary_quota iq on i.id = iq.itinerary_id
	join agencies a on iq.agency_id = a.id
where i.status = 113 and i.agency_id = 6554 and iq.is_default and i.agency_id != iq.agency_id
group by a.profile_id, a.id, a.name, i.code, a.profile_id, a.id, a.name, i.code, array_to_json(array[iq.quota_details::json->'PackageName'])->>0, iq.created_at
having sum(iq.customer_views)  > 0
order by a.profile_id, a.id, a.name, i.code
`
)
