package main

import "fmt"

func sum() {
	var a, b int
	fmt.Println("Enter two numbers:")
	fmt.Scanln(&a, &b)
	sum := a + b
	fmt.Println("The sum is:", sum)
}
