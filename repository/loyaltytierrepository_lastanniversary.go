package repository

import (
	"database/sql"
	"roomres/utils"
	"time"
)

type UserLoyaltyJoiningDateInfo struct {
	UserId                  sql.NullInt64  `gorm:"column:id"`
	AgencyId                sql.NullInt64  `gorm:"column:agency_id"`
	ProfileId               sql.NullInt64  `gorm:"column:profile_id"`
	Created                 utils.NullTime `gorm:"column:created_at"`
	Activated               utils.NullTime `gorm:"column:activated"`
	LoyaltyActivatedAt      utils.NullTime `gorm:"column:loyalty_activated_at"`
	UserLoyaltyActivationAt utils.NullTime `gorm:"column:user_loyalty_activation_at"`
}

func (m *LoyaltyTierRepository) GetLoyaltyJoiningDate(userId int64) *UserLoyaltyJoiningDateInfo {

	ormDb := m.GetConnection()

	loyaltyJoiningDateInfo := &UserLoyaltyJoiningDateInfo{}

	result := ormDb.Raw(`
		select case
		when u.activated is null then
			case
				when a.loyalty_activated_at < u.created_at then u.created_at
				else a.loyalty_activated_at
				end
		else
			case
				when a.loyalty_activated_at < u.activated then u.activated
				else a.loyalty_activated_at
				end
		end as user_loyalty_activation_at,
		a.loyalty_activated_at,
		u.activated,
		u.created_at,
		u.id,
		u.agency_id,
		a.profile_id
		from users u
		  join agencies a on u.agency_id = a.id
		where u.status = 1
		and a.status = 1 and u.id = ?
	`, userId).Scan(&loyaltyJoiningDateInfo)

	if result.RecordNotFound() {
		return nil
	}

	return loyaltyJoiningDateInfo
}

type UserLoyaltyLastAnniversaryInfo struct {
	UserId       int `gorm:"column:user_id"`
	ProfileId    int `gorm:"column:profile_id"`
	Status       int `gorm:"column:status"`
	BookingCount int `gorm:"column:booking_count"`
}

func (m *LoyaltyTierRepository) GetNumberOfBookingsForLastAnniversary(
	userId int,
	profileId int,
	lastAnniversaryDate *time.Time) (prevInfo *UserLoyaltyLastAnniversaryInfo, nextInfo *UserLoyaltyLastAnniversaryInfo) {

	ormDb := m.GetConnection()

	userLoyaltyLastAnniversaryPrevInfo := &UserLoyaltyLastAnniversaryInfo{}
	userLoyaltyLastAnniversaryNextInfo := &UserLoyaltyLastAnniversaryInfo{}

	result := ormDb.Raw(`
	WITH BookingCounts AS (
        SELECT
          user_id,
          profile_id,
          COUNT(id) AS booking_count
        FROM
          bookings
        WHERE
          product_type_id = 1
          AND (status = 5 OR status = 12)
          AND user_id = ?
          AND (paid_at >= ?::timestamp - interval '1 year'
          AND paid_at < ?::timestamp)
          AND profile_id = ?
        GROUP BY user_id, profile_id
      )
      SELECT
        bc.user_id,
        bc.profile_id,
        CASE
          WHEN (bc.booking_count > lt1.bookings_per_year AND bc.booking_count < lt2.bookings_per_year) THEN lt1.tier_level
          WHEN (bc.booking_count >= lt2.bookings_per_year AND bc.booking_count < lt3.bookings_per_year) THEN lt2.tier_level
          ELSE 3
        END AS status,
		bc.booking_count
      FROM
        BookingCounts bc
      JOIN loyalty_tier_level lt1 ON bc.profile_id = lt1.profile_id AND lt1.tier_level = 1
      JOIN loyalty_tier_level lt2 ON bc.profile_id = lt2.profile_id AND lt2.tier_level = 2
      JOIN loyalty_tier_level lt3 ON bc.profile_id = lt3.profile_id AND lt3.tier_level = 3
	`, userId, lastAnniversaryDate, lastAnniversaryDate, profileId).Scan(&userLoyaltyLastAnniversaryPrevInfo)

	if result.RecordNotFound() {
		prevInfo = &UserLoyaltyLastAnniversaryInfo{
			UserId:       userId,
			ProfileId:    profileId,
			Status:       1,
			BookingCount: 0,
		}
	} else {
		prevInfo = userLoyaltyLastAnniversaryPrevInfo
	}

	result = ormDb.Raw(`
	WITH BookingCounts AS (
        SELECT
          user_id,
          profile_id,
          COUNT(id) AS booking_count
        FROM
          bookings
        WHERE
          product_type_id = 1
          AND (status = 5 OR status = 12)
          AND user_id = ?
          AND (paid_at >= ?::timestamp
          AND paid_at < now())
          AND profile_id = ?
        GROUP BY user_id, profile_id
      )
      SELECT
        bc.user_id,
        bc.profile_id,
        CASE
          WHEN (bc.booking_count > lt1.bookings_per_year AND bc.booking_count < lt2.bookings_per_year) THEN lt1.tier_level
          WHEN (bc.booking_count >= lt2.bookings_per_year AND bc.booking_count < lt3.bookings_per_year) THEN lt2.tier_level
          ELSE 3
        END AS status,
		bc.booking_count
      FROM
        BookingCounts bc
      JOIN loyalty_tier_level lt1 ON bc.profile_id = lt1.profile_id AND lt1.tier_level = 1
      JOIN loyalty_tier_level lt2 ON bc.profile_id = lt2.profile_id AND lt2.tier_level = 2
      JOIN loyalty_tier_level lt3 ON bc.profile_id = lt3.profile_id AND lt3.tier_level = 3
	`, userId, lastAnniversaryDate, profileId).Find(&userLoyaltyLastAnniversaryNextInfo)

	if result.RecordNotFound() {
		nextInfo = &UserLoyaltyLastAnniversaryInfo{
			UserId:       userId,
			ProfileId:    profileId,
			Status:       1,
			BookingCount: 0,
		}
	} else {
		nextInfo = userLoyaltyLastAnniversaryNextInfo
	}

	return prevInfo, nextInfo
}
