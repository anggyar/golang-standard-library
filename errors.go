package main

import (
	"errors"
	"fmt"
)

var (
	ValidationError = errors.New("Validation error")
	NotFoundError = errors.New("Not found error")
)

func GetById(id string) error {
	if id == "" {
		return ValidationError
	}

	if id != "Anggyar" {
		return NotFoundError
	}

	// Sukses, return nil
	return nil
}
func main() {
	err := GetById("Anggyar")
	if err != nil {
		if errors.Is(err, ValidationError){
			fmt.Println("Validation Error")
		} else if errors.Is(err, NotFoundError) {
			fmt.Println("Not Found Error")
		} else {
			fmt.Println("Unknown Error")
		}
	} else {
		fmt.Println("Success")
	}

	
}