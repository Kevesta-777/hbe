package rapid

import (
	"roomres/hbemodels/models"
	"strconv"
)

func (m *RapidClient) ApplyGrossProfit(hbeRoom *models.RoomType, totals *TotalsObj, numRooms int) {

	if totals.GrossProfit != nil {
		if value, err := strconv.ParseFloat(totals.GrossProfit.RequestCurrency.Value, 64); err == nil {
			hbeRoom.Rate.GrossProfitOnline = float32(value) * float32(numRooms) * m.GetExchangeRateTo()
		}
	}

	//hbeRoom.Rate.GrossProfitOnline  = 10.0
}
