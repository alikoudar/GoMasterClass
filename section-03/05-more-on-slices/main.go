package main

import (
	"fmt"
	"slices"
)

func main() {
	original := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Printf("Original: %v len: %d cap: %d\n", original, len(original), cap(original))

	s1 := original[2:5] // Creates a slice from index 2 to 4
	fmt.Printf("s1: %v len: %d cap: %d\n", s1, len(s1), cap(s1))

	s2 := original[:4]
	fmt.Printf("s2: %v len: %d cap: %d\n", s2, len(s2), cap(s2))

	s3 := original[6:]
	fmt.Printf("s3: %v len: %d cap: %d\n", s3, len(s3), cap(s3))

	fmt.Println(slices.Contains(s3, 8))

	s3 = slices.Insert(s3, 1, 1000)
	fmt.Printf("s3 after insert: %v len: %d cap: %d\n", s3, len(s3), cap(s3))

	fmt.Println(&s3)
}
