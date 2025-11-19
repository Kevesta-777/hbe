package action

import (
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
)

type ExchangeRateAction struct {
	Context                *rrcontext.Context
	ExchangeRateRepository repository.IExchangeRateRepository
}

func NewExchangeRateAction(context *rrcontext.Context) *ExchangeRateAction {

	return &ExchangeRateAction{
		Context: context,

		ExchangeRateRepository: context.RepositoryFactory.CreateExchangeRateRepository(),
	}
}

func (m *ExchangeRateAction) GetExchangeRates() []*model.ExchangeRate {

	result := []*model.ExchangeRate{}
	for _, item := range m.ExchangeRateRepository.List() {
		exchangeRate := &model.ExchangeRate{}

		exchangeRate.Id = item.Id
		exchangeRate.CurrencyFrom = item.CurrencyFrom
		exchangeRate.CurrencyTo = item.CurrencyTo
		exchangeRate.UpdatedAt = item.UpdatedAt
		exchangeRate.ExchangeRate = item.ExchangeRate

		result = append(result, exchangeRate)
	}

	return result
}

func (m *ExchangeRateAction) GetExchangeRate(id int) *model.ExchangeRate {

	res := m.ExchangeRateRepository.Get(id)
	if res == nil {
		return nil
	}

	return &model.ExchangeRate{
		Id:           res.Id,
		CurrencyFrom: res.CurrencyFrom,
		CurrencyTo:   res.CurrencyTo,
		ExchangeRate: res.ExchangeRate,
		UpdatedAt:    res.UpdatedAt,
	}
}

func (m *ExchangeRateAction) GetRate(currencyFrom, currencyTo string) *model.ExchangeRate {

	res := m.ExchangeRateRepository.GetRate(currencyFrom, currencyTo)

	if res == nil {
		return nil
	}

	return &model.ExchangeRate{
		Id:           res.Id,
		CurrencyFrom: res.CurrencyFrom,
		CurrencyTo:   res.CurrencyTo,
		ExchangeRate: res.ExchangeRate,
		UpdatedAt:    res.UpdatedAt,
	}
}

func (m *ExchangeRateAction) SaveExchangeRate(exchangeRate *model.ExchangeRate) *model.ExchangeRate {

	request := &repository.ExchangeRate{
		Id:           exchangeRate.Id,
		CurrencyFrom: exchangeRate.CurrencyFrom,
		CurrencyTo:   exchangeRate.CurrencyTo,
		ExchangeRate: exchangeRate.ExchangeRate,
	}
	res := m.ExchangeRateRepository.Save(request)

	return &model.ExchangeRate{
		Id:           res.Id,
		CurrencyFrom: res.CurrencyFrom,
		CurrencyTo:   res.CurrencyTo,
		ExchangeRate: res.ExchangeRate,
		UpdatedAt:    res.UpdatedAt,
	}
}

func (m *ExchangeRateAction) DeleteExchangeRate(id int) error {
	return m.DeleteExchangeRate(id)
}
