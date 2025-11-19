package action

import (
	"fmt"
	"roomres/action/email"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"

	uuid "github.com/satori/go.uuid"
)

type EventUpsellProcessorAction struct {
	Context *rrcontext.Context
	Log     utils.ILog

	EventScheduleRepository   repository.IEventScheduleRepository
	MerchpageClientRepository repository.IMerchpageClientRepository

	EmailAction *email.EmailAction
}

func NewEventUpsellProcessorAction(context *rrcontext.Context) *EventUpsellProcessorAction {

	return &EventUpsellProcessorAction{
		Context: context,

		EventScheduleRepository:   context.RepositoryFactory.CreateEventScheduleRepository(),
		MerchpageClientRepository: context.RepositoryFactory.CreateMerchpageClientRepository(),

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *EventUpsellProcessorAction) ProcessEvent(eventSchedule *repository.EventSchedule) int {
	fmt.Println("Start Process Event", eventSchedule.Id)

	//  send upsell email etc
	eventData := eventSchedule.AttractionUpsellEventData
	//create merchpage client
	pageUuid := uuid.Must(uuid.NewV4())
	merchpageClient := &repository.MerchpageClient{
		AgencyId:    eventData.AgencyId,
		UserId:      eventData.UserId,
		PageUuid:    fmt.Sprintf("%s", pageUuid),
		MerchPageId: eventData.MerchPageId,
		BookingId:   eventData.BookingId,
	}
	m.MerchpageClientRepository.Save(merchpageClient)

	//send email to client
	m.EmailAction.SendAttractionQuoteInviteToClient(eventData.CustomerEmail, eventData.CustomerName, merchpageClient)

	//update event status as processed
	eventSchedule.EventStatus = repository.EventStatusProcessed
	m.EventScheduleRepository.Save(eventSchedule)

	fmt.Println("Finished Process Event", eventSchedule.Id)

	return EventSchedulerProcessorResult_Success
}
