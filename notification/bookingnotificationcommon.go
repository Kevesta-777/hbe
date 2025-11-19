package notification

const (
  NotificationStatusSuccess = 1 << iota
  NotificationStatusFailure = 1 << iota
)

type NotificationStatus struct {

  Status int
  Description string
}

type IBookingNotificationSubscriber interface {

  Broadcast(bookingContainer *BookingContainer) *NotificationStatus
}
