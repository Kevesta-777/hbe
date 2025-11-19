package model

const (
	report_zoho_held string = `
SET timezone TO 'UTC';
select
    i.agency_id as "Agency ID",
    i.user_id as "Agent ID",
    i.id as "Held Itinerary ID",
    i.name as "Held Itinerary Lead Guest Name",
    i.first_check_in as "Held Itinerary First Check-in Date",
    i.total_charge as "Itinerary Total Cost",
    i_aggr.num_hotel_bookings as "Total Number of Bookings in Itinerary",
    i.total_charge * lt.earning_rate as "Loyalty Points Earned",
    case
        when i.status = 5 then i.hold_at + 7 * interval '1 day'
        when i.status = 6 then i_aggr.cancel_from_date
    end as "Held Cancellation Date",
    i_aggr.hotel_name1 as "HotelName1",
    i_aggr.image_url1 as "HotelURL1",
    i_aggr.hotel_name2 as "HotelName2",
    i_aggr.image_url2 as "HotelURL2",
    i_aggr.hotel_name3 as "HotelName3",
    i_aggr.image_url3 as "HotelURL3",
    case when i.status = 5 then 'held' when i.status = 6 then 'deferred' else '' end as "Status",
    i_aggr.cancel_from_date + interval '48 hours' as "To Be Cancelled Date",
    u.firstname || ' ' || u.lastname as "Agent Name",
    u.email as "Agent Email"
from itinerary i
    join users u on i.user_id = u.id
    join loyalty_tier lt on u.agency_id = lt.agency_id and lt.tier_level = u.loyalty_tier_level_id
    join (
    select itinerary.id,
           string_agg(case when itinerary.booking_index = 1 then itinerary.hotel_name else '' end, '') as hotel_name1,
           string_agg(case when itinerary.booking_index = 1 then itinerary.image_url else '' end, '')  as image_url1,
           string_agg(case when itinerary.booking_index = 2 then itinerary.hotel_name else '' end, '') as hotel_name2,
           string_agg(case when itinerary.booking_index = 2 then itinerary.image_url else '' end, '')  as image_url2,
           string_agg(case when itinerary.booking_index = 3 then itinerary.hotel_name else '' end, '') as hotel_name3,
           string_agg(case when itinerary.booking_index = 3 then itinerary.image_url else '' end, '')  as image_url3,
           count(itinerary.booking_id)                                                                 as num_hotel_bookings,
           itinerary.cancel_from_date,
           sum(itinerary.points_earned) as points_earned
    from (
             select i.id,
                    b.id                                                  as booking_id,
                    row_number() over (
                        partition by i.id
                        order by b.total desc
                        )                                                 as booking_index,
                    array_to_json(array [((array_to_json(array [content_item_data::json -> 'images']) ->> 0)::json ->>
                                          0)::json -> 'detailUrl']) ->> 0 as image_url,
                    apl."Name"                                            as hotel_name,
                    case
                        when i.status = 5 then i.cancellation_deadline - interval '144 hours'
                        when i.status = 6 then i.cancellation_deadline - (a.defer_days + 2) * interval '24 hours'
                        else null
                        end                                               as cancel_from_date,
                    b.points_earned
             from itinerary i
                      join bookings b on i.id = b.itinerary_id
                      join agencies a on i.agency_id = a.id
                      join activepropertylist apl on b.hotel_id = apl."EANHotelID"
                      left outer join hotel h on
                         apl.master_provider_id = h.provider_id and
                         apl.master_provider_hotel_id = h.hotel_ref and
                         h.content_item_enum = 7
             where i.status in (5, 6)
               and b.status in (104, 109)
               and b.product_type_id = 1
         ) itinerary
    group by itinerary.id,
             itinerary.cancel_from_date
) i_aggr on i.id = i_aggr.id
where
      (i.status = 5 and now() between i.hold_at + 5 * interval '1 day' and i.hold_at + 7 * interval '1 day') or
      (i.status = 6 and now() between i_aggr.cancel_from_date - 2 * interval '1 day' and i_aggr.cancel_from_date);
`
)
