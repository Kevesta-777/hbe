package repository

import (
	"bytes"
	"fmt"
	"time"
)

type SupplierStatement struct {
	Id                 int       `gorm:"primary_key;column:id"`
	ProviderId         int       `gorm:"column:provider_id"`
	StatementRef       string    `gorm:"column:statement_ref"`
	AmountPaid         float32   `gorm:"column:amount_paid"`
	StatementDate      time.Time `gorm:"column:statement_date"`
	RegisteredByUserId int       `gorm:"column:registered_by_user_id"`
	CreatedAt          time.Time `gorm:"column:created_at"`
	UpdatedAt          time.Time `gorm:"column:updated_at"`

	Firstname    string  `gorm:"column:firstname"`
	Lastname     string  `gorm:"column:lastname"`
	Providername string  `gorm:"column:providername"`
	TotalPrice   float32 `gorm:"column:total_price"`
}

type SupplierStatementForWrite struct {
	Id                 int       `gorm:"primary_key;column:id"`
	ProviderId         int       `gorm:"column:provider_id"`
	StatementRef       string    `gorm:"column:statement_ref"`
	AmountPaid         float32   `gorm:"column:amount_paid"`
	StatementDate      time.Time `gorm:"column:statement_date"`
	RegisteredByUserId int       `gorm:"column:registered_by_user_id"`
	CreatedAt          time.Time `gorm:"column:created_at"`
	UpdatedAt          time.Time `gorm:"column:updated_at"`
}

func (m *SupplierStatement) TableName() string {
	return "supplierstatement"
}

func (m *SupplierStatementForWrite) TableName() string {
	return "supplierstatement"
}

type ISupplierStatementRepository interface {
	List(query string, limit int, offset int, providerId int) ([]*SupplierStatement, int, error)
	Get(id int) *SupplierStatement
	Save(supplierStatement *SupplierStatementForWrite) *SupplierStatement
}

type SupplierStatementRepository struct {
	BaseRepository
}

func NewSupplierStatementRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *SupplierStatementRepository {

	rep := &SupplierStatementRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *SupplierStatementRepository) List(queryStr string, limit int, offset int, providerId int) ([]*SupplierStatement, int, error) {
	count := 0
	db := m.GetConnection()

	var supplierStatements []*SupplierStatement
	query := &bytes.Buffer{}

	res := db.Model(&SupplierStatement{})
	res = res.Select(`supplierstatement.*, users.firstname as firstname, users.lastname as lastname, providers.name as providername, 
	(select sum(amount_paid) as total_price from supplierstatementbooking t where t.supplierstatement_id = supplierstatement.id) as total_price`).
		Joins(`left join providers on supplierstatement.provider_id = providers.id left join users on supplierstatement.registered_by_user_id = users.id`)

	whereStr := ""
	var args []interface{}

	if queryStr != "" {
		query.WriteString("supplierstatement.statement_ref like ?")
		args = append(args, "%"+queryStr+"%")
	} else {
		if providerId > 0 {
			query.WriteString("supplierstatement.provider_id = ?")
			args = append(args, providerId)
		} else {
			query.WriteString("1=1")
		}
	}

	whereStr = fmt.Sprintf("%s", query.String())

	err := res.Where(whereStr, args...).Count(&count).Error
	if err == nil {
		if count > 0 {
			err = res.Order("supplierstatement.provider_id ASC").Limit(limit).Offset(offset).Where(whereStr, args...).Find(&supplierStatements).Error
		} else {
			return nil, 0, err
		}
	}

	return supplierStatements, count, err
}

func (m *SupplierStatementRepository) Get(id int) *SupplierStatement {

	ormDb := m.GetConnection()

	supplierStatement := &SupplierStatement{}

	notFound := ormDb.Raw(`
		select st.*, u.firstname as firstname, u.lastname as lastname, p.name as providername,
		(select sum(amount_paid) as total_price from supplierstatementbooking t where t.supplierstatement_id = st.id) as total_price
		from supplierstatement st
			left join users u on st.registered_by_user_id = u.id
			left join providers p on st.provider_id = p.id 
		where st.id = ?
		`, id).Scan(supplierStatement).RecordNotFound()

	if notFound {
		return nil
	} else {
		return supplierStatement
	}
}

func (m *SupplierStatementRepository) Save(supplierStatement *SupplierStatementForWrite) *SupplierStatement {

	ormDb := m.GetConnection()

	if supplierStatement.Id == 0 {

		ormDb.Create(supplierStatement)
	} else {

		ormDb.Save(supplierStatement)
	}

	newSupplierStatement := m.Get(supplierStatement.Id)
	return newSupplierStatement
}
