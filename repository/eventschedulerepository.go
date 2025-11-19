package repository

import (
	"encoding/json"
	"fmt"
	"roomres/utils"
	"time"
)

// event type
const (
	AttractionUpsellEvent int = 1
)

// event status
const (
	EventStatusActive    int = 1
	EventStatusProcessed int = 2
	EventStatusCancelled int = 3
)

type AttractionUpsellEventData struct {
	AgencyId      int    `json:"agencyId"`
	UserId        int    `json:"userId"`
	MerchPageId   int    `json:"merchPageId"`
	BookingId     int    `json:"bookingId"`
	CustomerName  string `json:"customerName"`
	CustomerEmail string `json:"customerEmail"`
}

type EventSchedule struct {
	Id            int       `gorm:"primary_key;column:id"`
	EventTypeId   int       `gorm:"column:event_type_id"`
	ObjectId      int       `gorm:"column:object_id"`
	EventStatus   int       `gorm:"column:event_status"`
	EventDataText string    `gorm:"column:event_data"`
	EventAt       time.Time `gorm:"column:event_at"`
	CreatedAt     time.Time `gorm:"column:created_at"`

	AttractionUpsellEventData *AttractionUpsellEventData `gorm:"-"`
}

func (m *EventSchedule) TableName() string {
	return "event_schedule"
}

type IEventScheduleRepository interface {
	Get(id int) *EventSchedule
	GetEvents(date *time.Time) []*EventSchedule
	GetActiveEvent(eventTypeId, objectId int) *EventSchedule
	Save(data *EventSchedule) *EventSchedule
}

type EventScheduleRepository struct {
	BaseRepository
}

func NewEventScheduleRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *EventScheduleRepository {

	rep := &EventScheduleRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *EventScheduleRepository) Save(data *EventSchedule) *EventSchedule {

	ormDb := m.GetConnection()

	if data.EventTypeId == AttractionUpsellEvent {
		eventData, _ := json.Marshal(data.AttractionUpsellEventData)
		data.EventDataText = string(eventData)
	}

	if data.Id == 0 {
		ormDb.Create(data)
	} else {
		ormDb.Save(data)
	}

	return data
}

func (m *EventScheduleRepository) Get(id int) *EventSchedule {

	ormDb := m.GetConnection()

	var ret *EventSchedule = &EventSchedule{}

	notFound := ormDb.Where(id).First(ret).RecordNotFound()

	if notFound {
		return nil
	} else {
		if ret.EventDataText != "" {
			if ret.EventTypeId == AttractionUpsellEvent {
				err := json.Unmarshal([]byte(ret.EventDataText), &ret.AttractionUpsellEventData)
				if err != nil {
					fmt.Println("Error on unmarshal", ret.EventDataText, err)
				}
			}
		}
		return ret
	}
}

func (m *EventScheduleRepository) GetActiveEvent(eventTypeId, objectId int) *EventSchedule {

	ormDb := m.GetConnection()

	var ret *EventSchedule = &EventSchedule{}

	notFound := ormDb.Where("event_type_id=? and object_id = ? and event_status = 1", eventTypeId, objectId).First(ret).RecordNotFound()

	if notFound {
		return nil
	} else {
		if ret.EventDataText != "" {
			if ret.EventTypeId == AttractionUpsellEvent {
				err := json.Unmarshal([]byte(ret.EventDataText), &ret.AttractionUpsellEventData)
				if err != nil {
					fmt.Println("Error on unmarshal", ret.EventDataText, err)
				}
			}
		}
		return ret
	}
}

func (m *EventScheduleRepository) GetEvents(date *time.Time) []*EventSchedule {

	ormDb := m.GetConnection()

	var events []*EventSchedule

	ormDb.Where("event_at <= ? and event_status = 1", date.Format(utils.LayoutYYYYMMDD)).Find(&events)

	for _, event := range events {
		if event.EventDataText != "" {
			if event.EventTypeId == AttractionUpsellEvent {
				err := json.Unmarshal([]byte(event.EventDataText), &event.AttractionUpsellEventData)
				if err != nil {
					fmt.Println("Error on unmarshal", event.EventDataText, err)
				}
			}
		}
	}

	return events
}
