package model

const (
	report_loyalty_earning string = `
select
	ag.profile_id,
	ag.id as agency_id,
	ag.name,
	u.id as agenct_id,
	u.firstname,u.lastname,u.email,
	sum(
		case
			when le.status = 1 then le.points
			else 0.0
		end
	) as active_points,
	sum(
		case
			when le.status = 2 then le.points
			else 0.0
		end
	) as pending_points,
	sum(
		case
			when b.id is null then le.points
			else 0.0
		end
	) as marketing_points,	
	sum(le.points) as total_points
from loyalty_earning le
	join agencies ag on le.agency_id = ag.id
	join users u on le.user_id = u.id
	left outer join bookings b on le.object_id = b.id
where le.status in (1,2) and (b.id is null or b.status = 5)
group by ag.profile_id, ag.id, ag.name, u.id,u.firstname,u.lastname,u.email
order by total_points desc
`

	report_loyalty_spending string = `
select
	ag.profile_id,
	ag.id as agency_id,
	ag.name,
	u.id as agenct_id,
	u.firstname,u.lastname,u.email,
	sum(
		case
			when b.check_out < now() then ut.amount
			else 0.0
		end
	) as stayed,
	sum(ut.amount) as total
from user_transaction ut
	join agencies ag on ut.agency_id = ag.id
	join users u on ut.user_id = u.id
	join bookings b on ut.object_id = b.id
where ut.transaction_type = 3 and ut.status = 1
group by ag.profile_id, ag.id, ag.name, u.id,u.firstname,u.lastname,u.email
order by total desc
`

	report_loyalty_booking_marketing_spending string = `
select
       u.firstname || ' ' || u.lastname as "Agent name",
       p.name as "Profile",
       u.id as "Agent ID",
       a.name as "Agency",
       ap.name as "Affilaite Profile",
       u.status as "Agent Status",
       (
           select coalesce(sum(le.points), 0.0)
           from loyalty_earning le
            join bookings b on le.object_id = b.id and b.status in (5,109)
           where u.id = le.user_id and le.agency_id = a.id and le.status in (1,2) and le.object_id != 0
           ) as "Total Points Earned from all bookings",
       (
           select coalesce(sum(le.points), 0.0)
           from loyalty_earning le
           where u.id = le.user_id and le.agency_id = a.id and le.status = 1 and le.object_id = 0
           ) as "Points ever earned from marketing bonus",
       (
           select coalesce(sum(ut.amount) * 100.0, 0.0)
           from user_transaction ut
           where ut.user_id = u.id and ut.agency_id = a.id and ut.status = 1 and ut.transaction_type = 3
           ) as "Points ever spent",
       (u.loyalty_amount_active + u.loyalty_amount_pending)*100.0 as "Points currently live (active plus pending) including marketing",
       (u.loyalty_amount_bonus_active + u.loyalty_amount_relocation_active)*100.0 as "Marketing points currently live"
from users u
    join agencies a on u.agency_id = a.id
    join profile p on a.profile_id = p.id
    join affiliate_profile ap on a.affiliate_profile_id = ap.id
`
)
