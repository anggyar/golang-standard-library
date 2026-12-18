package main

import "fmt"

func main() {
	firstName := "Naruto"
	lastName := "Uzumaki"

	fmt.Println("Hello '", firstName, lastName, "'")
	fmt.Printf("Hello '%s %s'\n", firstName, lastName)
}