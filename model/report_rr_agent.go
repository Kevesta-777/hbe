package model

const (
	report_rr_agents string = `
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
    /*array_to_json(array[a.settings::json->'referral'])->>0*/ '' as "Acquiring Source",
    u.role as "Agent Type",
    ap.name as "Affiliate Profile",
    u.loyalty_amount_active as "Loyalty Amount Active",
    u.loyalty_amount_pending as "Loyalty Amount Pending",
    us.last_search_at as "Last Search Date",
    coalesce(sg.name, '') as "Parameters Test Group"
from users u
    join agencies a on u.agency_id = a.id
    join affiliate_profile ap on a.affiliate_profile_id = ap.id
    left outer join (
        select sau.agency_id, sau.user_id, sau.strategygroup_id
        from strategygroup_agency_user sau
            join strategygroup sg on sau.strategygroup_id = sg.id
            join strategy s on sg.strategy_id = s.id
        where s.type_id = 2 and sau.status = 1 and sau.user_id = 0
    ) sg1 on a.id = sg1.agency_id
    left outer join strategygroup sg on sg1.strategygroup_id = sg.id
    left outer join users_stats us on u.id = us.user_id
where a.status != 10 and u.status = 1
order by a.name
`

	report_rr_agents_all string = `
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
    /*array_to_json(array[a.settings::json->'referral'])->>0*/ '' as "Acquiring Source",
    u.role as "Agent Type",
    ap.name as "Affiliate Profile",
    u.loyalty_amount_active as "Loyalty Amount Active",
    u.loyalty_amount_pending as "Loyalty Amount Pending",
    us.last_search_at as "Last Search Date",
    coalesce(sg.name, '') as "Parameters Test Group"
from users u
    join agencies a on u.agency_id = a.id
    join affiliate_profile ap on a.affiliate_profile_id = ap.id
    left outer join (
        select sau.agency_id, sau.user_id, sau.strategygroup_id
        from strategygroup_agency_user sau
            join strategygroup sg on sau.strategygroup_id = sg.id
            join strategy s on sg.strategy_id = s.id
        where s.type_id = 2 and sau.status = 1 and sau.user_id = 0
    ) sg1 on a.id = sg1.agency_id
    left outer join strategygroup sg on sg1.strategygroup_id = sg.id
    left outer join users_stats us on u.id = us.user_id
order by a.name
`
)
