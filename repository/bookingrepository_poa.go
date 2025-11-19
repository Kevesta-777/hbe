package repository

import "time"

func (m *BookingRepository) ListBookingsForInvoice(agencyId int, paymentType string, paidBy time.Time) []*Booking {
	ormDb := m.GetConnection()

	var items []*Booking

	ormDb.Raw(
		`
			select b.*
			from bookings b
				left outer join payable_invoice pi on b.id = pi.booking_id and pi.amount >= 0
			where b.agency_id = ? and b.status in (5,10,14) and pi.id is null and b.payment_type = ? and b.paid_at < ?
			`, agencyId, paymentType, paidBy).Find(&items)

	return items
}

/*
confirm bnpl POA bookings

begin transaction;
update bookings
set
    payment_type = 'poa',
    paid_at = '2024-02-18 12:00',
    payment_ref = 'poa' || cast(b.itinerary_id as varchar(50)),
    status = 5
from bookings b
    join itinerary i on b.itinerary_id = i.id
where bookings.id = b.id and b.status = 109 and i.requested_payment_method = 'poa' and i.status = 6 and
      i.pay_by_date between '2024-02-19' and '2024-02-26';


update itinerary
set
    paid_at = '2024-02-18 12:00',
    payment_ref = 'poa' || cast(id as varchar(50)),
    status = 1
where requested_payment_method = 'poa' and status = 6 and
      pay_by_date between '2024-02-19' and '2024-02-26';

commit transaction;

*/

/*
delete invoices by the invoice date

begin transaction;
delete
from payable_invoice
    using payable_invoice pi
    join payable_invoice_group_booking pigb on pi.id = pigb.payable_invoice_id
    join payable_invoice_group pig on pigb.payable_invoice_group_id = pig.id
where payable_invoice.id = pi.id and pig.poa_date_id = 91;

delete
from payable_invoice_group_booking
    using payable_invoice_group_booking pigb
    join payable_invoice_group pig on pigb.payable_invoice_group_id = pig.id
where payable_invoice_group_booking.payable_invoice_id = pigb.payable_invoice_id and pig.poa_date_id = 91;

delete from payable_invoice_group where poa_date_id = 91;

commit transaction;

*/
