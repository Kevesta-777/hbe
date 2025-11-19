package repository

import (
	"encoding/json"
	"fmt"
	"roomres/repository"
	"roomres/utils"
	"strings"

	. "roomres/api/model"

	"github.com/jinzhu/gorm"
)

type SupplierBookingRepository struct {
	BaseRepository
}

func NewSupplierBookingRepository(db *gorm.DB) *SupplierBookingRepository {
	rep := &SupplierBookingRepository{}
	rep.Db = db
	return rep
}

func (m *SupplierBookingRepository) FindMatchesWithBooking(searchItem *SupplierBookingSearch) (bookings []*SupplierBooking, count int, err error) {
	db := m.GetConnection()

	var args []interface{}

	offset := searchItem.Offset
	limit := searchItem.Limit

	forMatch := searchItem.QueryList.ForMatch
	profileId := searchItem.QueryList.ProfileId
	providerId := searchItem.QueryList.ProviderId
	dateFrom := utils.GetLocalProfileTime(profileIdForUTC, searchItem.QueryList.DateFrom)
	dateTo := utils.GetLocalProfileTime(profileIdForUTC, searchItem.QueryList.DateTo)

	isError := searchItem.QueryList.IsError
	isPriceMismatch := searchItem.QueryList.IsPriceMismatch
	isCancelpolicyMismatch := searchItem.QueryList.IsCancelpolicyMismatch

	differType := searchItem.QueryList.DifferType
	differValue := searchItem.QueryList.DifferValue

	whereStr := ""

	newBooking := []*SupplierBooking{}
	res := db.Model(&SupplierBooking{})
	res = res.Select(`supplierbookings.*, providers.name as providername, bookings.check_in as mycheckin, bookings.check_out as mycheckout, ` +
		`bookings.provider_total as myprovidertotal, bookings.details as mydetail`).
		Joins(`left join providers on providers.id = supplierbookings.provider_id left join bookings on bookings.id = supplierbookings.booking_id`)

	if providerId > 0 {
		if forMatch == "both" {
			if profileId > 0 {
				if differType == "dollar" {
					whereStr = (`supplierbookings.booking_id > 0 and supplierbookings.provider_id = ? and supplierbookings.profile_id = ? and ` +
						`(supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?)) and ` +
						`abs(bookings.provider_total - supplierbookings.total) > ?`)
					args = append(args, providerId)
					args = append(args, profileId)
					args = append(args, dateTo)
					args = append(args, dateFrom)
					args = append(args, differValue)
				} else if differType == "percent" {
					whereStr = (`supplierbookings.booking_id > 0 and supplierbookings.provider_id = ? and supplierbookings.profile_id = ? and ` +
						`(supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?)) and ` +
						`abs((bookings.provider_total - supplierbookings.total) / bookings.provider_total) * 100 >= ?`)
					args = append(args, providerId)
					args = append(args, profileId)
					args = append(args, dateTo)
					args = append(args, dateFrom)
					args = append(args, differValue)
				} else {
					whereStr = (`supplierbookings.booking_id > 0 and supplierbookings.provider_id = ? and supplierbookings.profile_id = ? and ` +
						`(supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?))`)
					args = append(args, providerId)
					args = append(args, profileId)
					args = append(args, dateTo)
					args = append(args, dateFrom)
				}

			} else {
				if differType == "dollar" {
					whereStr = (`supplierbookings.booking_id > 0 and supplierbookings.provider_id = ? and ` +
						`(supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?)) and ` +
						`abs(bookings.provider_total - supplierbookings.total) > ?`)
					args = append(args, providerId)
					args = append(args, dateTo)
					args = append(args, dateFrom)
					args = append(args, differValue)
				} else if differType == "percent" {
					whereStr = (`supplierbookings.booking_id > 0 and supplierbookings.provider_id = ? and ` +
						`(supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?)) and ` +
						`abs((bookings.provider_total - supplierbookings.total) / bookings.provider_total) * 100 >= ?`)
					args = append(args, providerId)
					args = append(args, dateTo)
					args = append(args, dateFrom)
					args = append(args, differValue)
				} else {
					whereStr = (`supplierbookings.booking_id > 0 and supplierbookings.provider_id = ? and ` +
						`(supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?))`)
					args = append(args, providerId)
					args = append(args, dateTo)
					args = append(args, dateFrom)
				}

			}
			errorConditions := []string{}
			if isError == 1 {
				errorConditions = append(errorConditions, "supplierbookings.is_error = 1")
			}
			if isPriceMismatch == 1 {
				errorConditions = append(errorConditions, "supplierbookings.is_mismatch_amount = 1")
			}
			if isCancelpolicyMismatch == 1 {
				errorConditions = append(errorConditions, "supplierbookings.is_mismatch_cancellation = 1")
			}
			if len(errorConditions) > 0 {
				whereStr += " and (" + strings.Join(errorConditions, " or ") + ")"
			}
		} else {
			if profileId > 0 {
				whereStr = (`supplierbookings.booking_id = 0 and supplierbookings.provider_id = ? and supplierbookings.profile_id = ? and ` +
					`(supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?))`)
				args = append(args, providerId)
				args = append(args, profileId)
				args = append(args, dateTo)
				args = append(args, dateFrom)
			} else {
				whereStr = (`supplierbookings.booking_id = 0 and supplierbookings.provider_id = ? and ` +
					`(supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?))`)
				args = append(args, providerId)
				args = append(args, dateTo)
				args = append(args, dateFrom)
			}
		}

	} else {
		if forMatch == "both" {
			if profileId > 0 {
				whereStr = (`supplierbookings.booking_id > 0 and supplierbookings.profile_id = ? and ` +
					`supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?)`)
				args = append(args, profileId)
				args = append(args, dateTo)
				args = append(args, dateFrom)
			} else {
				whereStr = (`supplierbookings.booking_id > 0 and ` +
					`supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?)`)
				args = append(args, dateTo)
				args = append(args, dateFrom)
			}

			errorConditions := []string{}
			if isError == 1 {
				errorConditions = append(errorConditions, "supplierbookings.is_error = 1")
			}
			if isPriceMismatch == 1 {
				errorConditions = append(errorConditions, "supplierbookings.is_mismatch_amount = 1")
			}
			if isCancelpolicyMismatch == 1 {
				errorConditions = append(errorConditions, "supplierbookings.is_mismatch_cancellation = 1")
			}
			if len(errorConditions) > 0 {
				whereStr += " and (" + strings.Join(errorConditions, " or ") + ")"
			}
		} else {
			if profileId > 0 {
				whereStr = (`supplierbookings.booking_id = 0 and supplierbookings.profile_id = ? and ` +
					`supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?)`)
				args = append(args, profileId)
				args = append(args, dateTo)
				args = append(args, dateFrom)
			} else {
				whereStr = (`supplierbookings.booking_id = 0 and ` +
					`supplierbookings.booking_date is not null and (supplierbookings.booking_date < ? and supplierbookings.booking_date >= ?)`)

				args = append(args, dateTo)
				args = append(args, dateFrom)
			}
		}

	}

	err = res.Where(whereStr, args...).Count(&count).Error
	if err == nil {
		if count > 0 {
			err = res.Order("supplierbookings.check_in DESC").Limit(limit).Offset(offset).Where(whereStr, args...).Find(&bookings).Error
		}
	}
	fmt.Println(whereStr, args)
	for _, booking := range bookings {
		json.Unmarshal([]byte(booking.MyDetail), &booking.MyDetailInfo)
		newBooking = append(newBooking, booking)
	}
	return newBooking, count, err
}

func (m *SupplierBookingRepository) Find(id int) (booking *SupplierBooking, err error) {
	db := m.GetConnection()

	b := &SupplierBooking{}
	res := db.Model(&SupplierBooking{})
	res = res.Select(`supplierbookings.*, providers.name as providername, bookings.check_in as mycheckin, bookings.check_out as mycheckout, ` +
		`bookings.provider_total as myprovidertotal, bookings.details as mydetail`).
		Joins(`left join providers on providers.id = supplierbookings.provider_id left join bookings on bookings.id = supplierbookings.booking_id`)

	err = res.First(b, id).Error

	json.Unmarshal([]byte(b.MyDetail), &b.MyDetailInfo)

	return b, err
}

func (m *SupplierBookingRepository) UpdateBookingId(booking *repository.SupplierBooking) (err error) {
	db := m.GetConnection()
	res := db.Model(&SupplierBooking{})

	err = res.Where("id = ?", booking.Id).Update("booking_id", booking.BookingId).Error

	return
}
