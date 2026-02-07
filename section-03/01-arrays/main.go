package main

import "fmt"

func main() {
	// var numbers [3]int

	// numbers[0] = 10
	// numbers[1] = 20
	// numbers[2] = 30
	// numbers[3-1] = 40

	// fmt.Println(numbers)

	// for _, v := range numbers {
	// 	fmt.Println(v)
	// }

	var matrix [2][3]int

	matrix[0][0] = 1
	matrix[0][1] = 3
	matrix[0][2] = 5
	matrix[1][0] = 2
	matrix[1][1] = 4
	matrix[1][2] = 6

	fmt.Println(matrix)
}
