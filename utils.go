package main

import (
	"fmt"
	"os"
	"strconv"
)

const FILENAME = "balance.txt"

func getValue(message string) float64 {
	var money float64
	fmt.Print(message)
	fmt.Scan(&money)
	return money
}

func checkBalance() float64 {

	balance, err := getBalanceFromFile(FILENAME)

	if err != nil {
		fmt.Println("Error!", err)
	}

	return balance
}

func depositBalance() float64 {
	currentBalance, _ := getBalanceFromFile(FILENAME)
	deposit := getValue("How much money you want to deposit: ")
	newBalance := currentBalance + deposit
	writeBalanceToFile(newBalance)
	return newBalance
}

func withdrawMoney() float64 {
	currentBalance, _ := getBalanceFromFile(FILENAME)
	withDraw := getValue("How much money you want to withdraw: ")
	newBalance := currentBalance - withDraw

	if newBalance < 0 || withDraw < 0 {
		fmt.Println("You can't withdraw more than your account balance!")
		return currentBalance
	} else {
		writeBalanceToFile(newBalance)
		return newBalance
	}
}

func writeBalanceToFile(balance float64) {
	balanceText := fmt.Sprint(balance)
	os.WriteFile(FILENAME, []byte(fmt.Sprint(balanceText)), 0644)
}

func getBalanceFromFile(fileName string) (float64, error) {
	data, err := os.ReadFile(fileName)

	if err != nil {
		fmt.Println("Balance file not found, creating with default value....")
		os.WriteFile(FILENAME, []byte(fmt.Sprint(0)), 0644)
	}

	balanceText := string(data)
	balance, _ := strconv.ParseFloat(balanceText, 64)

	return balance, nil
}
