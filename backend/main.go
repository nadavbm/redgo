package main

import (
	"fmt"
	"time"
)

func main() {
	for {
		fmt.Println("I'm backend")
		time.Sleep(30 * time.Second)
	}
}
