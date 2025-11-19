package utils

import "fmt"

type TaskManagerSettings struct {
	MaxConcurrentProcessors int `json:"maxConcurrentProcessors"`
	MaxTaskBufferSize       int `json:"maxTaskBufferSize"`
}

type TaskManager struct {
	Settings         *TaskManagerSettings
	ProcessorFactory ITaskProcessorFactory

	TaskItemsChannel chan *TaskItem
	FullStop         chan bool
}

func CreateTaskManager(settings *TaskManagerSettings, processorFactory ITaskProcessorFactory) *TaskManager {

	return &TaskManager{
		Settings:         settings,
		ProcessorFactory: processorFactory,
	}
}

type TaskItem struct {
	Payload ITaskItemPayload
}

type ITaskItemPayload interface {
}

type ITaskProcessorFactory interface {
	CreateTaskProcessor() ITaskProcessor
}

type ITaskProcessor interface {
	Process(taskItem *TaskItem) bool
}

func (m *TaskManager) AddTaskItem(taskItem *TaskItem) {

	if len(m.TaskItemsChannel) <= m.Settings.MaxTaskBufferSize {

		go func() {

			defer func() {
				if err := recover(); err != nil {
					fmt.Println("AddTaskItem Recovered: ", err)
				}
			}()

			m.TaskItemsChannel <- taskItem
		}()
	}

	if float32(len(m.TaskItemsChannel)) / float32(m.Settings.MaxTaskBufferSize) > 0.1 {
		fmt.Println("Task Queue Size : ", len(m.TaskItemsChannel))
	}
}

func (m *TaskManager) StartProcessing() {

	m.TaskItemsChannel = make(chan *TaskItem, m.Settings.MaxTaskBufferSize)
	m.FullStop = make(chan bool)

	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("StartProcessing Recovered: ", err)
			}
		}()

		defer close(m.TaskItemsChannel)

		availableProcessors := make(chan ITaskProcessor, m.Settings.MaxConcurrentProcessors)

		for i := 0; i < m.Settings.MaxConcurrentProcessors; i++ {
			availableProcessors <- m.ProcessorFactory.CreateTaskProcessor()
		}

		for {

			select {
			case nextTask := <-m.TaskItemsChannel:
				{
					select {
					case availableProcessor := <-availableProcessors:
						{

							go func() {

								defer func() {
									if err := recover(); err != nil {
										fmt.Println("availableProcessor.Process Recovered: ", err)
									}
								}()

								availableProcessor.Process(nextTask)

								availableProcessors <- availableProcessor
							}()
						}
					case <-m.FullStop:
						{

							// write logs
						}
					}
				}
			case <-m.FullStop:
				{
					// stop current channels
				}
			}
		}

	}()
}

func (m *TaskManager) StopProcessing() {

	if m.FullStop != nil {
		close(m.FullStop)
	}
}
