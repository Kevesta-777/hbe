package main

import (
	"fmt"
	"time"
)

func main() {

	go func() {

		go func() {

			<-time.After(time.Second * 5)
			fmt.Printf("child - DONE\n")
		}()

		<-time.After(time.Second * 2)

		fmt.Printf("parent - DONE\n")
	}()

	<-time.After(time.Second * 10)

	fmt.Printf("global - DONE\n")
}
