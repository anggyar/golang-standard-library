package main

import (
	"container/list"
	"fmt"
)

func main() {
	var data *list.List= list.New()

	data.PushBack("Naruto")
	data.PushBack("Uzumaki")
	data.PushBack("is")
	data.PushBack("The Hokage")

	var head *list.Element = data.Front()
	fmt.Println(head.Value) //Naruto

	next := head.Next()
	fmt.Println(next.Value) //Uzumaki

	next = next.Next()
	fmt.Println(next.Value) //is

	next = next.Next()
	fmt.Println(next.Value) //The Hokage

	for e := data.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}
}