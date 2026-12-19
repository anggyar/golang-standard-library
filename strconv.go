package main

import (
	"fmt"
	"strconv"
)

func main() {
	result, err := strconv.ParseBool("true")
	if err != nil {
		fmt.Println("Error", err.Error())
	} else {
		fmt.Println(result)
	}

	// strconv.Atoi = string to integer, bisa juga string to int64
	resultInt, err2 := strconv.Atoi("1000")
	if err2 != nil {
		fmt.Println("error", err2.Error())
	} else {
		fmt.Println(resultInt)
	}

	binary := strconv.FormatInt(26, 2)
	fmt.Println(binary)

	var stringInt string = strconv.Itoa(222)
	fmt.Println(stringInt)
}