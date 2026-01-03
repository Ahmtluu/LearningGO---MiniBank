package main

import (
	"GoBank/fileops"
	"fmt"
)

const FILENAME = "balance.txt"

func showOptions() {
	fmt.Println("Welcome to Go Bank")
	fmt.Println("What do you want to do?")
	fmt.Println("1. Check balance")
	fmt.Println("2. Deposit money")
	fmt.Println("3. Withdraw money")
	fmt.Println("4. Exit")
}

func getValue(message string) float64 {
	var money float64
	fmt.Print(message)
	fmt.Scan(&money)
	return money
}

func checkBalance() float64 {

	balance, err := fileops.GetBalanceFromFile(FILENAME)

	if err != nil {
		fmt.Println("Error!", err)
	}

	return balance
}

func depositBalance() float64 {
	currentBalance, _ := fileops.GetBalanceFromFile(FILENAME)
	deposit := getValue("How much money you want to deposit: ")
	newBalance := currentBalance + deposit
	fileops.WriteBalanceToFile(newBalance, FILENAME)
	return newBalance
}

func withdrawMoney() float64 {
	currentBalance, _ := fileops.GetBalanceFromFile(FILENAME)
	withDraw := getValue("How much money you want to withdraw: ")
	newBalance := currentBalance - withDraw

	if newBalance < 0 || withDraw < 0 {
		fmt.Println("You can't withdraw more than your account balance!")
		return currentBalance
	} else {
		fileops.WriteBalanceToFile(newBalance, FILENAME)
		return newBalance
	}
}
