package repository

import (
	"roomres/utils"
)

const Loyalty6NumbersReportSQLActivation = `
    select
        a.id,
        case
            when date_trunc('year', current_date) + interval '1 day' * (user_loyalty_activation_at::DATE - date_trunc('year', user_loyalty_activation_at)::DATE) >= current_date
            then date_trunc('year', current_date) + interval '1 day' * (user_loyalty_activation_at::DATE - date_trunc('year', user_loyalty_activation_at)::DATE) - interval '1 year'
            else date_trunc('year', current_date) + interval '1 day' * (user_loyalty_activation_at::DATE - date_trunc('year', user_loyalty_activation_at)::DATE)
        end as user_loyalty_activation_at_current,
        case
            when date_trunc('year', current_date) + interval '1 day' * (user_loyalty_activation_at::DATE - date_trunc('year', user_loyalty_activation_at)::DATE) >= current_date
            then date_trunc('year', current_date) + interval '1 day' * (user_loyalty_activation_at::DATE - date_trunc('year', user_loyalty_activation_at)::DATE)
            else date_trunc('year', current_date) + interval '1 day' * (user_loyalty_activation_at::DATE - date_trunc('year', user_loyalty_activation_at)::DATE) + interval '1 year'
        end as user_loyalty_activation_at_next,
        case
            when date_trunc('year', current_date) + interval '1 day' * (user_loyalty_activation_at::DATE - date_trunc('year', user_loyalty_activation_at)::DATE) >= current_date
            then date_trunc('year', current_date - interval '1 year') + interval '1 day' * (user_loyalty_activation_at::DATE - date_trunc('year', user_loyalty_activation_at)::DATE) - interval '1 year'
            else date_trunc('year', current_date - interval '1 year') + interval '1 day' * (user_loyalty_activation_at::DATE - date_trunc('year', user_loyalty_activation_at)::DATE)
        end as user_loyalty_activation_at_prev,
        a.user_loyalty_activation_at
    from (
            select
                case
                    when u.activated is null then
                        case
                            when a.loyalty_activated_at < u.created_at then u.created_at
                            else a.loyalty_activated_at
                            end
                    else
                        case
                            when a.loyalty_activated_at < u.activated then u.activated
                            else a.loyalty_activated_at
                            end
                end as user_loyalty_activation_at,
                a.loyalty_activated_at,
                u.activated,
                u.created_at,
                u.id,
                u.agency_id,
                a.profile_id
            from users u
                join agencies a on u.agency_id = a.id
            /*where u.status = 1 and a.status = 1*/
        ) a
`

var Loyalty6NumbersReportSQLActivation_Full = Loyalty6NumbersReportSQLActivation + ` <<activation_where_part>>`

var Loyalty6NumbersReportSQLBase = `
with users_activation as (` + Loyalty6NumbersReportSQLActivation_Full +
	`)
select
	t.user_loyalty_activation_at_current,
	t.user_loyalty_activation_at_next,
	t.user_loyalty_activation_at_prev,
    t.user_loyalty_activation_at,
	t.profile_id,
	t.agent_id,
	t.agent_email,
	t.agency_id,
	t.agency_name,
	t.previous_membership_year_bookings,
	t.current_membership_year_bookings,
	t.promotion_status,
	t.promotion_to_date,
	t.actual_status,
	t.behavioural_status,
	t.prev_year_behavioural_status, 
	t.current_year_behavioural_status,
	t.current_live_status,
	t.current_behavioural_status,
    t.bookings_to_next_tier,
	t.bookings_to_keep_current_tier,
	t.bookings_to_next_tier_deadline_from,
	t.bookings_to_next_tier_deadline_to,
	t.current_bookings_to_next_tier
from
(
	select
		m.user_loyalty_activation_at_current,
		m.user_loyalty_activation_at_next,
		m.user_loyalty_activation_at_prev,
        m.user_loyalty_activation_at,
        m.profile_id,
        m.agent_id,
        m.agent_email,
        m.agency_id,
        m.agency_name,
        m.previous_membership_year_bookings,
        m.current_membership_year_bookings,
        m.promotion_status,
		m.promotion_to_date,
        m.actual_status,
        m.behavioural_status,
		m.prev_year_behavioural_status, 
		m.current_year_behavioural_status,
        m.current_live_status,
		m.current_behavioural_status,
        case
            when ltl.id is null then 0
            else greatest(ltl.bookings_per_year - m.current_membership_year_bookings, 0)
        end as bookings_to_next_tier,
		greatest(ltl_current.bookings_per_year - m.current_membership_year_bookings, 0) as bookings_to_keep_current_tier,
		case
			when current_date > m.user_loyalty_activation_at_current then m.user_loyalty_activation_at_next
			else m.user_loyalty_activation_at_current
		end as bookings_to_next_tier_deadline_to,
		case
			when current_date > m.user_loyalty_activation_at_current then m.user_loyalty_activation_at_current
			else m.user_loyalty_activation_at_prev
		end as bookings_to_next_tier_deadline_from,
		m.current_bookings_to_next_tier
    from
    (
        select
            ua.user_loyalty_activation_at_current,
			ua.user_loyalty_activation_at_next,
            ua.user_loyalty_activation_at_prev,
            ua.user_loyalty_activation_at,
            a.profile_id as profile_id,
            u.id as agent_id,
            u.email as agent_email,
            a.id as agency_id,
            a.name as agency_name,
            user_statuses.previous_membership_year_bookings,
            user_statuses.current_membership_year_bookings,
            coalesce(promo.promo_tier_id, 1) as promotion_status,
			promo.promo_to_date as promotion_to_date,
            greatest(coalesce(promo.promo_tier_id, 1), greatest(user_statuses.prev_status, user_statuses.current_status)) as actual_status,
            greatest(user_statuses.prev_status, user_statuses.current_status) as behavioural_status,
			user_statuses.prev_status as prev_year_behavioural_status, 
			user_statuses.current_status as current_year_behavioural_status,
            u.loyalty_tier_level_id as current_live_status,
			u.behavioural_loyalty_tier_level_id as current_behavioural_status,
			u.bookings_to_next_tier as current_bookings_to_next_tier
        from users u
            join agencies a on u.agency_id = a.id
            join users_activation ua on u.id = ua.id
            left outer join (
				select user_id, promo_tier_id, promo_to_date, row_number() over (partition by user_id order by promo_tier_id desc) as promo_rn
				from user_loyalty_tier_promo
				where current_date between promo_from_date and promo_to_date
            ) promo on u.id = promo.user_id and promo.promo_rn = 1
            join (
                select
                    u.id,
                    coalesce(prev_bookings.booking_count, 0) as previous_membership_year_bookings,
                    coalesce(current_booking.booking_count, 0) as current_membership_year_bookings,
                    CASE
                        WHEN (coalesce(prev_bookings.booking_count, 0) > lt1.bookings_per_year AND coalesce(prev_bookings.booking_count, 0) < lt2.bookings_per_year) THEN lt1.tier_level
                        WHEN (coalesce(prev_bookings.booking_count, 0) >= lt2.bookings_per_year AND coalesce(prev_bookings.booking_count, 0) < lt3.bookings_per_year) THEN lt2.tier_level
                        when coalesce(prev_bookings.booking_count, 0) >= lt3.bookings_per_year then lt3.tier_level
                        else lt1.tier_level
                    END AS prev_status,
                    CASE
                        WHEN (coalesce(current_booking.booking_count, 0) > lt1.bookings_per_year AND coalesce(current_booking.booking_count, 0) < lt2.bookings_per_year) THEN lt1.tier_level
                        WHEN (coalesce(current_booking.booking_count, 0) >= lt2.bookings_per_year AND coalesce(current_booking.booking_count, 0) < lt3.bookings_per_year) THEN lt2.tier_level
                        when coalesce(current_booking.booking_count, 0) >= lt3.bookings_per_year then lt3.tier_level
                        else lt1.tier_level
                    END AS current_status
                from users u
                    join agencies a on u.agency_id = a.id
                    join loyalty_tier_level lt1 on a.profile_id = lt1.profile_id and lt1.tier_level = 1
                    join loyalty_tier_level lt2 on a.profile_id = lt2.profile_id and lt2.tier_level = 2
                    join loyalty_tier_level lt3 on a.profile_id = lt3.profile_id and lt3.tier_level = 3
                    left outer join (
                        SELECT
                          b.user_id,
                          COUNT(b.id) AS booking_count
                        FROM bookings b
                            join users_activation ua on b.user_id = ua.id
                        WHERE
                          b.product_type_id = 1
                          AND b.status in (5, 14)
                          AND (b.paid_at >= ua.user_loyalty_activation_at_prev
                          AND b.paid_at < ua.user_loyalty_activation_at_current)
                        GROUP BY b.user_id
                    ) prev_bookings on u.id = prev_bookings.user_id
                    left outer join (
                        SELECT
                          b.user_id,
                          COUNT(b.id) AS booking_count
                        FROM bookings b
                            join users_activation ua on b.user_id = ua.id
                        WHERE
                          b.product_type_id = 1
                          AND b.status in (5, 14)
                          AND (b.paid_at >= ua.user_loyalty_activation_at_current
                          AND b.paid_at < now())
                        GROUP BY b.user_id
                    ) current_booking  on u.id = current_booking.user_id
            ) user_statuses on u.id = user_statuses.id
        /*where u.status = 1 and a.status = 1*/
    ) m
    left outer join loyalty_tier_level ltl on m.profile_id = ltl.profile_id and (m.actual_status + 1) = ltl.tier_level
	join loyalty_tier_level ltl_current on m.profile_id = ltl_current.profile_id and m.actual_status = ltl_current.tier_level
) t
<<where_part>>
<<order_by>>
<<limit>>
`

var Loyalty6NumbersReportSQLBase_AllUsers string = utils.MultiReplaceAll(
	Loyalty6NumbersReportSQLBase,
	[]string{"<<where_part>>", "<<order_by>>", "<<limit>>", "<<activation_where_part>>"},
	[]string{"", "order by t.agent_id", "limit 50", ""},
)

var Loyalty6NumbersReportSQLBase_SingleUser string = utils.MultiReplaceAll(
	Loyalty6NumbersReportSQLBase,
	[]string{"<<where_part>>", "<<order_by>>", "<<limit>>", "<<activation_where_part>>"},
	[]string{"where t.agent_id = ?", "", "", "where a.id = ?"},
)

var Loyalty6NumbersReportSQLBase_Diff string = utils.MultiReplaceAll(
	Loyalty6NumbersReportSQLBase,
	[]string{"<<where_part>>", "<<order_by>>", "<<limit>>", "<<activation_where_part>>"},
	[]string{"where t.actual_status != t.current_live_status", "", "", ""},
)

var Loyalty6NumbersReportSQLBase_BehaviouralDiff string = utils.MultiReplaceAll(
	Loyalty6NumbersReportSQLBase,
	[]string{"<<where_part>>", "<<order_by>>", "<<limit>>", "<<activation_where_part>>"},
	[]string{"where t.behavioural_status != t.current_behavioural_status", "", "", ""},
)

var Loyalty6NumbersReportSQLBase_BookingsToNextTierDiff string = utils.MultiReplaceAll(
	Loyalty6NumbersReportSQLBase,
	[]string{"<<where_part>>", "<<order_by>>", "<<limit>>", "<<activation_where_part>>"},
	[]string{"where t.bookings_to_next_tier != t.current_bookings_to_next_tier", "", "", ""},
)

var Loyalty6NumbersReportSQLActivation_Full_SingleAgent string = utils.MultiReplaceAll(
	Loyalty6NumbersReportSQLActivation_Full,
	[]string{"<<activation_where_part>>"},
	[]string{"where a.id = ?"},
)
