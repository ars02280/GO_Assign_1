package main

import (
	"assign_1/bank"
	"assign_1/company"
	"assign_1/library"
	"assign_1/shapes"
	"fmt"
)

func main() {
	for {

		fmt.Println("1. library")
		fmt.Println("2. shapes")
		fmt.Println("3. company")
		fmt.Println("4. bank")
		fmt.Println("5. Exit")

		var choice int
		fmt.Print("Enter your choice: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			library.MainMenu()
		case 2:
			shapes.Run()
		case 3:
			company.Run()
		case 4:
			bank.MainMenu()
		case 5:
			return
		default:
			fmt.Println("Wrong choice")
		}

	}

}
