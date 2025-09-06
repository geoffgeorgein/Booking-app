package main

import "fmt"

func main() {
	fmt.Println("Hello in gO!")

	var userName string

	var tik uint = 10
	// jkk
	fmt.Println("Enter Username")

	fmt.Scan(&userName)

	fmt.Printf("User %v name %v", userName, tik)

}
