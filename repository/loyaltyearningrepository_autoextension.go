package repository

func (m *LoyaltyEarningRepository) AutoExtension() error {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`
		update loyalty_earning
		set
			expire_at = expiration.expiration_date
		from loyalty_earning le
			join
			(
				select
					b.user_id, b.agency_id, max(b.check_out) + interval '1 year' as expiration_date
				from bookings b
				where b.status in (5,14)
				group by b.user_id, b.agency_id
			) expiration on le.user_id = expiration.user_id and le.agency_id = expiration.agency_id
			left outer join bookings b on le.object_id = b.id
		where le.expire_at > now() and le.status in (1,2)
			and not b.id is null and b.status in (5,14) and le.expire_at != expiration.expiration_date
			and loyalty_earning.id = le.id
	`)

	return err.Error
}
