package main

import "fmt"

func Greatest() {
	var a int
	var b int
	fmt.Print("enter a number")
	fmt.Scan(&a)
	fmt.Print("enter b number")
	fmt.Scan(&b)
	if a > b {
		fmt.Print("a is greatest number")
	} else {
		fmt.Print("b is greatest number")
	}
}
