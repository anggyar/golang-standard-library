package main

import (
	"fmt"
	"reflect"
)

type Sample struct {
	Name string `required:"true" max:"10"`
}

type Person struct {
	Name    string `required:"true" max:"10"`
	Address string `required:"true" max:"10"`
	Country string `required:"true" max:"10"`
}

func readField(value any) {
	var valueType reflect.Type = reflect.TypeOf(value)

	fmt.Println("Type name", valueType.Name())

	for i := 0; i < valueType.NumField(); i++ {
		var structField reflect.StructField = valueType.Field(i)
		fmt.Println(structField.Name, "with type", structField.Type)
		fmt.Println(structField.Tag.Get("required"))
		fmt.Println(structField.Tag.Get("max"))
	}
}

func IsValid(value any) (result bool) {
	result = true
	tipe := reflect.TypeOf(value) //return type
	fmt.Println("tipe:", tipe)

	for i := 0; i < tipe.NumField(); i++ {
		field := tipe.Field(i)
		fmt.Println(field)
		if field.Tag.Get("required") == "true" {
			data := reflect.ValueOf(value).Field(i).Interface()
			result = data != ""
			if result == false {
				return result
			}
		}
	}
	return result
}

func main() {
	readField(Sample{
		Name: "Anggyar",
	})

	readField(Person{
		Name:    "Udin",
		Address: "Jl. Soekarno Hatta, Dumai",
		Country: "Indonesia",
	})

	person := Person{
		Name:    "Eko",
		Address: "Jakarta",
		Country: "Indonesia",
	}

	fmt.Println(IsValid(person))
}
