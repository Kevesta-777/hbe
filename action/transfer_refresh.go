package action

import "roomres/repository"

func(m *TransferAction) RefreshTransfer(transferBooking *repository.TransferBooking) {


	// update pricing & etc


	m.TransferBookingRepository.Save(transferBooking)
}
