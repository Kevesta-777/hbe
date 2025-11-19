package repository

import (
	"strconv"
	"time"
)

type SupplierStatementBooking struct {
	Id                  int       `gorm:"primary_key;column:id"`
	SupplierStatementId int       `gorm:"column:supplierstatement_id"`
	AmountPaid          float32   `gorm:"column:amount_paid"`
	BookingDate         time.Time `gorm:"column:booking_date"`
	BookingId           int       `gorm:"column:booking_id"`
	SupplierRef         string    `gorm:"column:supplier_ref"`
	RegisteredByUserId  int       `gorm:"column:registered_by_user_id"`
	CreatedAt           time.Time `gorm:"column:created_at"`
	UpdatedAt           time.Time `gorm:"column:updated_at"`

	Firstname string `gorm:"column:firstname"`
	Lastname  string `gorm:"column:lastname"`
}

type SupplierStatementBookingFlat struct {
	SupplierStatementBooking

	SupplierStatementRef string `gorm:"column:supplier_statement_ref"`
	ProviderName         string `gorm:"column:provider_name"`
}

type SupplierStatementBookingForWrite struct {
	Id                  int       `gorm:"primary_key;column:id"`
	SupplierStatementId int       `gorm:"column:supplierstatement_id"`
	AmountPaid          float32   `gorm:"column:amount_paid"`
	BookingDate         time.Time `gorm:"column:booking_date"`
	BookingId           int       `gorm:"column:booking_id"`
	SupplierRef         string    `gorm:"column:supplier_ref"`
	RegisteredByUserId  int       `gorm:"column:registered_by_user_id"`
	CreatedAt           time.Time `gorm:"column:created_at"`
	UpdatedAt           time.Time `gorm:"column:updated_at"`
}

func (m *SupplierStatementBooking) TableName() string {
	return "supplierstatementbooking"
}

func (m *SupplierStatementBookingForWrite) TableName() string {
	return "supplierstatementbooking"
}

type ISupplierStatementBookingRepository interface {
	List(supplierstatementId int, query string, limit int, offset int) ([]*SupplierStatementBooking, int, error)
	ListByBookingId(bookingId int) []*SupplierStatementBooking
	ListFlatByBookingId(bookingId int) []*SupplierStatementBookingFlat
	Get(id int) *SupplierStatementBooking
	Save(supplierStatementBooking *SupplierStatementBookingForWrite) *SupplierStatementBooking
	Delete(id int) (err error)
}

type SupplierStatementBookingRepository struct {
	BaseRepository
}

func NewSupplierStatementBookingRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *SupplierStatementBookingRepository {

	rep := &SupplierStatementBookingRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *SupplierStatementBookingRepository) ListByBookingId(bookingId int) []*SupplierStatementBooking {

	ormDb := m.GetConnection()

	var supplierStatementBookings []*SupplierStatementBooking

	ormDb.Where("booking_id = ?", bookingId).Find(&supplierStatementBookings)

	return supplierStatementBookings
}

func (m *SupplierStatementBookingRepository) ListFlatByBookingId(bookingId int) []*SupplierStatementBookingFlat {

	ormDb := m.GetConnection()

	var supplierStatementBookings []*SupplierStatementBookingFlat

	ormDb.Raw(`
		select st.*, u.firstname as firstname, u.lastname as lastname, ss.statement_ref as supplier_statement_ref, p.name as provider_name
		from supplierstatementbooking st
			left join users u on st.registered_by_user_id = u.id
			join supplierstatement ss on st.supplierstatement_id = ss.id
			join providers p on ss.provider_id = p.id
		where st.booking_id = ?`, bookingId).Find(&supplierStatementBookings)


	return supplierStatementBookings
}

func (m *SupplierStatementBookingRepository) List(supplierstatementId int, query string, limit int, offset int) ([]*SupplierStatementBooking, int, error) {
	count := 0
	db := m.GetConnection()

	var supplierStatementBookings []*SupplierStatementBooking

	res := db.Model(&SupplierStatementBooking{})
	res = res.Select(`supplierstatementbooking.*, users.firstname as firstname, users.lastname as lastname`).
		Joins(`left join users on supplierstatementbooking.registered_by_user_id = users.id`)

	whereStr := ""
	var args []interface{}

	queryInt, err := strconv.ParseInt(query, 10, 32)
	if err == nil {
		whereStr = (`supplierstatementbooking.supplierstatement_id = ? and
		(supplierstatementbooking.booking_id = ? or supplierstatementbooking.supplier_ref like ?)`)
		args = append(args, supplierstatementId)
		args = append(args, queryInt)
		args = append(args, "%"+query+"%")
	} else {
		if query != "" {
			whereStr = (`supplierstatementbooking.supplierstatement_id = ? and
			supplierstatementbooking.supplier_ref like ?`)
			args = append(args, supplierstatementId)
			args = append(args, "%"+query+"%")
		} else {
			whereStr = ("supplierstatementbooking.supplierstatement_id = ?")
			args = append(args, supplierstatementId)
		}
	}

	err = res.Where(whereStr, args...).Count(&count).Error

	if count > 0 {
		err = res.Order("supplierstatementbooking.created_at DESC").Limit(limit).Offset(offset).Where(whereStr, args...).Find(&supplierStatementBookings).Error
	} else {
		return nil, 0, err
	}

	return supplierStatementBookings, count, err
}

func (m *SupplierStatementBookingRepository) Get(id int) *SupplierStatementBooking {

	ormDb := m.GetConnection()

	supplierStatementBooking := &SupplierStatementBooking{}

	notFound := ormDb.Raw(`
		select st.*, u.firstname as firstname, u.lastname as lastname
		from supplierstatementbooking st
			left join users u on st.registered_by_user_id = u.id
		where st.id = ?
		`, id).Scan(supplierStatementBooking).RecordNotFound()

	if notFound {
		return nil
	} else {
		return supplierStatementBooking
	}
}

func (m *SupplierStatementBookingRepository) Save(supplierStatementBooking *SupplierStatementBookingForWrite) *SupplierStatementBooking {

	ormDb := m.GetConnection()

	if supplierStatementBooking.Id == 0 {

		ormDb.Create(supplierStatementBooking)
	} else {

		ormDb.Save(supplierStatementBooking)
	}

	newsupplierStatementBooking := m.Get(supplierStatementBooking.Id)
	return newsupplierStatementBooking
}

func (m *SupplierStatementBookingRepository) Delete(id int) (err error) {

	ormDb := m.GetConnection()

	err = ormDb.Where(id).Delete(&SupplierStatementBooking{}).Error

	return
}
