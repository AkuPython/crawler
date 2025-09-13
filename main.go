package main

import (
	"fmt"
	"os"
)

func main() {
	a := os.Args[1:]
	if len(a) < 1 {
		fmt.Println("no website provided")
		os.Exit(1)
	} else if len(a) > 1 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}
	fmt.Printf("starting crawl of: %s\n", a[0])

}
