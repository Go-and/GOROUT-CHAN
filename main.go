package main

import (
	"fmt"
	"time"
)

func sayHello(ch chan string) {
	time.Sleep(1 * time.Second)
	ch <- "Hello from goroutine!"
}
func main() {
	ch := make(chan string)
	go sayHello(ch)
	msg := <-ch
	fmt.Println(msg)
}
