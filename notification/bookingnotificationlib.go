package notification

import (
  repository "roomres/repository"
  roomresutils "roomres/utils"
  "fmt"
  "sync"
  "github.com/go-errors/errors"
)

type BookingEvent struct {

  BookingId int `json:"bookingId"`
  EventType string `json:"eventType"`
}

type BookingContainer struct {

  Booking *repository.BookingExtView
}

type IBookingNotification interface {

    BroadcastBookingEvent(bookingEvent *BookingEvent) *NotificationStatus
}

type BookingNotificationApi struct {

  LogScope  roomresutils.ILog

  Subscribers []IBookingNotificationSubscriber
  RepositoryFactory *repository.RepositoryFactory
}

func NewBookingNotificationApi(
  logScope roomresutils.ILog,
  repositoryFactory *repository.RepositoryFactory,
  subscribers []IBookingNotificationSubscriber) *BookingNotificationApi {
  return &BookingNotificationApi{ Subscribers : subscribers, RepositoryFactory : repositoryFactory, LogScope : logScope }
}

func (m *BookingNotificationApi) BroadcastBookingEvent(bookingEvent *BookingEvent) *NotificationStatus {

  bookingContainer := m.RetreiveBookingContainer(bookingEvent.BookingId)

  return m.EngageSubscribers(bookingContainer)
}

func (m *BookingNotificationApi) RetreiveBookingContainer(bookingId int) *BookingContainer {

  return &BookingContainer{
      Booking: m.RepositoryFactory.CreateBookingRepository().GetExtView(bookingId),
    }
}

func (m *BookingNotificationApi) EngageSubscribers(bookingContainer *BookingContainer) *NotificationStatus {

  notificationStatuses := []*NotificationStatus{}
  notificationStatusChan := make(chan *NotificationStatus)

  var wg sync.WaitGroup

  wg.Add(len(m.Subscribers))

  for _, subscriber := range m.Subscribers {

    go func() {

      defer func(logScope roomresutils.ILog) {
    		if err := recover(); err != nil {

    			logScope.LogEvent(roomresutils.EventTypeError,
    				"Subscriber error" ,
    				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
    			)

    			return

    		}
    	}(m.LogScope)

      defer wg.Done()
      notificationStatusChan <- subscriber.Broadcast(bookingContainer)
    }()
  }

  go func() {
    for notificationStatus := range notificationStatusChan {
      notificationStatuses = append(notificationStatuses, notificationStatus)
    }
  }()

  wg.Wait()

  for _, notificationStatus := range notificationStatuses {
    if notificationStatus.Status == NotificationStatusFailure {
      return notificationStatus
    }
  }

  return &NotificationStatus{ Status : NotificationStatusSuccess }
}
