package rapid

import (
	"roomres/hbemodels/models"
	"roomres/utils"
	"strconv"
)

const (
	BaseRateTypeCode             string = "base_rate"
	SalesTaxRateTypeCode         string = "sales_tax"
	TaxAndServiceFeeRateTypeCode string = "tax_and_service_fee"
	PropertyFeeRateTypeCode      string = "property_fee"
)

func GenerateTaxAndServiceFeeMessage(hotelCountryCode string) string {

	if utils.IsEU(hotelCountryCode) {
		return "Tax Recovery Charges"
	}

	if utils.IsUAE(hotelCountryCode) {
		return "Property Tax"
	}

	return "Tax Recovery Charges and Service Fees"
}

func (m *RapidClient) ApplyTaxAndServiceFees(hbeRoom *models.RoomType, occupancyRate *NumObj, hotelCountryCode string, numRooms int) {

	aggr := AggregateByType(occupancyRate)

	if value, ok := aggr[TaxAndServiceFeeRateTypeCode]; ok {

		hbeRoom.Taxes = append(hbeRoom.Taxes, &models.Tax{
			Type:   "TaxAndService",
			Name:   GenerateTaxAndServiceFeeMessage(hotelCountryCode),
			Amount: value * float32(numRooms) * m.GetExchangeRateTo(),
		})
	}

	if value, ok := aggr[SalesTaxRateTypeCode]; ok {

		hbeRoom.Taxes = append(hbeRoom.Taxes, &models.Tax{
			Type:   "TaxAndService",
			Name:   "Sales Tax",
			Amount: value * float32(numRooms) * m.GetExchangeRateTo(),
		})
	}

	if value, ok := aggr[PropertyFeeRateTypeCode]; ok {

		hbeRoom.Taxes = append(hbeRoom.Taxes, &models.Tax{
			Type:   "PropertyFee",
			Name:   "Property Fee",
			Amount: value * float32(numRooms) * m.GetExchangeRateTo(),
		})
	}

}

func AggregateByType(occupancyRate *NumObj) map[string]float32 {

	aggr := map[string]float32{}

	for _, night := range occupancyRate.Nights {

		for _, rate := range night {

			value, err := strconv.ParseFloat(rate.Value, 64)

			if err != nil {
				continue
			}

			if _, ok := aggr[rate.Type]; !ok {
				aggr[rate.Type] = float32(value)
			} else {
				aggr[rate.Type] += float32(value)
			}
		}
	}

	return aggr
}

func (m *RapidClient) ApplyFees(hbeRoom *models.RoomType, fees *Fees, numRooms int) {

	if fees == nil {
		return
	}
	if fees.ResortFee != nil {
		if value, err := strconv.ParseFloat(fees.ResortFee.RequestCurrency.Value, 64); err == nil {

			billableValue := value

			if fees.ResortFee.BillableCurrency != nil {
				if value, err := strconv.ParseFloat(fees.ResortFee.BillableCurrency.Value, 64); err == nil {
					billableValue = value
				}
			}

			hbeRoom.Surcharges = append(hbeRoom.Surcharges, &models.Surcharge{
				Type:           "Fee",
				Name:           "Resort Fee",
				Amount:         float32(value) * float32(numRooms) * m.GetExchangeRateTo(),
				BillableAmount: float32(billableValue) * float32(numRooms) * m.GetExchangeRateTo(),
			})
		}
	}

	if fees.MandatoryFee != nil {
		if value, err := strconv.ParseFloat(fees.MandatoryFee.RequestCurrency.Value, 64); err == nil {

			billableValue := value

			if fees.MandatoryFee.BillableCurrency != nil {
				if value, err := strconv.ParseFloat(fees.MandatoryFee.BillableCurrency.Value, 64); err == nil {
					billableValue = value
				}
			}

			hbeRoom.Surcharges = append(hbeRoom.Surcharges, &models.Surcharge{
				Type:           "Fee",
				Name:           "Mandatory Fee",
				Amount:         float32(value) * float32(numRooms) * m.GetExchangeRateTo(),
				BillableAmount: float32(billableValue) * float32(numRooms) * m.GetExchangeRateTo(),
			})
		}
	}

	if fees.MandatoryTax != nil {
		if value, err := strconv.ParseFloat(fees.MandatoryTax.RequestCurrency.Value, 64); err == nil {

			billableValue := value

			if fees.MandatoryTax.BillableCurrency != nil {
				if value, err := strconv.ParseFloat(fees.MandatoryTax.BillableCurrency.Value, 64); err == nil {
					billableValue = value
				}
			}

			hbeRoom.Surcharges = append(hbeRoom.Surcharges, &models.Surcharge{
				Type:           "Fee",
				Name:           "Mandatory Tax",
				Amount:         float32(value) * float32(numRooms) * m.GetExchangeRateTo(),
				BillableAmount: float32(billableValue) * float32(numRooms) * m.GetExchangeRateTo(),
			})
		}
	}

}
