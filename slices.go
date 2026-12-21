package main

import (
	"fmt"
	"slices"
)

func main() {
	names := []string{"Udin", "Jaelani", "Kurniawan"}
	values := []int{100, 95, 80, 85}

	fmt.Println(slices.Min(names))
	fmt.Println(slices.Min(values))
	fmt.Println(slices.Max(values))
	fmt.Println(slices.Contains(names, "Udin"))
	fmt.Println(slices.Index(names, "Jaelani"))
}
