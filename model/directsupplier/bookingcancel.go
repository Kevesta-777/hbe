package directsupplier

type BookingCancelStatus int

const (
	BookingCancelStatusSuccess BookingCancelStatus = 1
	BookingCancelFailedSuccess BookingCancelStatus = 2
)

type BookingCancelRequest struct {
	PartnerId int

	BookingConfirmationNumber string
}

type BookingCancelResponse struct {
	Request *BookingCancelRequest

	BookingStatus             BookingCancelStatus
	BookingCancellationNumber string
}
