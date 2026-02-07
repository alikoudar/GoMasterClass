package main

import "fmt"

func main() {
	studentGrades := map[string]int{
		"Alice":   85,
		"Bob":     92,
		"Charlie": 78,
	}

	fmt.Println(studentGrades)
	studentGrades["Diana"] = 88
	studentGrades["Alice"] = 90

	fmt.Println(studentGrades)

	alice, ok := studentGrades["Alice"]
	if ok {
		fmt.Printf("Alice's grade: %d\n", alice)
	} else {
		fmt.Println("Alice's grade not found")
	}

	delete(studentGrades, "Alice")
	delete(studentGrades, "Bob")
	fmt.Println(studentGrades)
}
