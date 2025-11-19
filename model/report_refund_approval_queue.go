package model

import "fmt"

const (
	refunds_query_template string = `
SET timezone TO 'UTC';
select  
	r.id as refund_id,
	r.type,
	r.booking_id,
	b.booking_ref as "Supplier Confirmation Number",
	b.check_in as "Check In",
	a.name as "Agency",
	b.status,
	p.name as "Supplier",
	b.provider_total as "Our Cost",
	b.total as "RR Revenue",
	case when b.provider_id in (1,5,18,19) then cast(b.commission as varchar(20)) else 'N/A' end as "Total Commission (EAN)",
	b.commission_payout as "Agent Commission",
	case when b.provider_id in (1,5,18,19) then cast(b.commission_rr as varchar(20)) else 'N/A' end as "RR Commission",
	b.commission_rr as "RR Profit",
	array_to_json(array[b.details::json->'cancelPolicies'])->>0 as "Cancel Policy",
	case when not b.paid_at is null then cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEST' else cast(cast(b.created_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEST' end as "Booking Date",
	cast(cast(b.cancelled_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEST' as "Cancel Date",
	array_to_json(array[b.details::json->'notes'])->>0 as "Comment",
		b.payment_type as payment_method,	
		b.cc_provider as cc_provider,
    case when bsi.booking_id is null then '' else cast(bsi.supplier_total as varchar(30)) end "Supplier Total",
    case when bsi.booking_id is null then '' else bsi.supplier_status end "Supplier Status"            	
from refunds r
	join bookings b on r.booking_id = b.id
	join agencies a on b.agency_id = a.id
	join providers p on b.provider_id = p.id
    left outer join bookingsupplierinfo bsi on b.id = bsi.booking_id
where r.status = %d;
`
)

var (
	refund_approval_queue = fmt.Sprintf(refunds_query_template, 0)
	refund_completed = fmt.Sprintf(refunds_query_template, 1)
)

