package utils

import (
	"fmt"
	"strings"
)

func BillablePriceMessage(requestedCurrency, billableCurrency string) string {

	requestedCurrency = strings.ToUpper(requestedCurrency)
	billableCurrency = strings.ToUpper(billableCurrency)

	if requestedCurrency != billableCurrency {

		return fmt.Sprintf("Prices are quoted in %s based on the current exchange rate and are payable in %s.",
			requestedCurrency, billableCurrency)
	}

	return ""
}
