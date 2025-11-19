package model

const (
	report_future_bookings = `
select
       p.name as "Profile",
       pt.name as "Product",
       DATE_PART('year', b.from_date) || '-' || to_char(DATE_PART('month', b.from_date), 'FM09') as "Month",
       coalesce(b.num_bookings, 0) as "Num Bookings",
       coalesce(b.revenue, 0.0) as "Revenue",
       coalesce(b.profit, 0.0) as "Profit",
       coalesce(b.earned, 0.0) as "Earned"
from profile p
    cross join product_type pt
    left outer join
     (
         select d.from_date,
                d.to_date,
                b.profile_id,
                b.product_type_id,
                count(*) as num_bookings,
                sum(b.total) as revenue,
                sum(b.commission_rr) as profit,
                sum(b.points_earned * 0.01) as earned
         from (
                  select cast(DATE_PART('year', now()) || '-' || to_char(DATE_PART('month', now()), 'FM09') ||
                              '-01' as date) +
                         a.new_id * interval '1 month'       as from_date,
                         cast(DATE_PART('year', now()) || '-' || to_char(DATE_PART('month', now()), 'FM09') ||
                              '-01' as date) +
                         (a.new_id + 1) * interval '1 month' as to_date,
                         a.new_id
                  from (
                           select *
                           from generate_series(0, (select cast(DATE_PART('day', max(check_in) - now()) / 30 as int) + 1
                                                    from rpt_booking
                                                    where status in (5, 12, 14))) as new_id
                       ) a
              ) as d
                  join rpt_booking b on b.check_in >= d.from_date and b.check_in < d.to_date
         where b.status in (5, 12, 14)
         group by d.from_date,
                  d.to_date,
                  b.profile_id,
                  b.product_type_id
     ) b on p.id = b.profile_id and pt.id = b.product_type_id
 order by
          p.name, pt.name,
          b.from_date,
          b.to_date,
          b.profile_id,
          b.product_type_id
`
)
