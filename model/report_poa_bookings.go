package model

const (
	report_poa_bookings string = `
SET timezone TO 'UTC';
select
       b.id as booking_id,
       bs.name as booking_status,
       cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as payment_date,
       a.id as agency_id,
       a.name as agency_name,
       b.total as booking_total,
       coalesce(sum(pi.amount), 0.0) as invoice_total,
       case when sum(case when pi.id is null then 0 else 1 end) = 0 then 'NO' else 'YES' end as invoices
from bookings b
    join agencies a on b.agency_id = a.id
    left outer join bookingstatus bs on b.status = bs.id
    left outer join payable_invoice pi on b.id = pi.booking_id
where b.payment_type = 'poa'
group by b.id, bs.name, a.id, b.total, b.paid_at
order by b.id;
`
)
