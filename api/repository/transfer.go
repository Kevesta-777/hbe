package repository

import (
	"bytes"
	"encoding/json"
	"fmt"
	"roomres/model"
	"roomres/repository"
	"strconv"
	"time"

	. "roomres/api/model"
	"roomres/utils"

	"github.com/jinzhu/gorm"
)

type TransferRepository struct {
	BaseRepository
}

func NewTransferRepository(db *gorm.DB) *TransferRepository {
	rep := &TransferRepository{}
	rep.Db = db
	return rep
}

func (m *TransferRepository) Update(transfer *repository.TransferBooking) (err error) {
	db := m.GetConnection()

	err = db.Table("transfer_bookings").Save(transfer).Error
	return
}

func (m *TransferRepository) UpdatePickupDate(transferID int, pickupDate time.Time) (err error) {
	db := m.GetConnection()
	err = db.Table("transfer_bookings").Where("id = ?", transferID).Update("pickup_oneway", pickupDate).Error
	return
}

func (m *TransferRepository) FindTransfers(searchItem *BookingAllSearch) (transfers []*Transfer, count int, err error) {
	db := m.GetConnection()
	newTransfer := []*Transfer{}

	query := &bytes.Buffer{}

	queryStr := searchItem.Query
	offset := searchItem.Offset
	limit := searchItem.Limit

	agencyId := searchItem.FilterList.AgencyId
	profileId := searchItem.FilterList.ProfileId
	affiliateProfileId := searchItem.FilterList.AffiliateProfileId
	status := searchItem.FilterList.Status

	searchItem.FilterList.DateFrom = utils.AdjustYMD(searchItem.FilterList.DateFrom).AddDate(0, 0, 1)
	searchItem.FilterList.DateTo = utils.AdjustYMD(searchItem.FilterList.DateTo).AddDate(0, 0, 1)

	dateFrom := utils.ConvertLocalToUTC(profileIdForUTC, searchItem.FilterList.DateFrom)
	dateTo := utils.ConvertLocalToUTC(profileIdForUTC, searchItem.FilterList.DateTo)

	stayedOnly := searchItem.FilterList.StayedOnly
	whichDate := searchItem.FilterList.WhichDate

	res := db.Model(&Transfer{})
	res = res.Select(`transfer_bookings.*, users.username as username, bookings.payment_ref, bookings.paid_at, activepropertylist."Name" as hotelname, itinerary.hold_at as hold_at, ` +
		`itinerary.status as itinerary_status, itinerary.cancellation_deadline as itinerary_cancellation_deadline, agencies.name as agencyname`).
		Joins(`left join users on users.id = transfer_bookings.user_id left join bookings on bookings.id = transfer_bookings.id left join activepropertylist on activepropertylist."EANHotelID" = transfer_bookings.hotel_id ` +
			`left join itinerary on itinerary.id = transfer_bookings.itinerary_id left join agencies on agencies.id = transfer_bookings.agency_id`)

	whereStr := ""
	var args []interface{}

	queryInt, err := strconv.ParseInt(queryStr, 10, 32)

	if err != nil {
		if queryStr != "" {
			whereStr = ("(transfer_bookings.booking_reference = ? or transfer_bookings.itinerary_code = ?)")
			args = append(args, queryStr)
			args = append(args, queryStr)
		} else { // query == ""
			if whichDate == "create date" {
				query.WriteString("(transfer_bookings.created_at is not null and (transfer_bookings.created_at < ? and transfer_bookings.created_at >= ?))")
				args = append(args, dateTo)
				args = append(args, dateFrom)
			} else {
				query.WriteString("1=1")
			}

			if agencyId > 0 {
				query.WriteString(" and ")
				query.WriteString("transfer_bookings.agency_id = ?")
				args = append(args, agencyId)
			}

			if profileId > 0 {
				query.WriteString(" and ")
				query.WriteString("transfer_bookings.profile_id = ?")
				args = append(args, profileId)
			}
			if affiliateProfileId > 0 {
				query.WriteString(" and ")
				query.WriteString("transfer_bookings.affiliate_profile_id = ?")
				args = append(args, affiliateProfileId)
			}
			if status > 0 {
				if status == BookingStatusConfirmedAndPending {
					query.WriteString(" and ")
					query.WriteString("transfer_bookings.status = ? or transfer_bookings.status = 5")
					args = append(args, BookingStatusPending)
				} else {
					query.WriteString(" and ")
					query.WriteString("transfer_bookings.status = ?")
					args = append(args, status)
				}
			} else {
				query.WriteString(" and ")
				query.WriteString("transfer_bookings.status = ?")
				args = append(args, BookingStatusConfirmed)
			}

			if stayedOnly {
				query.WriteString(" and ")
				query.WriteString("transfer_bookings.created_at < now()")
			}

		}

	} else if err == nil {
		query.WriteString("(transfer_bookings.id = ? or transfer_bookings.booking_reference = ? or transfer_bookings.itinerary_code = ?)")
		args = append(args, queryInt)
		args = append(args, queryStr)
		args = append(args, queryStr)
	}

	whereStr = fmt.Sprintf("%s", query.String())

	err = res.Where(whereStr, args...).Count(&count).Error
	if err == nil {
		if count > 0 {
			err = res.Order("id DESC").Limit(limit).Offset(offset).Where(whereStr, args...).Find(&transfers).Error
		} else {
			if queryStr != "" {
				query = &bytes.Buffer{}
				args = []interface{}{}
				query.WriteString("(transfer_bookings.firstname = ? or transfer_bookings.lastname = ? or transfer_bookings.email = ?)")
				args = append(args, query)
				args = append(args, query)
				args = append(args, query)
				err = res.Where(whereStr, args...).Count(&count).Error
				if err == nil {
					if count > 0 {
						err = res.Order("id DESC").Limit(limit).Offset(offset).Where(whereStr, args...).Find(&transfers).Error
					} else {
						query = &bytes.Buffer{}
						args = []interface{}{}
						query.WriteString("to_tsvector('english', transfer_bookings.id || ' ' ||  transfer_bookings.itinerary_code || ' ' || transfer_bookings.booking_reference || ' ' || transfer_bookings.firstname || ' ' || transfer_bookings.lastname || ' ' || transfer_bookings.email) @@ to_tsquery('english', ?)")
						err = res.Where(whereStr, query).Count(&count).Error
						if count > 0 && err == nil {
							err = res.Order("id DESC").Limit(limit).Offset(offset).Where(whereStr, query).Find(&transfers).Error
						}
					}
				}
			} else {
				return nil, 0, nil
			}
		}
	}

	for _, transfer := range transfers {
		transfer.CancelledAt = utils.GetLocalCompanyTime(transfer.CancelledAt)
		transfer.CreatedAt = utils.GetLocalCompanyTime(transfer.CreatedAt)
		transfer.UpdatedAt = utils.GetLocalCompanyTime(transfer.UpdatedAt)
		details := &model.TransferDetails{}
		err := json.Unmarshal([]byte(transfer.DetailsJson), &details)
		if err == nil &&
			details != nil &&
			details.BookingRequest != nil &&
			details.BookingRequest.Request != nil &&
			details.BookingRequest.Request.Transfers != nil {
			transfer.TransferInfo = details.BookingRequest.Request.Transfers
		} else {
			transfer.TransferInfo = []*model.Transfer{nil}
		}
		transfer.DetailsJson = ""
		newTransfer = append(newTransfer, transfer)
	}
	return newTransfer, count, err
}

func (m *TransferRepository) Find(id int) (transfer *Transfer, err error) {

	db := m.GetConnection()
	res := db.Model(&Transfer{})
	res = res.Select(`
		transfer_bookings.id, transfer_bookings.agency_id, transfer_bookings.user_id, 
		transfer_bookings.booking_reference, transfer_bookings.order_reference, transfer_bookings.no_transfers, 
		transfer_bookings.date_entered, transfer_bookings.pdf_voucher, transfer_bookings.html_voucher, 
		transfer_bookings.agency, transfer_bookings.clerk, transfer_bookings.email, 
		transfer_bookings.title, transfer_bookings.firstname, transfer_bookings.lastname, 
		transfer_bookings.telephone, transfer_bookings.currency, transfer_bookings.sale_price, 
		transfer_bookings.net_price, transfer_bookings.total_price, transfer_bookings.transaction_fee, 
		transfer_bookings.carbon_offset, transfer_bookings.option_extras, transfer_bookings.credit_amount, 
		transfer_bookings.itinerary_id, transfer_bookings.created_at, transfer_bookings.updated_at, 
		transfer_bookings.transfers, transfer_bookings.status, transfer_bookings.itinerary_code, 
		transfer_bookings.cancelled_at, transfer_bookings.details, transfer_bookings.hotel_id, 
		transfer_bookings.profile_id, transfer_bookings.affiliate_profile_id, transfer_bookings.pickup_oneway, transfer_bookings.product_type_id, 
		users.username as username, bookings.payment_ref, bookings.payment_type, bookings.paid_at, bookings.total, bookings.provider_total, ` +
		`activepropertylist."Name" as hotelname, itinerary.hold_at as hold_at, itinerary.pay_by_date as pay_by_date, itinerary.requested_payment_method as requested_payment_method, itinerary.status as itinerary_status, itinerary.cancellation_deadline as itinerary_cancellation_deadline, agencies.name as agencyname,` +
		`(select SUM(supplierstatementbooking.amount_paid) from supplierstatementbooking where supplierstatementbooking.booking_id = transfer_bookings.id) as aggregated_statement_total, ` +
		`(select COUNT(supplierstatementbooking.id) from supplierstatementbooking where supplierstatementbooking.booking_id = transfer_bookings.id) as aggregated_statement_count`).
		Joins(`left join users on users.id = transfer_bookings.user_id 
			   left join bookings on bookings.id = transfer_bookings.id
		       left join activepropertylist on activepropertylist."EANHotelID" = transfer_bookings.hotel_id 
			   left join itinerary on itinerary.id = transfer_bookings.itinerary_id 
			   left join agencies on agencies.id = transfer_bookings.agency_id`)

	b := &Transfer{}
	err = res.First(b, id).Error
	b.CancelledAt = utils.GetLocalCompanyTime(b.CancelledAt)
	b.CreatedAt = utils.GetLocalCompanyTime(b.CreatedAt)
	b.UpdatedAt = utils.GetLocalCompanyTime(b.UpdatedAt)
	details := &model.TransferDetails{}
	err = json.Unmarshal([]byte(b.DetailsJson), &details)
	if err == nil &&
		details != nil &&
		details.BookingRequest != nil &&
		details.BookingRequest.Request != nil &&
		details.BookingRequest.Request.Transfers != nil {
		b.TransferInfo = details.BookingRequest.Request.Transfers
	} else {
		b.TransferInfo = []*model.Transfer{nil}
	}
	//b.DetailsJson
	return b, err
}

func (m *TransferRepository) GetTransferDetailsJSON(id int) (string, error) {
	db := m.GetConnection()
	type TransferJSON struct {
		Details string `gorm:"column:details"`
	}
	var transferJson TransferJSON
	err := db.Raw(`SELECT details from transfer_bookings where id=?`, id).Scan(&transferJson).Error
	return transferJson.Details, err
}

func (m *TransferRepository) UpdateTransferDetailsJSON(id int, transferDetails string) (err error) {
	db := m.GetConnection()
	err = db.Model(Transfer{}).Where("id=?", id).Update("details", transferDetails).Error
	return
}

func (m *TransferRepository) Get(id int) (transfer *Transfer, err error) {

	db := m.GetConnection()
	res := db.Model(&Transfer{})
	res = res.Select(`transfer_bookings.*, users.username as username, bookings.payment_ref, bookings.paid_at, activepropertylist."Name" as hotelname, itinerary.hold_at as hold_at, ` +
		`itinerary.status as itinerary_status, itinerary.cancellation_deadline as itinerary_cancellation_deadline, agencies.name as agencyname`).
		Joins(`left join users on users.id = transfer_bookings.user_id left join bookings on bookings.id = transfer_bookings.id left join activepropertylist on activepropertylist."EANHotelID" = transfer_bookings.hotel_id ` +
			`left join itinerary on itinerary.id = transfer_bookings.itinerary_id left join agencies on agencies.id = transfer_bookings.agency_id`)

	b := &Transfer{}
	err = res.First(b, id).Error
	b.CancelledAt = utils.GetLocalCompanyTime(b.CancelledAt)
	b.CreatedAt = utils.GetLocalCompanyTime(b.CreatedAt)
	b.UpdatedAt = utils.GetLocalCompanyTime(b.UpdatedAt)
	return b, err
}
