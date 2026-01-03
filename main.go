package main

import "fmt"

func main() {

	accountBalance := checkBalance()

	for {
		fmt.Println("Welcome to Go Bank")
		fmt.Println("What do you want to do?")
		fmt.Println("1. Check balance")
		fmt.Println("2. Deposit money")
		fmt.Println("3. Withdraw money")
		fmt.Println("4. Exit")

		var choice int
		fmt.Print("Select your choice: ")
		fmt.Scan(&choice)
		fmt.Println("Your choice is: ", choice)

		switch choice {
		case 1:
			accountBalance = checkBalance()
			fmt.Printf("Current balance is: %.2f\n", accountBalance)
		case 2:
			accountBalance = depositBalance()
			fmt.Printf("Current balance is: %.2f\n", accountBalance)

		case 3:
			accountBalance = withdrawMoney()
			fmt.Printf("Current balance is: %.2f\n", accountBalance)

		case 4:
			fmt.Println("Good Bye!")
			return
		default:
			fmt.Println("Invalid choice")

		}
	}

}
