package main

import "fmt"

func main() {
	//age := 16

	// if age < 18 {
	// 	fmt.Println("You are a minor.")
	// } else if age >= 18 && age < 65 {
	// 	fmt.Println("You are an adult.")
	// } else {
	// 	fmt.Println("You are a senior.")
	// }

	userAccess := map[string]bool{
		"admin": true,
		"user":  false,
	}

	if hasAccess, ok := userAccess["mani"]; ok && hasAccess {
		fmt.Println(ok)
		fmt.Println(hasAccess)
		fmt.Println("Admin access granted.")
	} else {
		fmt.Println(ok)
		fmt.Println(hasAccess)
		fmt.Println("User access denied.")
	}
}
