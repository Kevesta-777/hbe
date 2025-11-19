package provideractivitylog

import (
	"roomres/model"
)

func (m *ProviderActivityLogAction) GenerateSearchRequest(payload *model.ProviderActivityLogPayload) string {

	logResponse := payload.LogData

	return logResponse
}
