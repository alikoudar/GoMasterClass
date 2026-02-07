package main

import "fmt"

func main() {
	names := []string{"Khoudar", "Mahamat", "Haoua", "Moussa", "Youssouf"}
	fmt.Println(names)

	// make a slice with length 3 and capacity 10

	items := make([]int, 3, 10)
	fmt.Println(items)
	fmt.Println(len(items), cap(items))
	items = append(items, 1, 2, 3, 4, 5, 6, 7, 8, 9)
	fmt.Println(items)
	fmt.Println(len(items), cap(items))
}
