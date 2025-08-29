package main

import "fmt"

func even_odd() {
	var a int
	fmt.Println("Enter a number:")
	fmt.Scanln(&a)
	if a%2 == 0 {
		fmt.Println("The number is even.")
	} else {
		fmt.Println("The number is odd.")
	}
}
