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
			var id, title, author string
			fmt.Print("Enter book ID: ")
			fmt.Scan(&id)
			fmt.Print("Enter book title: ")
			fmt.Scan(&title)
			fmt.Print("Enter book author: ")
			fmt.Scan(&author)
			book := Book{
				ID:     id,
				Title:  title,
				Author: author,
			}
			err := lib.AddBook(book)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added successfully!")
			}
		case 2:
			var id string
			fmt.Print("Enter book ID to borrow: ")
			fmt.Scan(&id)
			err := lib.BorrowBook(id)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed successfully!")
			}
		case 3:
			var id string
			fmt.Print("Enter book ID to return: ")
			fmt.Scan(&id)
			err := lib.ReturnBook(id)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned successfully!")
			}
		case 4:
			list := lib.ListAvailableBooks()
			if len(list) == 0 {
				fmt.Println("No available books.")
				continue
			}
			for _, book := range list {
				fmt.Println(book)
			}
		case 5:
			return
		default:
			fmt.Println("Wrong choice")
		}

	}
}
