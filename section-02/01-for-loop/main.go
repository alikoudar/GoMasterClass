package main

import "fmt"

func main() {
	// for loop
	// for i := 1; i <= 10; i++ {
	// 	fmt.Println(i)
	// }

	// while loop style using for
	// k := 5
	// for k >= 0 {
	// 	fmt.Println(k)
	// 	k--
	// }

	fruits := []string{"apple", "banana", "cherry"}
	for _, value := range fruits {
		fmt.Println(value)
	}

}
