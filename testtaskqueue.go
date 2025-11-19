package main

import (
	"fmt"
	"roomres/utils"
	"time"
)

type TestTaskPayload struct {
	Value string
}

type TestTaskProcessor struct {
	NumProcessed int
}

func (m *TestTaskProcessor) Process(taskItem *utils.TaskItem) bool {

	value := taskItem.Payload.(*TestTaskPayload).Value

	m.NumProcessed++
	taskNum := m.NumProcessed

	fmt.Printf("Processing Task %d %s \n", taskNum, value)

	time.Sleep(time.Second * 2)

	fmt.Printf("Processed Task %d %s \n", taskNum, value)

	return true
}

type TestTaskProcessingFactory struct {
	TestTaskProcessor *TestTaskProcessor
}

func (m *TestTaskProcessingFactory) CreateTaskProcessor() utils.ITaskProcessor {

	if m.TestTaskProcessor == nil {
		m.TestTaskProcessor = &TestTaskProcessor{}
	}

	return utils.ITaskProcessor(m.TestTaskProcessor)
}

func main() {

	taskManager := utils.CreateTaskManager(
		&utils.TaskManagerSettings{
			MaxConcurrentProcessors: 10,
			MaxTaskBufferSize:       100000,
		},
		&TestTaskProcessingFactory{},
	)

	taskManager.StartProcessing()

	for i := 0; i < 50; i++ {

		fmt.Printf("buffer len %d\n", len(taskManager.TaskItemsChannel))

		taskManager.AddTaskItem(&utils.TaskItem{
			Payload: &TestTaskPayload{Value: fmt.Sprintf("Test %d", i)},
		})
	}

	fmt.Printf("waiting for exit -------- \n")

	time.Sleep(time.Second * 30)
	taskManager.StopProcessing()
}
