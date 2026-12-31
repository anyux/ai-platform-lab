package main

import (
	"fmt"
	"time"
)

func worker() {
	fmt.Println("worker started")

	time.Sleep(200 * time.Second)
	fmt.Println("worker finished")
}

func main() {
	fmt.Println("main started")
	go worker()
	fmt.Println("main finished")
	time.Sleep(3 * time.Second)
}
