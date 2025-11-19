package main

import (
	"fmt"
	"sync"
	"time"
)

var a chan string = make(chan string)
var a_closed bool = false
var mutex sync.Mutex

type ClosableChannelPayload func(channel chan interface{})

type ClosableChannel struct {
	Channel  chan interface{}
	IsClosed bool
	Lock     sync.Mutex
}

func NewClosableChannel() *ClosableChannel {
	return &ClosableChannel{IsClosed: false, Channel: make(chan interface{})}
}

func (m *ClosableChannel) Close() {
	m.Lock.Lock()
	m.IsClosed = true
	close(m.Channel)
	m.Lock.Unlock()
}

func (m *ClosableChannel) Execute(payload ClosableChannelPayload) {

	m.Lock.Lock()
	if !m.IsClosed {
		payload(m.Channel)
	}
	m.Lock.Unlock()
}

func workingFunc(id int, closableChannel *ClosableChannel) {

	for i := id; i < id+10; i++ {

		closableChannel.Execute(func(channel chan interface{}) {

			channel <- fmt.Sprintf("%d\n", i)
		})

		if closableChannel.IsClosed {
			fmt.Printf("closure %d\n", i)
			break
		}

		<-time.After(time.Second * 10)
	}

}

func main() {

	var closableChannel *ClosableChannel = NewClosableChannel()

	for i := 0; i < 10; i++ {
		go workingFunc(i*100, closableChannel)
	}

	for {
		exit := false
		select {
		case qqq := <-closableChannel.Channel:
			fmt.Printf(qqq.(string))
			break
		case <-time.After(time.Second * 5):
			exit = true

			closableChannel.Close()

			break
		}

		if exit {

			break
		}
	}

	<-time.After(time.Second * 15)
}
