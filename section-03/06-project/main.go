package main

import "fmt"

type Contact struct {
	ID    int
	Name  string
	Email string
	Phone string
}

var contactList []Contact
var contactIndexByName = make(map[string]int)
var nextID = 1

func init() {
	contactList = make([]Contact, 0)
	contactIndexByName = make(map[string]int)
}

func addContact(name, email, phone string) {
	if _, exists := contactIndexByName[name]; exists {
		fmt.Printf("Contact with name %s already exists\n", name)
		return
	}
	contactList = append(contactList,
		Contact{ID: nextID,
			Name:  name,
			Email: email,
			Phone: phone})
	nextID++
}
func getContactByName(name string) *Contact {
	if index, exists := contactIndexByName[name]; exists {
		return &contactList[index]
	}
	return nil
}

func main() {
	addContact("John Doe", "john@example.com", "123-456-7890")
	addContact("Jane Smith", "jane@example.com", "098-765-4321")
	addContact("Jane Smith", "jane@example.com", "098-765-4321")
	addContact("Celine Dion", "celine@example.com", "987-543-210")
	fmt.Println("Contact List:")
	for _, contact := range contactList {
		fmt.Printf("ID: %d, Name: %s, Email: %s, Phone: %s\n",
			contact.ID, contact.Name, contact.Email, contact.Phone)
	}
}
