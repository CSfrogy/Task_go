package main

import (
	"fmt"
	"os"
)

func main() {

	for i, arg := range os.Args {
		fmt.Printf("Print every %d and %s\n", i, arg)
	}
}
