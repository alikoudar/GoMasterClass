package main

import "fmt"

func modifyValue(val int) {
	val = val * 10
	fmt.Printf("Modified value %d\n", val)
}

func modifyPointer(val *int) {
	if val == nil {
		fmt.Println("Value is nil")
		return
	}
	*val = *val * 10
	fmt.Printf("Modified value %d\n", *val)
}

func main() {
	num := 5
	fmt.Printf("Original value %d\n", num)
	modifyValue(num)
	modifyPointer(&num)
	fmt.Printf("Original value now %d\n", num)
}
