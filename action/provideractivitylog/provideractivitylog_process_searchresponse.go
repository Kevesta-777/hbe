package provideractivitylog

import (
	"roomres/model"
)

func (m *ProviderActivityLogAction) GenerateSearchResponse(payload *model.ProviderActivityLogPayload) string {

	logResponse := payload.LogData

	return logResponse
}
