package repository

func (m *LoyaltyEarningRepository) ListForMarketingPoint(agencyId, userId, limit, offset int) ([]*LoyaltyEarningForRead, int, error) {

	ormDb := m.GetConnection()

	var loyaltyEarnings []*LoyaltyEarningForRead
	var count SingleCounter
	var err error

	ormDb.Raw(`
	select count(*) as counter
	from loyalty_earning le
	where (le.agency_id = ? and le.user_id = ? and le.status = 1 and le.object_type = 2)
	`, agencyId, userId).Scan(&count)

	err = ormDb.Limit(limit).Offset(offset).Order("le.created_at desc").Raw(`
			select le.*, u.firstname, u.lastname 
			from loyalty_earning le
			left join users u on le.user_granted_by_id = u.id
			where le.agency_id = ? and le.user_id = ? and le.status = 1 and le.object_type = 2 
    	`, agencyId, userId).Find(&loyaltyEarnings).Error

	return loyaltyEarnings, count.Counter, err
}
