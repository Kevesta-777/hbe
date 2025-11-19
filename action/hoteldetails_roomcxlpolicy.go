package action

import (
	"roomres/hbemodels/models"
	"roomres/model"
)

func (m *HotelDetailAction) GetRoomCxlPolicy(request *model.RoomCxlPolicyRequest) *model.RoomCxlPolicyResponse {

	var response = m.HbeClient.SendRoomCxlRequest(&models.RoomCxlRequest{
		BaseRequest: models.BaseRequest{
			AgencyId:   m.Context.Agency.Id,
			ProviderId: request.ProviderId,
		},
		RoomRef: request.RoomRef,
	})

	if response == nil {
		return &model.RoomCxlPolicyResponse{
			Description: "",
			ProviderId:  request.ProviderId,
			HotelId:     request.HotelId,
			RoomRef:     request.RoomRef,
		}
	}

	return &model.RoomCxlPolicyResponse{
		Description: response.Description,
		ProviderId:  request.ProviderId,
		HotelId:     request.HotelId,
		RoomRef:     request.RoomRef,
	}
}
