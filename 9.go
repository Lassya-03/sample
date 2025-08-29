package main

import "fmt"

func Multiplication_Table() {
	var n int
	fmt.Print("Enter a number: ")
	fmt.Scanln(&n)
	for i := 1; i <= 10; i++ {
		fmt.Println(n, "x", i, "=", n*i)
	}
}
