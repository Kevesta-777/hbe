package action

import (
	"fmt"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"time"
)

const (
	EventSchedulerProcessorResult_Success = 1
	EventSchedulerProcessorResult_Failed  = 2
)

type EventSchedulerProcessor interface {
	ProcessEvent(eventSchedule *repository.EventSchedule) int
}

type EventSchedulerAction struct {
	Context                 *rrcontext.Context
	Log                     utils.ILog
	EventScheduleRepository repository.IEventScheduleRepository

	RegisteredProcessors map[int]EventSchedulerProcessor
}

func NewEventSchedulerAction(context *rrcontext.Context) *EventSchedulerAction {
	ret := &EventSchedulerAction{
		Context:                 context,
		EventScheduleRepository: context.RepositoryFactory.CreateEventScheduleRepository(),

		RegisteredProcessors: map[int]EventSchedulerProcessor{},
	}

	ret.RegisteredProcessors[repository.AttractionUpsellEvent] = NewEventUpsellProcessorAction(context)

	return ret
}

func (m *EventSchedulerAction) ProcessActiveEvents(currentDate time.Time) {

	// get top N events to process from db
	events := m.EventScheduleRepository.GetEvents(&currentDate)
	fmt.Println("fetched events:", len(events))

	// loop thru events
	for _, event := range events {
		// send to the RegisteredProcessors
		processAction := m.RegisteredProcessors[event.EventTypeId]
		if processAction != nil {
			processAction.ProcessEvent(event)
		}
	}
}
