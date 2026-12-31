package main

import (
	"fmt"
	"time"
)

func checkNode(name string) {
	fmt.Println("Start checking:", name)

	time.Sleep(2 * time.Second)

	fmt.Println("Finished checking:", name)
}

func main() {
	start := time.Now()

	go checkNode("ms1")
	go checkNode("ms2")
	go checkNode("ms3")

	time.Sleep(3 * time.Second)

	fmt.Println("Total time:", time.Since(start))
}
