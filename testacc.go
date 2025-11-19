package main

import (
	"fmt"
	"time"
)

func main() {

	const (
		maxNum int     = 5
		maxT   float64 = 10 //seconds
	)

	var outputChannel chan string = make(chan string)

	var tasks []int

	for i := 1; i <= 100; i++ {
		tasks = append(tasks, i)
	}

	var totalTime time.Duration

	results := []string{}

	currentTaskIndex := 0

	for currentTaskIndex < maxNum {

		go workingFunc(tasks[currentTaskIndex], outputChannel)

		currentTaskIndex++
	}

	for len(results) < len(tasks) {

		// calculate the remaining delay in seconds
		remaining := maxT - totalTime.Seconds()

		time1 := time.Now()

		select {
		case output := <-outputChannel:
			results = append(results, output)
		case <-time.After(time.Duration(float64(time.Second) * remaining)):
			break
		}

		time2 := time.Now()

		duration := time2.Sub(time1)

		totalTime = time.Duration(float64(time.Second) * (totalTime.Seconds() + duration.Seconds()))

		if totalTime.Seconds() >= maxT {
			break
		}

		if currentTaskIndex < len(tasks) {
			go workingFunc(tasks[currentTaskIndex], outputChannel)
		}
	}

	fmt.Printf("%d - %d\n", len(results), len(tasks))
}

func workingFunc(id int, outputChannel chan string) {

	<-time.After(time.Second * 1)

	outputChannel <- fmt.Sprintf("%d", id)
}
