package repository

import (
	"encoding/json"
	"log"
	"time"
)

type PaymentMethod struct {
	Id          int       `gorm:"primary_key;column:id"`
	ReferenceId string    `gorm:"column:reference_id"`
	DataJson    string    `gorm:"column:data"`
	AgencyId    int       `gorm:"column:agency_id"`
	UserId      int       `gorm:"column:user_id"`
	CardType    string    `gorm:"column:card_type"`
	CardDigits  string    `gorm:"column:card_digits"`
	ExpMonth    string    `gorm:"column:exp_month"`
	ExpYear     string    `gorm:"column:exp_year"`
	Default     int       `gorm:"column:default"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
	Description string    `gorm:"column:description"`
	//DeletedAt         utils.NullTime     `gorm:"column:deleted_at"`  not required now
	Provider          string             `gorm:"column:provider"`
	PaymentMethodData *PaymentMethodData `gorm:"-"`
}

func (m *PaymentMethod) TableName() string {
	return "payment_methods"
}

type PaymentMethodData struct {
	Permissions []int `json:"perms"`
}

type IPaymentMethodRepository interface {
	Get(id int) *PaymentMethod
	Save(paymentMethod *PaymentMethod) *PaymentMethod
	ListByAgencyId(agencyId int) []*PaymentMethod
	ListByUserId(userId int) []*PaymentMethod
	ListByAgencyIdUserId(agencyId int, userId int) []*PaymentMethod
	DisablePaymentsByAgencyId(agencyId int)
	DisablePaymentMethod(id int, agencyId int) error

	DecodeItems(paymentMethod []*PaymentMethod) []*PaymentMethod
}

type PaymentMethodRepository struct {
	BaseRepository
}

func NewPaymentMethodRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *PaymentMethodRepository {

	rep := &PaymentMethodRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *PaymentMethodRepository) Get(id int) *PaymentMethod {

	ormDb := m.GetConnection()

	var paymentMethod PaymentMethod

	if ormDb.First(&paymentMethod, id).RecordNotFound() {
		return nil
	} else {

		m.Decode(&paymentMethod)

		return &paymentMethod
	}
}

func (m *PaymentMethodRepository) DecodeItems(paymentMethods []*PaymentMethod) []*PaymentMethod {

	for _, paymentMethod := range paymentMethods {

		m.Decode(paymentMethod)
	}

	return paymentMethods
}

func (m *PaymentMethodRepository) Decode(paymentMethod *PaymentMethod) *PaymentMethod {

	var data PaymentMethodData

	json.Unmarshal([]byte(paymentMethod.DataJson), &data)

	paymentMethod.PaymentMethodData = &data

	return paymentMethod
}

func (m *PaymentMethodRepository) Encode(paymentMethod *PaymentMethod) *PaymentMethod {

	data, _ := json.Marshal(paymentMethod.PaymentMethodData)

	paymentMethod.DataJson = string(data)

	return paymentMethod
}

func (m *PaymentMethodRepository) Save(paymentMethod *PaymentMethod) *PaymentMethod {

	ormDb := m.GetConnection()

	m.Encode(paymentMethod)

	if paymentMethod.Id == 0 {

		ormDb.Create(paymentMethod)
	} else {

		ormDb.Save(paymentMethod)
	}

	return paymentMethod
}

func (m *PaymentMethodRepository) ListByAgencyId(agencyId int) []*PaymentMethod {

	ormDb := m.GetConnection()

	var items []*PaymentMethod

	ormDb.Where(`agency_id = ? and deleted_at is null`, agencyId).Find(&items)

	return items
}

func (m *PaymentMethodRepository) ListByUserId(userId int) []*PaymentMethod {

	ormDb := m.GetConnection()

	var items []*PaymentMethod

	ormDb.Where(`user_id = ? and deleted_at is null`, userId).Find(&items)

	return items
}

func (m *PaymentMethodRepository) ListByAgencyIdUserId(agencyId int, userId int) []*PaymentMethod {

	ormDb := m.GetConnection()

	var items []*PaymentMethod

	ormDb.Where(`agency_id = ? and user_id = ? and deleted_at is null`, agencyId, userId).Find(&items)

	return items
}

func (m *PaymentMethodRepository) DisablePaymentsByAgencyId(agencyId int) {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update payment_methods set deleted_at = now() where agency_id = ? and deleted_at is null`, agencyId)

	if err != nil {
		log.Printf("%s \n", err)
	}
}

func (m *PaymentMethodRepository) DisablePaymentMethod(id int, agencyId int) error {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update payment_methods set deleted_at = now() where id = ? and agency_id = ? and deleted_at is null`,
		id, agencyId)

	return err.Error
}
