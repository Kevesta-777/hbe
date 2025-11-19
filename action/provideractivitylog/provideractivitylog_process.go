package provideractivitylog

import (
	"database/sql"
	"roomres/model"
	"roomres/repository"
	"time"
)

func (m *ProviderActivityLogAction) ProcessProviderActivityLogPayload(payload *model.ProviderActivityLogPayload) {

	providerActivityLog := &repository.ProviderActivityLog{
		AgencyId:   payload.AgencyId,
		UserId:     payload.UserId,
		ProviderId: payload.ProviderId,
		// ProfileId: payload.ProfileId,
		ActionId: func() sql.NullString {

			if payload.ActionId != "" {
				return sql.NullString{Valid: true, String: payload.ActionId}
			}

			return sql.NullString{}
		}(),
		GeneratedAt: payload.AcquiredAt,
		LogTypeId:   payload.ActionTypeId,
		LogData:     payload.LogData,
		CreatedAt:   time.Now().UTC(),
	}

	m.ProviderActivityLogRepository.Create(providerActivityLog)
}
