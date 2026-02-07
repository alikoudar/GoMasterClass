package main

import (
	"fmt"
	"time"
)

func main() {
	hour := time.Now().Hour()

	switch {
	case hour < 12:
		fmt.Println("It's morning!")
	case hour < 17:
		fmt.Println("It's afternoon.")
	case hour < 21:
		fmt.Println("It's evening.")
	default:
		fmt.Println("It's night.")
	}
}
