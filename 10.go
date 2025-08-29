package main

import "fmt"

func Smallest() {
	var a int
	var b int
	fmt.Print("Enter a number: ")
	fmt.Scan(&a)
	fmt.Print("Enter b number: ")
	fmt.Scan(&b)
	if a < b {
		fmt.Println("a is the smallest number")
	} else if b < a {
		fmt.Println("b is the smallest number")
	} else {
		fmt.Println("Both numbers are equal")
	}

}
