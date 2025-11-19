package main

import (
	"fmt"
	"time"
)

func displayTime() {
	fmt.Println(time.Now())
}

func main() {
	fmt.Println("Hello, world!")
	displayTime()
}
