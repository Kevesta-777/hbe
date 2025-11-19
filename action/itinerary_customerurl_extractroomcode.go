package action

import (
	"roomres/hbemodels/models"
	"strconv"
)

func (m *ItineraryCustomerUrlAction) ExtractRoomCode(providerId int, roomCode string) string {

	if models.ApplyRoomRefHash(providerId) {

		intId, _ := strconv.ParseInt(roomCode, 10, 64)

		var hash = m.ExternalHashTableRepository.Get(intId)

		if hash != nil {

			return ExtractRoomCode(providerId, hash.HashValue)
		}

	}

	return ExtractRoomCode(providerId, roomCode)
}
