package main

import (
	"fmt"
	"time"
)

func greet(text string, done chan int) {
	fmt.Println(text)
	done <- 1
}

func slowGreet(text string, done_bool chan bool) {
	time.Sleep(3 * time.Second)
	fmt.Println(text)
	done_bool <- true
}

func main() {

	done := make(chan int)
	go greet("Hii...", done)
	go greet("How are you..", done)
	done_bool := make(chan bool)
	go slowGreet("Nice to meet you", done_bool)
	go greet("i am fine..", done)
	<-done
}
