package main

import (
	"container/ring"
	"fmt"
	"strconv"
)

func main() {
	var data = ring.New(5)

	// data.Value = "Value 1"

	// data = data.Next()
	// data.Value = "Value 2"
	
	// data = data.Next()
	// data.Value = "Value 3"

	// data = data.Next()
	// data.Value = "Value 4"

	// data = data.Next()
	// data.Value = "Value 5"

	for x := 1; x <= data.Len(); x++ {
		data.Value = "Value " + strconv.Itoa(x)
		data = data.Next()
	}

	data.Do(func(value any) {
		fmt.Println(value)
	})
}