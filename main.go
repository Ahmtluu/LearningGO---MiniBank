package main

import "fmt"

func main() {

	accountBalance := checkBalance()

	for {
		showOptions()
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
