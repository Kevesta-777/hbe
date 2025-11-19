package model

const (
	report_zoho_deferred string = `
SELECT i.agency_id                           AS "Agency ID",
       i.user_id                             AS "Agent ID",
       i.id                                  AS "Pay Later Itinerary ID",
       u.firstname
           || ' '
           || u.lastname                     AS "Agent Name",
       u.email                               AS "Agent Email",
       a.name                                AS "Agency Name",
       i.requested_payment_method            AS "Requested Payment Method",
       coalesce(it_hotels.num_hotel_bookings, 0) + coalesce(it_attractions.num_attractions, 0) +
       coalesce(it_multit.num_multit, 0) + coalesce(it_transfer.num_transfers, 0) +
       coalesce(it_carhire.num_carhires, 0)  AS "Total Number of Bookings in Itinerary",
       i.hold_at                             AS "Booking Date",
       i.NAME                                AS "Pay Later Itinerary Lead Guest Name",
       it_hotels.hotel_name1                 AS "HotelName1",
       it_hotels.hotel_checkin_1             AS "Check-in Date for Hotel Name 1",
       it_hotels.hotel_name2                 AS "HotelName2",
       it_hotels.hotel_checkin_2             AS "Check-in Date for Hotel Name 2",
       it_hotels.hotel_name3                 AS "HotelName3",
       it_hotels.hotel_checkin_3             AS "Check-in Date for Hotel Name 3",
       it_transfer.transfer_ref              AS "Transfer",
       it_transfer.transfer_from             AS "Transfer from",
       it_transfer.transfer_to               AS "Transfer to",
       it_transfer.transfer_date             AS "Transfer Date",
       it_attractions.attraction_name        AS "Attraction Name",
       it_attractions.attraction_pickup_date AS "Activity Date",
       it_carhire.carrental_name             As "Car Rental Name",
       it_carhire.carrental_fromlocation     AS "Car Rental Pick up from",
       it_carhire.carrental_tolocation       AS "Car Rental Return to",
       it_carhire.carrental_pickup_datetime  AS "Car Rental Pickup Date",
       it_multit.multitour_name              AS "Multi-day Tour Name",
       it_multit.multitour_duration          AS "Multi-day Tour Duration",
       it_multit.multitour_date              AS "Multi-day Tour Check-in Date",
       i.pay_by_date                         AS "Pay by Date for the whole Itinerary",
       i.total_charge * lt.earning_rate      AS "Loyalty Points Earned",
       i.code                                AS "Pay Later Itinerary Code"
FROM itinerary i
         JOIN users u
              ON i.user_id = u.id
         JOIN agencies a
              ON i.agency_id = a.id
         JOIN loyalty_tier lt
              ON u.agency_id = lt.agency_id
                  AND lt.tier_level = u.loyalty_tier_level_id
         left outer JOIN
     (SELECT inner_it_hotels.id,
             string_agg(case when inner_it_hotels.booking_index = 1 then inner_it_hotels.hotel_name else '' end,
                        '')                                as hotel_name1,
             min(case
                     when inner_it_hotels.booking_index = 1
                         then inner_it_hotels.checkin end) as hotel_checkin_1,
             string_agg(case when inner_it_hotels.booking_index = 2 then inner_it_hotels.hotel_name else '' end,
                        '')                                as hotel_name2,
             min(case
                     when inner_it_hotels.booking_index = 2
                         then inner_it_hotels.checkin end) as hotel_checkin_2,
             string_agg(case when inner_it_hotels.booking_index = 3 then inner_it_hotels.hotel_name else '' end,
                        '')                                as hotel_name3,
             min(case
                     when inner_it_hotels.booking_index = 3
                         then inner_it_hotels.checkin end) as hotel_checkin_3,
             count(inner_it_hotels.booking_id)             as num_hotel_bookings
      from (SELECT hotel_itineraries.id,
                   hotel_bookings.id       as booking_id,
                   row_number() over (
                       partition by hotel_itineraries.id
                       order by hotel_bookings.total desc
                       )                   as booking_index,
                   apl."Name"              as hotel_name,
                   hotel_bookings.check_in as checkin
            from itinerary hotel_itineraries
                     join bookings hotel_bookings on hotel_itineraries.id = hotel_bookings.itinerary_id
                     join activepropertylist apl on hotel_bookings.hotel_id = apl."EANHotelID"
            where hotel_itineraries.status = 6
              and hotel_bookings.status = 109
              and hotel_bookings.product_type_id = 1
              and hotel_itineraries.requested_payment_method != '') inner_it_hotels
      group by inner_it_hotels.id) it_hotels
     ON i.id = it_hotels.id
         LEFT OUTER JOIN (SELECT inner_attractions.id,
                                 string_agg(case
                                                when inner_attractions.acm_index = 1
                                                    then inner_attractions.attraction_name end,
                                            '')                                              as attraction_name,
                                 min(
                                         case
                                             when inner_attractions.acm_index = 1
                                                 then inner_attractions.attraction_date end) as attraction_pickup_date,
                                 count(inner_attractions.acm_id)                             as num_attractions
                          from (SELECT attraction_itineraries.id,
                                       attraction_bookings.id                                              as acm_id,
                                       attraction_bookings.activity_details -> 'activityDetail' ->> 'name' AS attraction_name,
                                       attraction_bookings.check_in                                        AS attraction_date,
                                       row_number() over (
                                           partition by attraction_itineraries.id
                                           order by attraction_bookings.total desc
                                           )                                                               as acm_index

                                FROM itinerary attraction_itineraries
                                         join bookings attraction_bookings
                                              on attraction_itineraries.id = attraction_bookings.itinerary_id
                                where attraction_bookings.status = 109
                                  and attraction_bookings.activity_details IS NOT null
                                  and attraction_bookings.product_type_id = 3
                                  and attraction_itineraries.status = 6
                                  and attraction_itineraries.requested_payment_method != '') inner_attractions
                          group by inner_attractions.id) it_attractions ON i.id = it_attractions.id
         LEFT OUTER JOIN (select carhire_inner_it.id,
                                 string_agg(case
                                                when carhire_inner_it.carhire_idx = 1
                                                    then carhire_inner_it.carrental_name end,
                                            '')                 as carrental_name,
                                 string_agg(case
                                                when carhire_inner_it.carhire_idx = 1
                                                    then carhire_inner_it.carrental_pickup_datetime
                                                end,
                                            '')                 as carrental_pickup_datetime,
                                 string_agg(
                                         case
                                             when carhire_inner_it.carhire_idx = 1
                                                 then carhire_inner_it.carrental_fromlocation end,
                                         '')                    as carrental_fromlocation,
                                 string_agg(
                                         case
                                             when carhire_inner_it.carhire_idx = 1
                                                 then carhire_inner_it.carrental_tolocation end,
                                         '')                    as carrental_tolocation,
                                 count(carhire_inner_it.acm_id) as num_carhires
                          from (SELECT carhire_itineraries.id,
                                       carhire_bookings.id as acm_id,
                                       carhire_bookings.activity_details -> 'rateDetail' -> 'Vehicle' ->
                                       'VehMakeModel' ->>
                                       'Name'              AS carrental_name,
                                       carhire_bookings.activity_details -> 'rateDetail' -> 'VehRentalCore' ->>
                                       'PickUpDateTime'    AS carrental_pickup_datetime,
                                       carhire_bookings.activity_details -> 'rateDetail' -> 'LocationDetails' -> 0 ->>
                                       'Name'              AS carrental_fromlocation,
                                       carhire_bookings.activity_details -> 'rateDetail' -> 'LocationDetails' -> 1 ->>
                                       'Name'              AS carrental_tolocation,
                                       row_number() over (
                                           partition by carhire_itineraries.id
                                           order by carhire_bookings.total desc
                                           )               as carhire_idx

                                FROM itinerary carhire_itineraries
                                         join bookings carhire_bookings
                                              on carhire_itineraries.id = carhire_bookings.itinerary_id
                                where carhire_bookings.status = 109
                                  and carhire_bookings.activity_details IS NOT null
                                  and carhire_bookings.product_type_id = 4
                                  and carhire_itineraries.status = 6
                                  and carhire_itineraries.requested_payment_method != '') carhire_inner_it
                          group by carhire_inner_it.id) it_carhire on i.id = it_carhire.id
         LEFT OUTER join (select inner_multit_it.id,
                                 string_agg(case
                                                when inner_multit_it.multit_idx = 1
                                                    then inner_multit_it.multitour_name end,
                                            '')                                           as multitour_name,
                                 min(
                                         case
                                             when inner_multit_it.multit_idx = 1
                                                 then inner_multit_it.multitour_date end) as multitour_date,
                                 string_agg(
                                         case
                                             when inner_multit_it.multit_idx = 1
                                                 then inner_multit_it.multitour_duration end,
                                         '')                                              as multitour_duration,
                                 count(inner_multit_it.acm_id)                            as num_multit
                          from (SELECT multit_itineraries.id,
                                       multit_bookings.id                                                  as acm_id,
                                       multit_bookings.activity_details -> 'activityDetail' ->> 'title'    AS multitour_name,
                                       multit_bookings.activity_details -> 'activityDetail' ->> 'duration' AS multitour_duration,
                                       multit_bookings.check_in                                            AS multitour_date,
                                       row_number() over (
                                           partition by multit_itineraries.id
                                           order by multit_bookings.total desc
                                           )                                                               as multit_idx

                                FROM itinerary multit_itineraries
                                         join bookings multit_bookings
                                              on multit_itineraries.id = multit_bookings.itinerary_id
                                where multit_bookings.status = 109
                                  and multit_bookings.activity_details IS NOT null
                                  and multit_bookings.product_type_id = 5
                                  and multit_itineraries.status = 6
                                  and multit_itineraries.requested_payment_method != '') inner_multit_it
                          group by inner_multit_it.id) it_multit on i.id = it_multit.id
         LEFT OUTER JOIN (select inner_transfer_it.id,
                                 string_agg(case
                                                when inner_transfer_it.transfer_idx = 1
                                                    then inner_transfer_it.transfer_to end, '')   as transfer_to,
                                 string_agg(case
                                                when inner_transfer_it.transfer_idx = 1
                                                    then inner_transfer_it.transfer_from end, '') as transfer_from,
                                 string_agg(case
                                                when inner_transfer_it.transfer_idx = 1
                                                    then inner_transfer_it.transfer_date end, '') as transfer_date,
                                 string_agg(case
                                                when inner_transfer_it.transfer_idx = 1
                                                    then inner_transfer_it.transfer_ref end, '')  as transfer_ref,
                                 count(inner_transfer_it.transfer_idx)                            as num_transfers
                          from (select transf_itinerary.id,
                                       transfers.details -> 'bookingRequest' -> 'response' -> 'transfers' -> 0 ->
                                       'fromdetails' ->>
                                       'name'                                                   as transfer_from,
                                       transfers.details -> 'bookingRequest' -> 'response' -> 'transfers' -> 0 ->
                                       'todetails' ->>
                                       'name'                                                   as transfer_to,
                                       transfers.details -> 'bookingRequest' ->> 'pickupOneway' as transfer_date,
                                       transfers.booking_reference                              as transfer_ref,
                                       row_number() over (
                                           partition by transf_itinerary.id
                                           order by transfers.total_price desc
                                           )                                                    as transfer_idx
                                from itinerary transf_itinerary
                                         join transfer_bookings transfers
                                              on transf_itinerary.id = transfers.itinerary_id
                                where transfers.status = 109
                                  AND transf_itinerary.status = 6
                                  AND transf_itinerary.requested_payment_method != '') inner_transfer_it
                          group by inner_transfer_it.id) as it_transfer on i.id = it_transfer.id
where
    (coalesce(it_hotels.num_hotel_bookings, 0) + coalesce(it_attractions.num_attractions, 0) +
       coalesce(it_multit.num_multit, 0) + coalesce(it_transfer.num_transfers, 0) +
       coalesce(it_carhire.num_carhires, 0))> 0 and i.status = 6 and i.requested_payment_method != ''
`
)
