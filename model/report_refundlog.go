package model

const (
	report_refund_log = `
SET timezone TO 'UTC'; 
select  
    b.id as "Booking ID",
    rl.amount as "Refund Amount",
    b.agency_id as "Agency ID",  
    a.name as "Agency",  
    b.user_id as "Agent ID",  
    u.firstname || ' ' || u.lastname as "Agent Name",  
    b.booking_ref as "Customer Ref",  
    case when b.itinerary_id is null or b.itinerary_id = 0 then null else b.booking_group_code end as "Itinerary Builder Code",  
    p.name as "Supplier",  
    b.customer_name as "Customer Name",  
    h."Name" as "Hotel",  
    h."Address1" || ', ' || h."City" || ', ' || coalesce(h."StateProvince" || ', ', '') ||   coalesce(h."PostalCode" || ', ', '') || h."Country" as "Destination",  
    b.check_in as "Check In",  
    date_part('day', b.check_out - b.check_in) as "No. Nights",  
    array_to_json(array[b.details::json->'freeCancellation'])->>0 as "Free Cancel",  
    cast(cast(b.paid_at as varchar(20)) || '-00' as timestamp with time zone) AT TIME ZONE 'AEDT' as "Booking Date",
    b.status as "Status",  
    case when b.status = 5 then 'Confirmed' when b.status = 14 then 'Cancelled with Charges' when b.status = 12 then 'Agent Requested Cancellation' else '' end as "Booking Status", 
    b.provider_total as "Our Cost (AUD)",  
    b.Total as "RR Revenue (AUD)",  
    b.commission as "Total Commission (EAN)",  
    b.commission_payout as "Agent Commission",  
    case   when b.provider_id in (1, 5, 18, 19) then b.commission_rr   else 0  end as "RR Commission",  
    (b.commission_rr - b.points_earned*0.01) as "RR Profit (AUD)",  
    b.payment_type as "Payment Method",  
    b.paid_by_points as "Points Used", 
    b.payment_ref as "Payment Reference"
    
    from bookings b 
        join refundlog rl on b.id = rl.booking_id
        left outer join autocomplete atc on b.hotel_id = cast(atc."EANHotelIDList" as int) and atc."Type" = 'Hotels' 
        join users u on b.user_id = u.id  join agencies a on b.agency_id = a.id  
        join affiliate_profile ap on b.affiliate_profile_id = ap.id  
        left outer join agency_type att on a.agency_type_id = att.agency_type_id  
        join providers p on b.provider_id = p.id  join activepropertylist h on b.hotel_id = h."EANHotelID"  
        left outer join countrylist cl on h."Country" = cl."CountryCode" 
        left outer join (select distinct object_id as booking_id from objecthistory where object_type_id = 1 and field_id = 1 and value = '109') deferred_bookings on b.id = deferred_bookings.booking_id 
        left outer join (select distinct object_id as booking_id from objecthistory where object_type_id = 1 and field_id = 1 and value = '104') held_bookings on b.id = held_bookings.booking_id 
        left outer join (select ssb.booking_id, sum(amount_paid) as paid_to_supplier from supplierstatementbooking ssb group by ssb.booking_id) ssb on b.id = ssb.booking_id 
    where b.profile_id = 1;
`
)
