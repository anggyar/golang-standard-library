package main

import (
	"flag"
	"fmt"
)

func main() {
	var username *string = flag.String("username", "root", "database usernam")
	password := flag.String("password", "root", "database password")
	var host *string = flag.String("host", "localhost", "database host")
	port := flag.Int("port", 0, "database port")

	// untuk membaca argumen commandline
	// perintah: go run flag.go --username=budi --password=password --host=localhost --port=3306
	flag.Parse()

	fmt.Println(*username)
	fmt.Println(*password)
	fmt.Println(*host)
	fmt.Println(*port)
}