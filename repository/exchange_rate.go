package repository

import (
	"time"
)

type ExchangeRate struct {
	Id           int       `json:"id"`
	CurrencyFrom string    `json:"currencyFrom" gorm:"currency_from"`
	CurrencyTo   string    `json:"currencyTo" gorm:"currency_to"`
	ExchangeRate float32   `json:"ExchangeRate" gorm:"exchange_rate"`
	UpdatedAt    time.Time `json:"updatedAt" gorm:"updated_at"`
}

func (m *ExchangeRate) TableName() string {
	return "exchange_rate"
}

type IExchangeRateRepository interface {
	Get(id int) *ExchangeRate
	List() []*ExchangeRate
	Create(supplierBooking *ExchangeRate) *ExchangeRate
	Update(supplierBooking *ExchangeRate) *ExchangeRate
	Save(supplierBooking *ExchangeRate) *ExchangeRate
	GetRate(currencyFrom, currencyTo string) *ExchangeRate
}

type ExchangeRateRepository struct {
	BaseRepository
}

func NewExchangeRateRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *ExchangeRateRepository {

	rep := &ExchangeRateRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *ExchangeRateRepository) Get(id int) *ExchangeRate {

	ormDb := m.GetConnection()

	var result *ExchangeRate = &ExchangeRate{}

	notFound := ormDb.Where(id).First(result).RecordNotFound()

	if notFound {
		return nil
	} else {
		return result
	}
}

func (m *ExchangeRateRepository) GetRate(currencyFrom, currencyTo string) *ExchangeRate {

	ormDb := m.GetConnection()

	var result *ExchangeRate = &ExchangeRate{}

	notFound := ormDb.Where(&ExchangeRate{
		CurrencyFrom: currencyFrom,
		CurrencyTo:   currencyTo,
	}).First(result).RecordNotFound()

	if notFound {
		return nil
	} else {
		return result
	}
}

func (m *ExchangeRateRepository) List() []*ExchangeRate {

	ormDb := m.GetConnection()

	var result []*ExchangeRate

	ormDb.Find(&result)

	return result
}

func (m *ExchangeRateRepository) Save(item *ExchangeRate) *ExchangeRate {

	ormDb := m.GetConnection()
	item.UpdatedAt = time.Now()
	old := m.Get(item.Id)

	if old == nil {
		ormDb.Create(item)
	} else {
		ormDb.Save(item)
	}

	return item
}

func (m *ExchangeRateRepository) Create(item *ExchangeRate) *ExchangeRate {

	ormDb := m.GetConnection()

	item.UpdatedAt = time.Now()
	ormDb.Create(item)

	return item
}

func (m *ExchangeRateRepository) Update(item *ExchangeRate) *ExchangeRate {

	ormDb := m.GetConnection()

	item.UpdatedAt = time.Now()
	ormDb.Save(item)

	return item
}
