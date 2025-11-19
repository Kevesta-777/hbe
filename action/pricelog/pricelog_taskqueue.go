package pricelog

import (
	"roomres/model"
	"roomres/rrcontext"
	"roomres/utils"
)

type PricelogTaskProcessor struct {
	PriceLogAction *PriceLogAction
}

func CreatePricelogTaskProcessor(priceLogAction *PriceLogAction) *PricelogTaskProcessor {
	return &PricelogTaskProcessor{PriceLogAction: priceLogAction}
}

type PricelogTaskPricessorFactory struct {
	Context *rrcontext.Context
}

func CreatePricelogTaskPricessorFactory(context *rrcontext.Context) *PricelogTaskPricessorFactory {

	return &PricelogTaskPricessorFactory{Context: context}
}

func (m *PricelogTaskPricessorFactory) CreateTaskProcessor() utils.ITaskProcessor {

	return utils.ITaskProcessor(CreatePricelogTaskProcessor(NewPriceLogAction(m.Context)))
}


func (m *PricelogTaskProcessor) Process(taskItem *utils.TaskItem) bool {

	payload := taskItem.Payload.(*model.PricelogPayload)

	m.PriceLogAction.ProcessPriceLogPayload(payload)

	return true
}