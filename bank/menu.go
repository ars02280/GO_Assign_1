package bank

import "fmt"

func MainMenu() {

	acc := NewBankAccount("123456", "John Doe", 1000.0)

	for {

		fmt.Println("1. Deposit")
		fmt.Println("2.Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("5. Exit")

		var choice int
		fmt.Print("Enter your choice: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			var dep float64
			fmt.Print("Enter deposit: ")
			fmt.Scan(&dep)
			err := acc.Deposit(dep)
			if err != nil {
				fmt.Println("Error:", err)
			}
		case 2:
			var with float64
			fmt.Print("Enter withdrawal: ")
			fmt.Scan(&with)
			err := acc.Withdraw(with)
			if err != nil {
				fmt.Println("Error:", err)
			}
		case 3:
			fmt.Printf("Current balance: %.2f\n", acc.GetBalance())
		case 4:
			fmt.Println("Transaction History:")
			for _, transaction := range acc.transactionHistory {
				fmt.Println(transaction)
			}
		case 5:
			return
		default:
			fmt.Println("Wrong choice")
		}

	}
}
