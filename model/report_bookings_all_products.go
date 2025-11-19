package model

const (
	report_bookings string = `
select
    b.id as "Booking ID",
    case when i.code is null then '' else i.code  end as "Itinerary ID",
    p.name as "Profile",
    pt.name as "Product Type",
    pr.name as "Supplier",
    esn.name as "Status Name",
    b.created_at as "Booking Date",
    b.check_in as "Check-In Date",
    cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as "Payment Date",
    i.hold_at as "Held Date",
    b.cancelled_at as "Cancelled Date",
    b.booking_ref as "Customer Reference",
    b.provider_total as "Cost",
    b.Total as "Revenue",
    b.commission as "Total EAN Commission",
    b.commission_payout as "Agent Commission",
    (b.commission_rr - b.points_earned*0.01) as "Room-Res Profit",
    case when ssb.booking_id is null then '' else ssb.paid_to_supplier::varchar(20) end  "Aggregated Statement Total",
	ap.name as "Affiliate Profile Name",
	a.id as "Agency ID",
	a.name as "Agency Name",
	b.payment_type as "Payment Method",
	b.paid_by_points as "Loyalty Paid",
	b.points_earned*0.01 as "Loyalty Earned",
	u.firstname || ' ' || u.lastname as "Agent",
	b.customer_name as "Customer Name",
	case when deferred_bookings.booking_id is null then 'N' else 'Y' end as OnceWasDeferred,
	case when b.hcn is null then '' else b.hcn end as "Hotel Confirmation Number"
from bookings b
    join agencies a on b.agency_id = a.id
	join users u on b.user_id = u.id
	join affiliate_profile ap on b.affiliate_profile_id = ap.id
    join profile p on b.profile_id = p.id
    join product_type pt on b.product_type_id = pt.id
    join providers pr on b.provider_id = pr.id
    join entity_status_name esn on b.status = esn.status_id and esn.entity_type_id = 1
    left outer join itinerary i on b.itinerary_id = i.id
    left outer join
        (
            select
                   ssb.booking_id,
                   sum(amount_paid) as paid_to_supplier
            from supplierstatementbooking ssb
            group by ssb.booking_id
        ) ssb on b.id = ssb.booking_id
	left outer join
		(
			select distinct object_id as booking_id
			from objecthistory
			where object_type_id = 1 and field_id = 1 and value = '109'
		) deferred_bookings on b.id = deferred_bookings.booking_id
where b.status in (5, 14, 104, 106,10,109,12)
order by b.id
`
)
