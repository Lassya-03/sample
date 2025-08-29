package main

import "fmt"

func greet() {
	var name string
	fmt.Print("Enter your name:")
	fmt.Scanln(&name)
	fmt.Println("Hello", name)

}
