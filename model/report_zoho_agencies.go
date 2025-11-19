package model

const (
	report_zoho_agencies_all string = `
select 
    a.id as "Agency ID", 
    a.name as "Agency Name", 
    created_at as "Acquisition Date", 
    case  
        when profile_id = 1 then 'AU'  
        when profile_id = 2 then 'US'  
        when profile_id = 3 then 'NZ'  
        when profile_id = 4 then 'IN'  
        else '' 
    end as "Country Profile", 
    array_to_json(array[a.settings::json->'referral'])->>0 as "Acquisition Source", 
    att.agency_type as "Agency Type", 
    ap.name as "Agency Profile" ,
    a.updated_at as "Last Modified Date",
    coalesce(a_s.territory, '') as "Territory",
    coalesce(s.state, a.state, '') as "State",
    a.phone as "Telephone Number",
	a.status as "Agency Status"
from agencies a
    join profile p on a.profile_id = p.id
    left outer join agency_type att on a.agency_type_id = att.agency_type_id
    left outer join acquisitionsource a_s on array_to_json(array[a.settings::json->'referral'])->>0 = a_s.name
    join affiliate_profile ap on a.affiliate_profile_id = ap.id
    left outer join a_state s on lower(p.name) = s.country_code and upper(a.state) = s.state_code
where a.status in (1, 10)
`
)
