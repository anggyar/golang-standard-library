package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(strings.Contains("Naruto Uzumaki", "Naruto"))
	fmt.Println(strings.Split("Naruto Uzumaki", " "))
	fmt.Println(strings.ToLower("Naruto Uzumaki"))
	fmt.Println(strings.ToUpper("Naruto Uzumaki"))
	fmt.Println(strings.Trim("      Naruto Uzumaki.   ", " "))
	fmt.Println(strings.ReplaceAll("Naruto Uzumaki Naruto Shippuden", "Naruto", "Sasuke"))
}