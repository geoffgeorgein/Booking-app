package main

import "fmt"

func main() {
	fmt.Println("Hello in gO!")

	var userName string

	fmt.Println("Enter Username")

	fmt.Scan(&userName)

	fmt.Printf("User %v name", userName)

}
