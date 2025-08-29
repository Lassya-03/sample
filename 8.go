package main

import "fmt"

func alleven_numbers() {
	var n int
	fmt.Print("Enter a number: ")
	fmt.Scanln(&n)
	for i := 0; i <= n; i++ {
		if i%2 == 0 {
			fmt.Println(i)
		}
	}
}
