package model

const (
	report_supplierstatement_bookings string = `
SET timezone TO 'UTC';
select
	ssb.booking_id as "Booking Id",	
	p.name as "Supplier Statement Bookings",
	b.booking_ref as "Customer Ref",
	b.check_in as "Check In",
	b.provider_total as "Our Cost",
	ssb.paid_to_supplier as "Paid To Supplier",
	case
		when b.status = 0 then 'New'
		when b.status = 12 then 'Agent Requested Cancellation'
		when b.status = 100 then 'Booking Itinerary Draft'
		when b.status = 101 then 'Booking Itinerary Deleted'
		when b.status = 102 then 'Booking Itinerary Unavailable'
		when b.status = 103 then 'Booking Itinerary Draft Expired'
		when b.status = 10 then 'Cancelled'
		when b.status = 106 then 'Held-Cancelled'
		when b.status = 5 then 'Confirmed'
		when b.status = 109 then 'Deferred-Confirmed'
		when b.status = 104 then 'Held'
		when b.status = 7 then 'Failed'
		when b.status = 14 then 'Cancelled with Charges'
		else b.status::varchar(20)
	end as "Status",
	cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEST' as "Booking Date",
	b.total as "Total Revenue",
	ssb.paid_to_supplier - b.provider_total as "Payment Variance",
	pr.currency_code as "Booking Currency",
	case when b.id is null then '' else array_to_json(array[b.details::json->'notes'])->>0 end as "Comments"
from
(
select 
	ssb.booking_id,
	sum(amount_paid) as paid_to_supplier
from supplierstatementbooking ssb
group by ssb.booking_id
) ssb
left outer join bookings b on ssb.booking_id = b.id
left outer join profile pr on b.profile_id = pr.id
left outer join providers p on b.provider_id = p.id
order by ssb.booking_id;
`
	/* exactly the same as report_supplierstatement_bookings  except no Comments field */
	report_supplierstatement_bookings_no_comments string = `
SET timezone TO 'UTC';
select
	ssb.booking_id as "Booking Id",	
	p.name as "Supplier Statement Bookings",
	b.booking_ref as "Customer Ref",
	b.check_in as "Check In",
	b.provider_total as "Our Cost",
	ssb.paid_to_supplier as "Paid To Supplier",
	case
		when b.status = 0 then 'New'
		when b.status = 12 then 'Agent Requested Cancellation'
		when b.status = 100 then 'Booking Itinerary Draft'
		when b.status = 101 then 'Booking Itinerary Deleted'
		when b.status = 102 then 'Booking Itinerary Unavailable'
		when b.status = 103 then 'Booking Itinerary Draft Expired'
		when b.status = 10 then 'Cancelled'
		when b.status = 106 then 'Held-Cancelled'
		when b.status = 5 then 'Confirmed'
		when b.status = 109 then 'Deferred-Confirmed'
		when b.status = 104 then 'Held'
		when b.status = 7 then 'Failed'
		when b.status = 14 then 'Cancelled with Charges'
		else b.status::varchar(20)
	end as "Status",
	cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEST' as "Booking Date",
	b.total as "Total Revenue",
	ssb.paid_to_supplier - b.provider_total as "Payment Variance",
	pr.currency_code as "Booking Currency"
from
(
select 
	ssb.booking_id,
	sum(amount_paid) as paid_to_supplier
from supplierstatementbooking ssb
group by ssb.booking_id
) ssb
left outer join bookings b on ssb.booking_id = b.id
left outer join profile pr on b.profile_id = pr.id
left outer join providers p on b.provider_id = p.id
order by ssb.booking_id;
`

	report_supplierstatement_unmatchedbookingstatements string = `
select ss.statement_ref as "Statement Reference", ssb.supplier_ref as "Customer Ref", ssb.amount_paid  as "Paid To Supplier"
from supplierstatement ss
	join supplierstatementbooking ssb on ss.id = ssb.supplierstatement_id
	left outer join bookings b on ssb.booking_id = b.id
where b.id is null
`
)
