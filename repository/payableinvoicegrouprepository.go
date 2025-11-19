package repository

import (
	"fmt"
	"roomres/utils"
	"time"
)

type PayableInvoiceGroup struct {
	Id          int            `json:"id" gorm:"primary_key;column:id"`
	AgencyId    int            `json:"agencyId" gorm:"column:agency_id"`
	PoaDateId   int            `json:"poaDateId" gorm:"column:poa_date_id"`
	TotalAmount float32        `json:"total_amount" gorm:"column:total_amount"`
	PaidAt      utils.NullTime `json:"paid_at" gorm:"column:paid_at"`
	CreatedAt   time.Time      `json:"created_at" gorm:"column:created_at"`
	ReportAt    time.Time      `json:"report_at" gorm:"column:report_at"`

	PayableInvoices []*PayableInvoice `gorm:"-"`
}

type PayableInvoiceGroupView struct {
	PayableInvoiceGroup

	AgencyName   string    `json:"agencyName" gorm:"column:agencyname"`
	PoaDateValue time.Time `json:"poaDateValue" gorm:"column:poa_date_value"`
}

type PoaInvoiceFilterRequest struct {
	StartDate time.Time `json:"startDate"`
	EndDate   time.Time `json:"endDate"`
	PageSize  int       `json:"pageSize"`
	Page      int       `json:"page"`
	Offset    int       `json:"offset"`
	Paid      bool      `json:"paid"`
}

// type PayableInvoiceGroupReport struct {
// 	Id                     int       `json:"id"`
// 	AgencyId               int       `json:"agencyId" gorm:"column:agency_id"`
// 	AgencyName			   string    `json:"agency_name" gorm:"column:agency_name"`
// 	TotalAmount            float32   `json:"total_amount" gorm:"column:total_amount"`
// 	PaidAt             	   time.Time `json:"paid_at"`
// 	CreatedAt              time.Time `json:"created_at"`
// 	ReportAt               time.Time `json:"report_at"`
// }

func (m *PayableInvoiceGroup) TableName() string {
	return "payable_invoice_group"
}

type IPayableInvoiceGroupRepository interface {
	Get(id int) *PayableInvoiceGroupView
	GetByPoaDateId(paid bool, agencyId, poaDateId int) []*PayableInvoiceGroupView
	GetByAgencyId(agencyId int) []*PayableInvoiceGroup
	List(paid bool) []*PayableInvoiceGroup
	PaginatedList(paid bool, limit int64, offset int64) ([]*PayableInvoiceGroupView, int64)
	Filter(paid bool, limit int64, offset int64, startDate time.Time, endDate time.Time, agencyId, poaDateId int, searchType int) ([]*PayableInvoiceGroupView, int64)
	Save(payableInvoiceGroup *PayableInvoiceGroup) *PayableInvoiceGroup
	SetPaid(payableInvoiceId int, paid bool) *PayableInvoiceGroup

	SaveGroupAndInvoices(payableInvoiceGroup *PayableInvoiceGroup) error
}

func (m *PayableInvoiceGroupRepository) List(paid bool) []*PayableInvoiceGroup {

	ormDb := m.GetConnection()
	var payableInvoiceGroups []*PayableInvoiceGroup
	res := ormDb.Model(&PayableInvoiceGroup{})
	res = res.Select(`payable_invoice_group.*, agencies.name as agencyname`).
		Joins(`left join agencies on agencies.id = payable_invoice_group.agency_id`)
	if paid {
		res.Where("report_at is not null").Find(&payableInvoiceGroups)

	} else {
		ormDb.Where("report_at is null").Find(&payableInvoiceGroups)
	}
	return payableInvoiceGroups
}

func (m *PayableInvoiceGroupRepository) PaginatedList(paid bool, limit int64, offset int64) ([]*PayableInvoiceGroupView, int64) {
	var count int64 = 0
	ormDb := m.GetConnection()
	var payableInvoiceGroups []*PayableInvoiceGroupView
	res := ormDb.Model(&PayableInvoiceGroupView{})
	res = res.Select(`payable_invoice_group.*, agencies.name as agencyname`).
		Joins(`left join agencies on agencies.id = payable_invoice_group.agency_id`)

	if paid {
		res.Where("not paid_at is null").Count(&count)
		res.Where("not paid_at is null").Order("payable_invoice_group.created_at").Limit(20).Offset(offset).Where("report_at is not null").Find(&payableInvoiceGroups)

	} else {
		res.Where("paid_at is null").Count(&count)
		res.Where("paid_at is null").Order("payable_invoice_group.created_at").Limit(20).Offset(offset).Where("report_at is not null").Find(&payableInvoiceGroups)
	}
	return payableInvoiceGroups, count
}

func (m *PayableInvoiceGroupRepository) Filter(paid bool, limit int64, offset int64, startDate time.Time, endDate time.Time, agencyId, poaDateId int, searchType int) ([]*PayableInvoiceGroupView, int64) {

	var count int64 = 0
	ormDb := m.GetConnection()
	var payableInvoiceGroups []*PayableInvoiceGroupView
	res := ormDb.Model(&PayableInvoiceGroupView{})

	res = res.Select(`payable_invoice_group.*, agencies.name as agencyname, poa_date.date_value as poa_date_value`).
		Joins(`left join agencies on agencies.id = payable_invoice_group.agency_id left join poa_date on poa_date.id = payable_invoice_group.poa_date_id`)

	if searchType == 2 {
		res = res.Where("payable_invoice_group.report_at <= ? and payable_invoice_group.report_at >= ?", endDate.Format("2006-01-02 15:04:05"), startDate.Format("2006-01-02 15:04:05"))
	}
	if searchType == 3 {
		res = res.Where("payable_invoice_group.paid_at <= ? and payable_invoice_group.paid_at >= ?", endDate.Format("2006-01-02 15:04:05"), startDate.Format("2006-01-02 15:04:05"))
	}

	if agencyId > 0 {
		res = res.Where("agencies.id = ?", agencyId)
	}

	if searchType == 4 && poaDateId > 0 {
		res = res.Where("poa_date.id = ?", poaDateId)
	}
	if paid {
		res.Where("not paid_at is null").Count(&count)
		res.Where("not paid_at is null and paid_at > '0001-01-01 00:00:00'").Order("payable_invoice_group.created_at").Where("report_at is not null").Find(&payableInvoiceGroups)
		//Limit(200).Offset(offset)

	} else {
		res.Where("paid_at is null").Count(&count)
		res.Where("paid_at is null or paid_at = '0001-01-01 00:00:00'").Order("payable_invoice_group.created_at").Where("report_at is not null").Find(&payableInvoiceGroups)
		//Limit(200).Offset(offset)
	}

	return payableInvoiceGroups, count
}

// func (m *PayableInvoiceGroupRepository) ReportList(paid bool) []*PayableInvoiceGroupReport {

// 	ormDb := m.GetConnection()
// 	var payableInvoiceGroups []*PayableInvoiceGroupReport
// 	if paid==true {
// 		ormDb.Where("report_at is not null").Find(&payableInvoiceGroups)

// 	} else{
// 		ormDb.Where("report_at is null").Find(&payableInvoiceGroups)
// 	}
// 	return payableInvoiceGroups
// }

func (m *PayableInvoiceGroupRepository) Get(id int) *PayableInvoiceGroupView {

	ormDb := m.GetConnection()
	// var payableInvoiceGroup *PayableInvoiceGroup
	payableInvoiceGroup := &PayableInvoiceGroupView{}
	res := ormDb.Model(&PayableInvoiceGroupView{})
	res = res.Select(`payable_invoice_group.*, agencies.name as agencyname`).
		Joins(`left join agencies on agencies.id = payable_invoice_group.agency_id`)
	res.Where("payable_invoice_group.id=?", id).First(payableInvoiceGroup)
	return payableInvoiceGroup
}

func (m *PayableInvoiceGroupRepository) GetByAgencyId(agencyId int) []*PayableInvoiceGroup {

	ormDb := m.GetConnection()
	var payableInvoiceGroup []*PayableInvoiceGroup
	ormDb.Where("agency_id=?", agencyId).Find(&payableInvoiceGroup)
	return payableInvoiceGroup

}

func (m *PayableInvoiceGroupRepository) SetPaid(payableInvoiceId int, paid bool) *PayableInvoiceGroup {

	ormDb := m.GetConnection()

	var payableInvoiceGroup PayableInvoiceGroup

	if ormDb.First(&payableInvoiceGroup, payableInvoiceId).RecordNotFound() {
		return nil
	} else {
		payableInvoiceGroup.PaidAt = utils.NullTime{Time: time.Now(), Valid: true}
		ormDb.Save(payableInvoiceGroup)
		return &payableInvoiceGroup
	}

}

func (m *PayableInvoiceGroupRepository) Save(payableInvoiceGroup *PayableInvoiceGroup) *PayableInvoiceGroup {

	ormDb := m.GetConnection()

	currentRecord := m.Get(payableInvoiceGroup.Id)

	if currentRecord == nil {
		ormDb.Create(payableInvoiceGroup)
	} else {
		ormDb.Save(payableInvoiceGroup)
	}

	return payableInvoiceGroup
}

func (m *PayableInvoiceGroupRepository) SaveGroupAndInvoices(payableInvoiceGroup *PayableInvoiceGroup) error {

	ormDb := m.GetConnection()

	trn := ormDb.Begin()

	err := trn.Save(payableInvoiceGroup)

	if err.Error != nil {
		fmt.Println("SaveGroupAndInvoices ormDb.Save(payableInvoiceGroup)", err.Error)
		return err.Error
	}

	for _, invoice := range payableInvoiceGroup.PayableInvoices {

		err = trn.Save(invoice)

		if err.Error != nil {
			fmt.Println("SaveGroupAndInvoices Save(invoice)", invoice, err.Error)
			return err.Error
		}

		payableInvoiceGroupBooking := &PayableInvoiceGroupBooking{}
		payableInvoiceGroupBooking.PayableInvoiceID = invoice.Id
		payableInvoiceGroupBooking.PayableInvoiceGroupID = payableInvoiceGroup.Id

		err = trn.Save(payableInvoiceGroupBooking)

		if err.Error != nil {
			fmt.Println("SaveGroupAndInvoices Save(payableInvoiceGroupBooking)", payableInvoiceGroupBooking, err.Error)
			return err.Error
		}

	}

	return trn.Commit().Error
}

func (m *PayableInvoiceGroupRepository) GetByPoaDateId(paid bool, agencyId, poaDateId int) []*PayableInvoiceGroupView {

	ormDb := m.GetConnection()
	var payableInvoiceGroups []*PayableInvoiceGroupView
	res := ormDb.Model(&PayableInvoiceGroupView{})

	res = res.Select(`payable_invoice_group.*, agencies.name as agencyname, poa_date.date_value as poa_date_value`).
		Joins(`left join agencies on agencies.id = payable_invoice_group.agency_id left join poa_date on poa_date.id = payable_invoice_group.poa_date_id`)

	if agencyId > 0 {
		res = res.Where("agencies.id = ?", agencyId)
	}

	if poaDateId > 0 {
		res = res.Where("poa_date.id = ?", poaDateId)
	}
	if paid {
		res.Where("not paid_at is null and paid_at > '0001-01-01 00:00:00'").Order("payable_invoice_group.created_at").Where("report_at is not null").Find(&payableInvoiceGroups)

	} else {
		res.Where("paid_at is null or paid_at = '0001-01-01 00:00:00'").Order("payable_invoice_group.created_at").Where("report_at is not null").Find(&payableInvoiceGroups)
	}

	return payableInvoiceGroups
}

type PayableInvoiceGroupRepository struct {
	BaseRepository
}

func NewPayableInvoiceGroupRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *PayableInvoiceGroupRepository {

	rep := &PayableInvoiceGroupRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}
