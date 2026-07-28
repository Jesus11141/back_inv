package main

import (
	"fmt"
	"github.com/byron-perez/go-pkcs12"
)

func main() {
	var data []byte
	var pass string
	
	// Try 3 return values
	key, cert, err := pkcs12.Decode(data, pass)
	fmt.Printf("%T %T %v\n", key, cert, err)
}
