package library

import "fmt"

func MainMenu() {

	lib := NewLibrary()

	for {

		fmt.Println("1. Add book")
		fmt.Println("2. Borrow book")
		fmt.Println("3. Return book")
		fmt.Println("4. List available books")
		fmt.Println("5. Exit")

		var choice int
		fmt.Print("Enter your choice: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:

			vat

			lib.AddBook(book)
		case 2:

		case 3:

		case 4:

		case 5:
			return
		default:
			fmt.Println("Wrong choice")
		}

	}

}
