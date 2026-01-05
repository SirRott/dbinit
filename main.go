package main

import "fmt"

func main() {
	fmt.Println("Welcome to dbinit")
	fmt.Println("")

	fmt.Print("What is your name? ")
	var name string
	fmt.Scanln(&name)
	fmt.Printf("Hello, %s!\n", name)
}
