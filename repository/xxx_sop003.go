package repository

/*
---Restel

--- Step 1
select b.status, b.check_in, b.total, array_to_json(array[pl.request_details::json->'request_body'])->>0 like '%<estado>00</estado>%', pl.*
from providerlog pl
    join bookings b on pl.booking_id = b.id
where pl.provider_id = 11 and pl.request_type_id = 4 and not b.status in (5,106,10, 104,14, 109)
order by pl.id

--- Step 2
select b.id, b.status, b.check_in, b.total, array_to_json(array[b.details::json->'notes'])->>0, array_to_json(array[pl1.request_details::json->'request_body'])->>0
from providerlog pl
    join bookings b on pl.booking_id = b.id
    left outer join providerlog pl1 on b.id = pl1.booking_id and pl1.request_type_id = 4
where pl.provider_id = 11 and pl.request_type_id = 3 and not b.status in (5,106,10, 104,14, 109)
and (pl1.id is null or not array_to_json(array[pl1.request_details::json->'request_body'])->>0 like '%<estado>00</estado>%')

order by pl.id

--- Step 3 check on duplication
select b.id, b.check_in, count(pl.booking_id)
from providerlog pl
    join bookings b on pl.booking_id = b.id
where pl.provider_id = 11 and pl.request_type_id = 4 and b.status in (5,106,10, 104,14, 109)
 and array_to_json(array[pl.request_details::json->'request_body'])->>0 like '%<estado>00</estado>%'
group by b.id, b.check_in
having count(pl.booking_id) > 1

*/

/*
-- Hotelbeds

--- Step 1
select b.status, b.check_in, b.total, array_to_json(array[pl.request_details::json->'request_body'])->>0 like '%CONFIRMED%', pl.*
from providerlog pl
    join bookings b on pl.booking_id = b.id
where pl.provider_id = 3 and pl.request_type_id = 4 and not b.status in (5,106,10, 104,14, 109)
order by pl.id

--- step 2
select b.id, b.status, b.check_in, b.total, array_to_json(array[b.details::json->'notes'])->>0, array_to_json(array[pl1.request_details::json->'request_body'])->>0
from providerlog pl
    join bookings b on pl.booking_id = b.id
    left outer join providerlog pl1 on b.id = pl1.booking_id and pl1.request_type_id = 4
where pl.provider_id = 3 and pl.request_type_id = 3 and not b.status in (5,106,10, 104,14, 109)
and (pl1.id is null or not array_to_json(array[pl1.request_details::json->'request_body'])->>0 like '%CONFIRMED%')

order by pl.id


-- Step 3 duplication
select b.id, b.check_in, count(pl.booking_id)
from providerlog pl
    join bookings b on pl.booking_id = b.id
where pl.provider_id = 3 and pl.request_type_id = 4 and b.status in (5,106,10, 104,14, 109)
 and array_to_json(array[pl.request_details::json->'request_body'])->>0 like '%CONFIRMED%'
group by b.id, b.check_in
having count(pl.booking_id) > 1


*/

/*
-- Agoda

-- Step 1
select b.status, b.check_in, b.total, array_to_json(array[pl.request_details::json->'request_body'])->>0 like '%bookingId=%', pl.*
from providerlog pl
    join bookings b on pl.booking_id = b.id
where pl.provider_id = 6 and pl.request_type_id = 4 and not b.status in (5,106,10, 104,14, 109)
order by pl.id

-- Step 2
select b.id, b.status, b.check_in, b.total, array_to_json(array[b.details::json->'notes'])->>0, array_to_json(array[pl1.request_details::json->'request_body'])->>0
from providerlog pl
    join bookings b on pl.booking_id = b.id
    left outer join providerlog pl1 on b.id = pl1.booking_id and pl1.request_type_id = 4
where pl.provider_id = 6 and pl.request_type_id = 3 and not b.status in (5,106,10, 104,14, 109)
and (pl1.id is null or not array_to_json(array[pl1.request_details::json->'request_body'])->>0 like '%bookingId=%')

order by pl.id

-- Step 3  duplication
select b.id, b.check_in, count(pl.booking_id)
from providerlog pl
    join bookings b on pl.booking_id = b.id
where pl.provider_id = 6 and pl.request_type_id = 4 and b.status in (5,106,10, 104,14, 109)
 and array_to_json(array[pl.request_details::json->'request_body'])->>0 like '%bookingId=%'
group by b.id, b.check_in
having count(pl.booking_id) > 1

*/

/*
-- Rapid

-- Step 1
select b.status, b.check_in, b.total, array_to_json(array[pl.request_details::json->'request_body'])->>0 like '%itinerary_id%', pl.*
from providerlog pl
    join bookings b on pl.booking_id = b.id
where pl.provider_id in (18,19) and pl.request_type_id = 4 and not b.status in (5,106,10, 104,14, 109)
order by pl.id

-- Step 2
select b.id, b.status, b.check_in, b.total, array_to_json(array[b.details::json->'notes'])->>0, array_to_json(array[pl1.request_details::json->'request_body'])->>0
from providerlog pl
    join bookings b on pl.booking_id = b.id
    left outer join providerlog pl1 on b.id = pl1.booking_id and pl1.request_type_id = 4
where pl.provider_id in (18,19) and pl.request_type_id = 3 and not b.status in (5,106,10, 104,14, 109)
and (pl1.id is null or not array_to_json(array[pl1.request_details::json->'request_body'])->>0 like '%itinerary_id%')

order by pl.id

-- Step 3 duplication
select b.id, b.check_in, count(pl.booking_id)
from providerlog pl
    join bookings b on pl.booking_id = b.id
where pl.provider_id in (18,19) and pl.request_type_id = 4 and b.status in (5,106,10, 104,14, 109)
 and array_to_json(array[pl.request_details::json->'request_body'])->>0 like '%itinerary_id%'
group by b.id, b.check_in
having count(pl.booking_id) > 1


*/

/*
GetAroom

-- Step 1
select b.status, b.check_in, b.total, array_to_json(array[pl.request_details::json->'request_body'])->>0 like '%getaroom_confirmation_code%', pl.*
from providerlog pl
    join bookings b on pl.booking_id = b.id
where pl.provider_id in (21) and pl.request_type_id = 4 and not b.status in (5,106,10, 104,14, 109)
order by pl.id

-- Step 2
select b.id, b.status, b.check_in, b.total, array_to_json(array[b.details::json->'notes'])->>0, array_to_json(array[pl1.request_details::json->'request_body'])->>0
from providerlog pl
    join bookings b on pl.booking_id = b.id
    left outer join providerlog pl1 on b.id = pl1.booking_id and pl1.request_type_id = 4
where pl.provider_id in (21) and pl.request_type_id = 3 and not b.status in (5,106,10, 104,14, 109)
and (pl1.id is null or not array_to_json(array[pl1.request_details::json->'request_body'])->>0 like '%getaroom_confirmation_code%')

order by pl.id


-- Step3  duplication
select b.id, b.check_in, count(pl.booking_id)
from providerlog pl
    join bookings b on pl.booking_id = b.id
where pl.provider_id = 21 and pl.request_type_id = 4 and b.status in (5,106,10, 104,14, 109)
 and array_to_json(array[pl.request_details::json->'request_body'])->>0 like '%getaroom_confirmation_code%'
group by b.id, b.check_in
having count(pl.booking_id) > 1
*/

/*
DOTW

--Step 1
select b.status, b.check_in, b.total, array_to_json(array[pl.request_details::json->'request_body'])->>0 like '%bookingCode%', pl.*
from providerlog pl
    join bookings b on pl.booking_id = b.id
where pl.provider_id in (9) and pl.request_type_id in (4,2) and not b.status in (5,106,10, 104,14, 109)
order by pl.id desc
limit 600

--Step 2
select b.id, b.status, b.check_in, b.total, array_to_json(array[b.details::json->'notes'])->>0, array_to_json(array[pl1.request_details::json->'request_body'])->>0
from providerlog pl
    join bookings b on pl.booking_id = b.id
    left outer join providerlog pl1 on b.id = pl1.booking_id and pl1.request_type_id = 4
where pl.provider_id in (9) and pl.request_type_id = 3 and not b.status in (5,106,10, 104,14, 109)
and (pl1.id is null or not array_to_json(array[pl1.request_details::json->'request_body'])->>0 like '%bookingCode%')

order by pl.id

-- Step 3  duplication
select b.id, b.check_in, count(pl.booking_id)
from providerlog pl
    join bookings b on pl.booking_id = b.id
where pl.provider_id = 9 and pl.request_type_id = 4 and b.status in (5,106,10, 104,14, 109)
 and array_to_json(array[pl.request_details::json->'request_body'])->>0 like '%bookingCode%'
group by b.id, b.check_in
having count(pl.booking_id) > 1

*/

/*
Fitruums

-- Step 1
select b.status, b.check_in, b.total, array_to_json(array[pl.request_details::json->'request_body'])->>0 like '%bookingnumber%', pl.*
from providerlog pl
    join bookings b on pl.booking_id = b.id
where pl.provider_id in (14) and pl.request_type_id = 4 and not b.status in (5,106,10, 104,14, 109)
order by pl.id

-- Step 2
select b.id, b.status, b.check_in, b.total, array_to_json(array[b.details::json->'notes'])->>0, array_to_json(array[pl1.request_details::json->'request_body'])->>0
from providerlog pl
    join bookings b on pl.booking_id = b.id
    left outer join providerlog pl1 on b.id = pl1.booking_id and pl1.request_type_id = 4
where pl.provider_id in (14) and pl.request_type_id = 3 and not b.status in (5,106,10, 104,14, 109)
and (pl1.id is null or not array_to_json(array[pl1.request_details::json->'request_body'])->>0 like '%bookingnumber%')

order by pl.id

--- Step3  duplication
select b.id, b.check_in, count(pl.booking_id)
from providerlog pl
    join bookings b on pl.booking_id = b.id
where pl.provider_id = 14 and pl.request_type_id = 4 and b.status in (5,106,10, 104,14, 109)
 and array_to_json(array[pl.request_details::json->'request_body'])->>0 like '%bookingnumber%'
group by b.id, b.check_in
having count(pl.booking_id) > 1

*/

/*
HotelDo

--Step 1
select b.status, b.check_in, b.total, array_to_json(array[pl.request_details::json->'request_body'])->>0 like '%CO%', pl.*
from providerlog pl
    join bookings b on pl.booking_id = b.id
where pl.provider_id in (12) and pl.request_type_id = 4 and not b.status in (5,106,10, 104,14, 109)
order by pl.id

-- Step 2
select b.id, b.status, b.check_in, b.total, array_to_json(array[b.details::json->'notes'])->>0, array_to_json(array[pl1.request_details::json->'request_body'])->>0
from providerlog pl
    join bookings b on pl.booking_id = b.id
    left outer join providerlog pl1 on b.id = pl1.booking_id and pl1.request_type_id = 4
where pl.provider_id in (12) and pl.request_type_id = 3 and not b.status in (5,106,10, 104,14, 109)
and (pl1.id is null or not array_to_json(array[pl1.request_details::json->'request_body'])->>0 like '%CO%')

order by pl.id

-- Step3  duplication
select b.id, b.check_in, count(pl.booking_id)
from providerlog pl
    join bookings b on pl.booking_id = b.id
where pl.provider_id = 12 and pl.request_type_id = 4 and b.status in (5,106,10, 104,14, 109)
 and array_to_json(array[pl.request_details::json->'request_body'])->>0 like '%CO%'
group by b.id, b.check_in
having count(pl.booking_id) > 1

*/

/*
Team America

-- Step 1
select b.status, b.check_in, b.total, array_to_json(array[pl.request_details::json->'request_body'])->>0 like '%ReservationNumber%', pl.*
from providerlog pl
    join bookings b on pl.booking_id = b.id
where pl.provider_id in (10) and pl.request_type_id = 4 and not b.status in (5,106,10, 104,14, 109)
order by pl.id

-- Step 2
select b.id, b.status, b.check_in, b.total, array_to_json(array[b.details::json->'notes'])->>0, array_to_json(array[pl1.request_details::json->'request_body'])->>0
from providerlog pl
    join bookings b on pl.booking_id = b.id
    left outer join providerlog pl1 on b.id = pl1.booking_id and pl1.request_type_id = 4
where pl.provider_id in (10) and pl.request_type_id = 3 and not b.status in (5,106,10, 104,14, 109)
and (pl1.id is null or not array_to_json(array[pl1.request_details::json->'request_body'])->>0 like '%ReservationNumber%')

order by pl.id

-- Step 3  duplication
select b.id, b.check_in, count(pl.booking_id)
from providerlog pl
    join bookings b on pl.booking_id = b.id
where pl.provider_id = 10 and pl.request_type_id = 4 and b.status in (5,106,10, 104,14, 109)
 and array_to_json(array[pl.request_details::json->'request_body'])->>0 like '%ReservationNumber%'
group by b.id, b.check_in
having count(pl.booking_id) > 1



*/

/*
Dida

-- Step 1
select b.status, b.check_in, b.total, array_to_json(array[pl.request_details::json->'request_body'])->>0 like '%Success%', pl.*
from providerlog pl
    join bookings b on pl.booking_id = b.id
where pl.provider_id in (27) and pl.request_type_id = 4 and not b.status in (5,106,10, 104,14, 109)
order by pl.id

-- Step 2
select b.id, b.status, b.check_in, b.total, array_to_json(array[b.details::json->'notes'])->>0, array_to_json(array[pl1.request_details::json->'request_body'])->>0
from providerlog pl
    join bookings b on pl.booking_id = b.id
    left outer join providerlog pl1 on b.id = pl1.booking_id and pl1.request_type_id = 4
where pl.provider_id in (27) and pl.request_type_id = 3 and not b.status in (5,106,10, 104,14, 109)
and (pl1.id is null or not array_to_json(array[pl1.request_details::json->'request_body'])->>0 like '%Success%')

order by pl.id

-- Step 3 duplication
select b.id, b.check_in, count(pl.booking_id)
from providerlog pl
    join bookings b on pl.booking_id = b.id
where pl.provider_id = 27 and pl.request_type_id = 4 and b.status in (5,106,10, 104,14, 109)
 and array_to_json(array[pl.request_details::json->'request_body'])->>0 like '%Success%'
group by b.id, b.check_in
having count(pl.booking_id) > 1


*/

/*
DOTW Promo

-- Step 1
select b.status, b.check_in, b.total, array_to_json(array[pl.request_details::json->'request_body'])->>0 like '%bookingCode%', pl.*
from providerlog pl
    join bookings b on pl.booking_id = b.id
where pl.provider_id in (25) and pl.request_type_id in (4,2) and not b.status in (5,106,10, 104,14, 109)
order by pl.id desc
limit 600

-- Step 2
select b.id, b.status, b.check_in, b.total, array_to_json(array[b.details::json->'notes'])->>0, array_to_json(array[pl1.request_details::json->'request_body'])->>0
from providerlog pl
    join bookings b on pl.booking_id = b.id
    left outer join providerlog pl1 on b.id = pl1.booking_id and pl1.request_type_id = 4
where pl.provider_id in (25) and pl.request_type_id = 3 and not b.status in (5,106,10, 104,14, 109)
and (pl1.id is null or not array_to_json(array[pl1.request_details::json->'request_body'])->>0 like '%bookingCode%')

order by pl.id

-- Step 3  duplication
select b.id, b.check_in, count(pl.booking_id)
from providerlog pl
    join bookings b on pl.booking_id = b.id
where pl.provider_id = 25 and pl.request_type_id = 4 and b.status in (5,106,10, 104,14, 109)
 and array_to_json(array[pl.request_details::json->'request_body'])->>0 like '%bookingCode%'
group by b.id, b.check_in
having count(pl.booking_id) > 1

*/
