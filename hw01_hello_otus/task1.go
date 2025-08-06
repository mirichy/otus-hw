package main

import (
	"fmt"

	"golang.org/x/example/hello/reverse"
)

var inText = "Hello, OTUS!"

func main() {
	fmt.Println(reverse.String(inText))
}
