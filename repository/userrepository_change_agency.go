package repository

import (
	"fmt"
	"github.com/jinzhu/gorm"
)

func (m *UserRepository) ChangeAgency(userId, agencyFromId, agencyToId int) error {

	var err *gorm.DB

	ormDb := m.GetConnection()

	t := ormDb.Begin()

	err = t.Exec(`update bookings set agency_id = ? where user_id = ? and agency_id = ?`,
		agencyToId, userId, agencyFromId)

	if err.Error != nil {
		t.Rollback()
		return err.Error
	}

	fmt.Println("bookings, RowsAffected:", err.RowsAffected)

	err = t.Exec(`update transfer_bookings set agency_id = ? where user_id = ? and agency_id = ?`,
		agencyToId, userId, agencyFromId)

	if err.Error != nil {
		t.Rollback()
		return err.Error
	}

	fmt.Println("transfer_bookings, RowsAffected:", err.RowsAffected)

	err = t.Exec(`update itinerary set agency_id = ? where user_id = ? and agency_id = ?`,
		agencyToId, userId, agencyFromId)

	if err.Error != nil {
		t.Rollback()
		return err.Error
	}

	fmt.Println("itinerary, RowsAffected:", err.RowsAffected)

	err = t.Exec(`update itinerary_quota set agency_id = ?  where user_id = ? and agency_id = ?`,
		agencyToId, userId, agencyFromId)

	if err.Error != nil {
		t.Rollback()
		return err.Error
	}

	fmt.Println("itinerary_quota, RowsAffected:", err.RowsAffected)

	err = t.Exec(`update itinerary_range set agency_id = ? where user_id = ? and agency_id = ?`,
		agencyToId, userId, agencyFromId)

	if err.Error != nil {
		t.Rollback()
		return err.Error
	}

	fmt.Println("itinerary_range, RowsAffected:", err.RowsAffected)

	err = t.Exec(`update loyalty_earning set agency_id = ? where user_id = ? and agency_id = ?`,
		agencyToId, userId, agencyFromId)

	if err.Error != nil {
		t.Rollback()
		return err.Error
	}

	fmt.Println("loyalty_earning, RowsAffected:", err.RowsAffected)

	err = t.Exec(`update user_transaction set agency_id = ? where user_id = ? and agency_id = ?`,
		agencyToId, userId, agencyFromId)

	if err.Error != nil {
		t.Rollback()
		return err.Error
	}

	fmt.Println("user_transaction, RowsAffected:", err.RowsAffected)

	err = t.Exec(`update payment_methods set agency_id = ? where user_id = ? and agency_id = ?`,
		agencyToId, userId, agencyFromId)

	if err.Error != nil {
		t.Rollback()
		return err.Error
	}

	fmt.Println("payment_methods, RowsAffected:", err.RowsAffected)

	err = t.Exec(`update user_profile_extend set agency_id = ? where user_id = ? and agency_id = ?`,
		agencyToId, userId, agencyFromId)

	if err.Error != nil {
		t.Rollback()
		return err.Error
	}

	fmt.Println("user_profile_extend, RowsAffected:", err.RowsAffected)

	err = t.Exec(`update user_tracking set agency_id = ? where user_id = ? and agency_id = ?`,
		agencyToId, userId, agencyFromId)

	if err.Error != nil {
		t.Rollback()
		return err.Error
	}

	fmt.Println("user_tracking, RowsAffected:", err.RowsAffected)

	err = t.Exec(`update usereventracker set agency_id = ? where user_id = ? and agency_id = ?`,
		agencyToId, userId, agencyFromId)

	if err.Error != nil {
		t.Rollback()
		return err.Error
	}

	fmt.Println("usereventracker, RowsAffected:", err.RowsAffected)

	err = t.Exec(`update users set agency_id = ?  where id = ?  and agency_id = ?`,
		agencyToId, userId, agencyFromId)

	if err.Error != nil {
		t.Rollback()
		return err.Error
	}

	fmt.Println("users, RowsAffected:", err.RowsAffected)

	err = t.Exec(`update strategygroup_agency_user set agency_id = ? where user_id = ? and agency_id = ?`,
		agencyToId, userId, agencyFromId)

	if err.Error != nil {
		t.Rollback()
		return err.Error
	}

	fmt.Println("strategygroup_agency_user, RowsAffected:", err.RowsAffected)

	err = t.Commit()

	return err.Error

}

/*
update bookings set agency_id = 5128 where user_id = 41542 and agency_id = 5138;
update transfer_bookings set agency_id = 5128 where user_id = 41542 and agency_id = 5138;
update itinerary set agency_id = 5128 where user_id = 41542 and agency_id = 5138;
update itinerary_quota set agency_id = 5128  where user_id = 41542 and agency_id = 5138;
update itinerary_range set agency_id = 5128 where user_id = 41542 and agency_id = 5138;
update loyalty_earning set agency_id = 5128 where user_id = 41542 and agency_id = 5138;
update user_transaction set agency_id = 5128 where user_id = 41542 and agency_id = 5138;
update payment_methods set agency_id = 5128 where user_id = 41542 and agency_id = 5138;
update user_profile_extend set agency_id = 5128 where user_id = 41542 and agency_id = 5138;
update user_tracking set agency_id = 5128 where user_id = 41542 and agency_id = 5138;
update usereventracker set agency_id = 5128 where user_id = 41542 and agency_id = 5138;
update users set agency_id = 5128  where id = 41542  and agency_id = 5138;
update strategygroup_agency_user set agency_id = 5128 where user_id = 41542  and agency_id = 5138;
*/
