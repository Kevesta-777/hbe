package action

import (
	"encoding/json"
	"roomres/hbemodels/models"
	"roomres/utils"
)

func (m *ItineraryAction) EncodePayment(payment *models.CreditCardInfo) (string, error) {

	strPayment, err := json.Marshal(payment)

	if err != nil {

		m.Log.LogEvent(utils.EventTypeError, "EncodePayment -> Marshal", err.Error())

		return "", err
	}

	return string(strPayment), nil
}
