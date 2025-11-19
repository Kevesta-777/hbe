package action

import (
	"bytes"
	"encoding/json"
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *BookingAction) UpdateTransferBooking(request *model.BookingUpdateRequest) *model.BookingTransferUpdateResponse {

	request.HotelId = repository.HotelId_Transfer

	response := m.UpdateBooking(request)

	fmt.Printf("booking update %v \n", *response)

	return &model.BookingTransferUpdateResponse{
		ReturnCode: response.ReturnCode,
	}
}

func (m *BookingAction) GetPayLaterBookings(request *model.GetPayLaterBookingsRequest) *model.PayLaterBookingResponse {

	bookings := m.BookingRepository.BnplListByItineraryId(request.ItineraryId, []int{repository.BookingStatusDeferredConfirmed})
	itinerary := m.BookingItineraryRepository.Get(request.ItineraryId)
	payLaterBookings := []*model.PayLaterBooking{}

	for _, booking := range bookings {
		payLaterBooking := &model.PayLaterBooking{
			BookingId:            booking.Id,
			ProviderName:         booking.ProviderName,
			CheckIn:              booking.CheckIn,
			PayByDate:            booking.PayByDate,
			CancellationDeadLine: booking.BookingDetails.CancellationDeadline,
		}
		payLaterBookings = append(payLaterBookings, payLaterBooking)
	}
	return &model.PayLaterBookingResponse{
		BookingList:          payLaterBookings,
		PayByDate:            itinerary.PayByDate.Time,
		CancellationDeadLine: itinerary.CancellationDeadline.Time,
		PaymentMethod:        itinerary.RequestedPaymentMethod,
	}
}

func (m *BookingAction) UpdateBooking(request *model.BookingUpdateRequest) *model.BookingUpdateResponse {

	bookingUpdate := &repository.BookingUpdate{
		BookingId:        request.BookingId,
		AgencyId:         request.BookingAgencyId,
		UserId:           request.BookingUserId,
		Status:           request.Status,
		ProviderId:       request.ProviderId,
		RoomType:         request.RoomTypeName,
		CustomerName:     request.CustomerName,
		CheckIn:          utils.ConvertStringToTimeWithFormat(request.CheckIn, utils.LayoutYYYYMMDD),
		CheckOut:         utils.ConvertStringToTimeWithFormat(request.CheckOut, utils.LayoutYYYYMMDD),
		Total:            request.Total,
		ProviderTotal:    request.ProviderTotal,
		Commission:       request.Commission,
		CommissionPayout: request.CommissionPayout,
		CommissionRr:     request.CommissionRr,
		BookingRef:       request.BookingRef,
		Hcn:              request.Hcn,
		HotelPhoneNumber: request.HotelPhoneNumber,
		HotelId:          request.HotelId,

		HotelName:    request.HotelName,
		HotelAddress: request.HotelAddress,
		BoardType:    request.BoardType,
	}

	bookingBeforeUpdate := m.BookingRepository.Get(request.BookingId)

	err := m.BookingRepository.UpdateBooking(bookingUpdate)

	if err != nil {
		return &model.BookingUpdateResponse{ReturnCode: 0}
	}

	updateNotes := m.GenerateBookingUpdateNotes(bookingBeforeUpdate, bookingUpdate)

	refundNote := ""
	var updateDetailsFlag uint32 = 0

	if (request.Status == repository.BookingStatusConfirmed || request.Status == repository.BookingStatusCancelledWithCharges) &&
		bookingBeforeUpdate.Total > bookingUpdate.Total && request.IssuePartialRefund {

		if bookingBeforeUpdate.BookingDetails.Balance == nil || bookingBeforeUpdate.Total < bookingBeforeUpdate.GetRefundBalance() {

			bookingBeforeUpdate.BookingDetails.Balance = &bookingBeforeUpdate.Total
			updateDetailsFlag |= repository.BookingDetailsUpdateFlagBalance
		}

		refundNote, _ = m.IssueBookingPartialRefund(bookingBeforeUpdate, bookingUpdate)
	}

	if request.HotelName != bookingBeforeUpdate.BookingDetails.HotelName ||
		request.HotelAddress != bookingBeforeUpdate.BookingDetails.HotelAddress {
		bookingBeforeUpdate.BookingDetails.HotelName = request.HotelName
		bookingBeforeUpdate.BookingDetails.HotelAddress = request.HotelAddress

		updateDetailsFlag |= repository.BookingDetailsUpdateHotelInfo
	}

	if bookingBeforeUpdate != nil &&
		bookingBeforeUpdate.BookingDetails != nil &&
		len(bookingBeforeUpdate.BookingDetails.Rooms) > 0 {

		boardType := bookingBeforeUpdate.BookingDetails.Rooms[0].BoardType

		if request.BoardType != boardType {

			for _, room := range bookingBeforeUpdate.BookingDetails.Rooms {
				room.BoardType = request.BoardType
			}

			updateDetailsFlag |= repository.BookingDetailsUpdateBoardType
		}

	}

	if updateNotes != "" {
		updateNotes = fmt.Sprintf("updated booking: \n%s", updateNotes)

		if refundNote != "" {
			updateNotes = fmt.Sprintf("%s\n%s", updateNotes, refundNote)
		}

		userName := fmt.Sprintf("%s %s", m.Context.User.FirstName, m.Context.User.LastName)

		bookingUpdateNote := utils.GenerateBookingNote(utils.GetLocalCompanyTime(time.Now().UTC()), userName, updateNotes)

		bookingBeforeUpdate.BookingDetails.Notes = utils.AppendBookingNote(bookingBeforeUpdate.BookingDetails.Notes, []string{bookingUpdateNote})

		m.BookingRepository.UpdateBookingDetails(repository.BookingDetailsUpdateFlagNotes|updateDetailsFlag, bookingBeforeUpdate.BookingId, bookingBeforeUpdate.BookingDetails)
	}

	return &model.BookingUpdateResponse{ReturnCode: 1}
}

func (m *BookingAction) IssueBookingPartialRefund(bookingBeforeUpdate *repository.Booking, bookingUpdate *repository.BookingUpdate) (
	refundNote string, refundPure *repository.PureRefund) {

	refundAmount := bookingBeforeUpdate.Total - bookingUpdate.Total

	refundPure = &repository.PureRefund{
		BookingId:   bookingBeforeUpdate.BookingId,
		Status:      0,
		Type:        1,
		ApproverId:  m.Context.User.Id,
		Amount:      refundAmount,
		PaymentRef:  bookingBeforeUpdate.PaymentRef,
		PaymentType: bookingBeforeUpdate.PaymentType,
		RefundRef:   "",
		CCProvider:  bookingBeforeUpdate.CcProvider,
		Partial:     true,
		CompletedAt: time.Time{},
		Details:     json.RawMessage(`{}`),
		CreatedAt:   utils.GetLocalCompanyTime(time.Now().UTC()),
		UpdatedAt:   utils.GetLocalCompanyTime(time.Now().UTC()),
	}

	refundPure = m.RefundRepository.Save(refundPure)

	refundNote = fmt.Sprintf("issued new %s #%d for $%0.2f.",
		utils.GetRefundTypeForNote(refundPure.Status, refundPure.Type, refundPure.Partial),
		refundPure.Id,
		refundPure.Amount)

	return
}

func (m *BookingAction) GenerateBookingUpdateNotes(bookingBeforeUpdate *repository.Booking, bookingUpdate *repository.BookingUpdate) string {

	var updateNotes bytes.Buffer

	if bookingUpdate.BookingRef != bookingBeforeUpdate.ProviderBookingRef {
		updateNotes.WriteString(fmt.Sprintf("- Booking Reference: %s => %s \n", bookingBeforeUpdate.ProviderBookingRef, bookingUpdate.BookingRef))
	}

	if bookingUpdate.AgencyId != bookingBeforeUpdate.AgencyId {

		agencyFrom := m.AgencyRepository.Get(bookingBeforeUpdate.AgencyId)
		agencyTo := m.AgencyRepository.Get(bookingUpdate.AgencyId)

		updateNotes.WriteString(fmt.Sprintf("- Agency: %s (%d) => %s (%d) \n", agencyFrom.Name, agencyFrom.Id, agencyTo.Name, agencyTo.Id))
	}

	if bookingUpdate.UserId != bookingBeforeUpdate.UserId {

		userFrom := m.UserRepository.Get(bookingBeforeUpdate.UserId)
		userTo := m.UserRepository.Get(bookingUpdate.UserId)

		updateNotes.WriteString(fmt.Sprintf("- User: %s %s (%s) => %s %s (%s) \n",
			userFrom.FirstName, userFrom.LastName, userFrom.UserName,
			userTo.FirstName, userTo.LastName, userTo.UserName))
	}

	if bookingUpdate.Status != bookingBeforeUpdate.Status {
		updateNotes.WriteString(fmt.Sprintf("- Status: %s => %s \n",
			repository.GetBookingStatusName(bookingBeforeUpdate.Status),
			repository.GetBookingStatusName(bookingUpdate.Status)))
	}

	if bookingUpdate.ProviderId != bookingBeforeUpdate.ProviderId {

		providerFrom := m.ProviderRepository.Get(bookingBeforeUpdate.ProviderId)
		providerTo := m.ProviderRepository.Get(bookingUpdate.ProviderId)

		updateNotes.WriteString(fmt.Sprintf("- Supplier: %s (%d) => %s (%d) \n",
			providerFrom.Name, providerFrom.Id,
			providerTo.Name, providerTo.Id))
	}

	if bookingUpdate.HotelName != bookingBeforeUpdate.BookingDetails.HotelName {
		updateNotes.WriteString(fmt.Sprintf("- Hotel Name: %s => %s \n", bookingBeforeUpdate.BookingDetails.HotelName, bookingUpdate.HotelName))
	}

	if bookingUpdate.HotelPhoneNumber != bookingBeforeUpdate.HotelPhoneNumber {
		updateNotes.WriteString(fmt.Sprintf("- Hotel Phone Number: %s => %s \n", bookingBeforeUpdate.HotelPhoneNumber, bookingUpdate.HotelPhoneNumber))
	}

	if bookingUpdate.HotelAddress != bookingBeforeUpdate.BookingDetails.HotelAddress {
		updateNotes.WriteString(fmt.Sprintf("- Hotel Address: %s => %s \n", bookingBeforeUpdate.BookingDetails.HotelAddress, bookingUpdate.HotelAddress))
	}

	if bookingUpdate.RoomType != bookingBeforeUpdate.RoomType {
		updateNotes.WriteString(fmt.Sprintf("- Room Type Name: %s => %s \n", bookingBeforeUpdate.RoomType, bookingUpdate.RoomType))
	}

	if len(bookingBeforeUpdate.BookingDetails.Rooms) > 0 && bookingUpdate.BoardType != bookingBeforeUpdate.BookingDetails.Rooms[0].BoardType {
		updateNotes.WriteString(fmt.Sprintf("- Board Type: %s => %s \n", bookingBeforeUpdate.BookingDetails.Rooms[0].BoardType, bookingUpdate.BoardType))
	}

	if bookingUpdate.CustomerName != bookingBeforeUpdate.CustomerName {
		updateNotes.WriteString(fmt.Sprintf("- Customer Name: %s => %s \n", bookingBeforeUpdate.CustomerName, bookingUpdate.CustomerName))
	}

	if bookingUpdate.CheckIn.Format(utils.LayoutYYYYMMDD) != bookingBeforeUpdate.CheckIn.Format(utils.LayoutYYYYMMDD) {
		updateNotes.WriteString(fmt.Sprintf("- Check-in: %s => %s \n",
			bookingBeforeUpdate.CheckIn.Format(utils.LayoutYYYYMMDD),
			bookingUpdate.CheckIn.Format(utils.LayoutYYYYMMDD)))
	}

	if bookingUpdate.CheckOut.Format(utils.LayoutYYYYMMDD) != bookingBeforeUpdate.CheckOut.Format(utils.LayoutYYYYMMDD) {
		updateNotes.WriteString(fmt.Sprintf("- Check-out: %s => %s \n",
			bookingBeforeUpdate.CheckOut.Format(utils.LayoutYYYYMMDD),
			bookingUpdate.CheckOut.Format(utils.LayoutYYYYMMDD)))
	}

	if bookingUpdate.Total != bookingBeforeUpdate.Total {
		updateNotes.WriteString(fmt.Sprintf("- Total: $%.2f => $%.2f \n", bookingBeforeUpdate.Total, bookingUpdate.Total))
	}

	if bookingUpdate.ProviderTotal != bookingBeforeUpdate.ProviderTotal {
		updateNotes.WriteString(fmt.Sprintf("- Provider Total: $%.2f => $%.2f \n", bookingBeforeUpdate.ProviderTotal, bookingUpdate.ProviderTotal))
	}

	if bookingUpdate.Commission != bookingBeforeUpdate.Commission {
		updateNotes.WriteString(fmt.Sprintf("- Commission: $%.2f => $%.2f \n", bookingBeforeUpdate.Commission, bookingUpdate.Commission))
	}

	if bookingUpdate.CommissionPayout != bookingBeforeUpdate.CommissionPayout {
		updateNotes.WriteString(fmt.Sprintf("- Commission Payout: $%.2f => $%.2f \n", bookingBeforeUpdate.CommissionPayout, bookingUpdate.CommissionPayout))
	}

	if bookingUpdate.CommissionRr != bookingBeforeUpdate.CommissionRr {
		updateNotes.WriteString(fmt.Sprintf("- Room-Res Commission Profit: $%.2f => $%.2f \n", bookingBeforeUpdate.CommissionRr, bookingUpdate.CommissionRr))
	}

	return updateNotes.String()
}

func (m *BookingAction) UpdateHcnSentAt(request *model.BookingUpdateHcnSentAtRequest) *model.BookingUpdateHcnSentAtResponse {

	res := m.BookingRepository.UpdateHcnSentAt(request.BookingId, utils.NullTime{Valid: true, Time: time.Now()})

	booking := m.GetBooking(request.BookingId)

	return &model.BookingUpdateHcnSentAtResponse{
		ReturnCode: res,
		HcnSentAt:  booking.HcnSentAt.Time,
	}
}

func (m *BookingAction) UpdatePayDateAndType(request *model.UpdatePayDateAndTypeRequest) *model.ItineraryUpdateResponse {

	fd, _ := time.Parse("2006-01-02", request.PayLaterDate)

	res := m.BookingRepository.UpdatePayDateAndType(request.ItineraryId, request.PaymentType, fd)

	return &model.ItineraryUpdateResponse{
		ItineraryId:  request.ItineraryId,
		UpdateResult: res,
	}
}
