package repository

var creditlimitreport = `

select
    a.id,
    a.name,
    a.credit_limit,
    a.credit_defer_limit,
    a.profile_id,
    coalesce(a_deferred.deferred_total, 0.0) as deferred_total,
    coalesce(a_deferred.deferred_expedia_total, 0.0) as deferred_expedia_total,
    coalesce(a_poa_invoice.poa_invoice_total, 0.0) as poa_invoice_total,
    coalesce(a_poa_invoice.poa_nrf_invoice_total, 0.0) as poa_nrf_invoice_total,
    coalesce(a_poa_future.poa_future_total, 0.0) as poa_future_total,
    coalesce(a_poa_future.poa_nrf_future_total, 0.0) as poa_nrf_future_total
from agencies a
    left outer join
    (
        select a.id,
               sum(b.total) as deferred_total,
               sum(case when b.provider_id in (18,19) then b.total else 0 end) as deferred_expedia_total
        from bookings b
            join agencies a on b.agency_id = a.id
        where b.status = 109
        group by a.id
    ) a_deferred on a.id = a_deferred.id
    left outer join
    (
        select a.id,
               sum(b.total) as poa_invoice_total,
               sum(case when array_to_json(array[b.details::json->'freeCancellation'])->>0 = '' then b.total else 0.0 end) as poa_nrf_invoice_total
        from bookings b
            join agencies a on b.agency_id = a.id
            join payable_invoice pi on b.id = pi.booking_id
            join payable_invoice_group_booking pigp on pi.id = pigp.payable_invoice_id
            join payable_invoice_group pig on pigp.payable_invoice_group_id = pig.id
        where b.status = 5 and b.payment_type = 'poa' and pig.paid_at is null
        group by a.id
    ) a_poa_invoice on a.id = a_poa_invoice.id
    left outer join
    (
        select a.id,
               sum(b.total) as poa_future_total,
               sum(case when array_to_json(array[b.details::json->'freeCancellation'])->>0 = '' then b.total else 0.0 end) as poa_nrf_future_total
        from bookings b
            join agencies a on b.agency_id = a.id
            left outer join payable_invoice pi on b.id = pi.booking_id
        where b.status = 5 and b.payment_type = 'poa' and pi.id is null
        group by a.id
    ) a_poa_future on a.id = a_poa_future.id where profile_id = (?)
`

type CreditLimitReportRecordFromDB struct {
	Id                   int     `json:"id"`
	Name                 string  `json:"name"`
	CreditLimit          float32 `json:"credit_limit"`
	CreditDeferLimit     float32 `json:"credit_defer_limit"`
	DeferredTotal        float32 `json:"deferred_total"`
	DeferredExpediaTotal float32 `json:"deferred_expedia_total"`
	PoaInvoiceTotal      float32 `json:"poa_invoice_total"`
	PoaInvoiceNrfTotal   float32 `json:"poa_nrf_invoice_total"`
	PoaFutureTotal       float32 `json:"poa_future_total"`
	PoaNrfFutureTotal    float32 `json:"poa_nrf_future_total"`
}
