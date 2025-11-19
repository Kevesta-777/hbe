package derby

import (
	"roomres/hbemodels/models"
)

func (m *DerbyClient) CancelBookingConfirm(hbeBookingCancelConfirmationRequest *models.BookingCancelConfirmationRequest) *models.BookingCancelConfirmationResponse {

	hbeBookingCancelConfirmationResponse := &models.BookingCancelConfirmationResponse{}

	return hbeBookingCancelConfirmationResponse
}

func (m *DerbyClient) GetRoomCxl(roomCxlRequest *models.RoomCxlRequest) *models.RoomCxlResponse {

	hbeResponse := &models.RoomCxlResponse{}

	return hbeResponse
}

// func (m *DerbyClient) ListBookingReport(request *hbecommon.BookingReportRequest) *hbecommon.BookingReportResponse {
// 	return nil
// }

func (m *DerbyClient) SendSpecialRequest(bookingSpecialRequestRequest *models.BookingSpecialRequestRequest) *models.BookingSpecialRequestResponse {
	return nil
}
func (m *DerbyClient) FindBookingInfo(request *models.FindBookingInfoRequest) *models.BookingInfoResponse {
	return &models.BookingInfoResponse{HotelPhoneNumber: ""}
}
