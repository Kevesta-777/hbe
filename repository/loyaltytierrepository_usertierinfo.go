package repository

func (m *LoyaltyTierRepository) ListUserTierInfo() []*UserTierInfo {

	ormDb := m.GetConnection()

	var items []*UserTierInfo

	ormDb.Raw(`
select
    a.agency_id,
    a.id,
    agency.profile_id,
    u.loyalty_tier_level_id,
    u.bookings_to_next_tier,
    a.user_loyalty_anniversary_at,
    sum(
        case
            when b.paid_at >= a.user_loyalty_anniversary_at - interval '1 year' and b.paid_at < a.user_loyalty_anniversary_at then coalesce(la.tier_acceleration_per_booking, 1)
            else 0
        end) as previous_period_bookings,
    sum(
        case
            when b.paid_at >= a.user_loyalty_anniversary_at and b.paid_at < now() then coalesce(la.tier_acceleration_per_booking, 1)
            else 0
        end) as current_period_bookings,
    sum(
        case
            when b.paid_at >= a.user_loyalty_anniversary_at - interval '1 year' and b.paid_at < a.user_loyalty_anniversary_at then 1
            else 0
        end) as previous_period_bookings_raw,
    sum(
        case
            when b.paid_at >= a.user_loyalty_anniversary_at and b.paid_at < now() then 1
            else 0
        end) as current_period_bookings_raw
from bookings b
    left outer join loyalty_acceleration la on b.profile_id = la.profile_id and b.paid_at between la.date_start and la.date_end
    join users u on u.id = b.user_id
    join agencies agency on u.agency_id = agency.id
    join
     (
         select q.id,
                q.agency_id,
                q.user_loyalty_activation_at,
                date_part('year', now()) - date_part('year', q.user_loyalty_activation_at),
                q.user_loyalty_activation_at +
                (date_part('year', now()) - date_part('year', q.user_loyalty_activation_at)) *
                interval '1 year' as user_loyalty_anniversary_at
         from (
                  select case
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
                         u.agency_id
                  from users u
                           join agencies a on u.agency_id = a.id
                  where u.status = 1
                    and a.status = 1
              ) q
     ) a on b.agency_id =  a.agency_id and b.user_id = a.id
where b.product_type_id = 1 and b.status = 5
group by a.agency_id,
    a.id, a.user_loyalty_anniversary_at,
    u.loyalty_tier_level_id, u.bookings_to_next_tier,
    agency.profile_id

union all

select
    a.agency_id,
    a.id,
    agency.profile_id,
    u.loyalty_tier_level_id,
    u.bookings_to_next_tier,
    a.user_loyalty_anniversary_at,
    0 as previous_period_bookings,
    0 as current_period_bookings,
    0 as previous_period_bookings_raw,
    0 as current_period_bookings_raw
from users u
    join agencies agency on u.agency_id = agency.id
    join
     (
         select q.id,
                q.agency_id,
                q.user_loyalty_activation_at,
                date_part('year', now()) - date_part('year', q.user_loyalty_activation_at),
                q.user_loyalty_activation_at +
                (date_part('year', now()) - date_part('year', q.user_loyalty_activation_at)) *
                interval '1 year' as user_loyalty_anniversary_at
         from (
                  select case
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
                         u.agency_id
                  from users u
                           join agencies a on u.agency_id = a.id
                  where u.status = 1
                    and a.status = 1
              ) q
     ) a on u.agency_id = a.agency_id and u.id = a.id
    left outer join bookings b on u.id = b.user_id and agency.id = b.agency_id
where b.id is null
	`).Find(&items)

	return items
}
