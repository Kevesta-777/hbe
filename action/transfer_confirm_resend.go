package action

import "roomres/model"

func (m *TransferAction) ResendTransferConfirm(request *model.TransferConfirmRequest) error {

	m.EmailAction.SendTransferConfirmation(request.BookingId, 0)

	return nil
}
