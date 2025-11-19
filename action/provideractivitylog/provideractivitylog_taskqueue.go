package provideractivitylog

import (
	"roomres/model"
	"roomres/rrcontext"
	"roomres/utils"
)

type ProviderActivityLogTaskProcessor struct {
	ProviderActivityLogAction *ProviderActivityLogAction
}

func CreateProviderActivityLogTaskProcessor(ProviderActivityLogAction *ProviderActivityLogAction) *ProviderActivityLogTaskProcessor {
	return &ProviderActivityLogTaskProcessor{ProviderActivityLogAction: ProviderActivityLogAction}
}

type ProviderActivityLogTaskPricessorFactory struct {
	Context *rrcontext.Context
}

func CreateProviderActivityLogTaskPricessorFactory(context *rrcontext.Context) *ProviderActivityLogTaskPricessorFactory {

	return &ProviderActivityLogTaskPricessorFactory{Context: context}
}

func (m *ProviderActivityLogTaskPricessorFactory) CreateTaskProcessor() utils.ITaskProcessor {

	return utils.ITaskProcessor(CreateProviderActivityLogTaskProcessor(NewProviderActivityLogAction(m.Context)))
}

func (m *ProviderActivityLogTaskProcessor) Process(taskItem *utils.TaskItem) bool {

	payload := taskItem.Payload.(*model.ProviderActivityLogPayload)

	m.ProviderActivityLogAction.ProcessProviderActivityLogPayload(payload)

	return true
}
