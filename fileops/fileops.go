package fileops

import (
	"fmt"
	"os"
	"strconv"
)

func WriteBalanceToFile(balance float64, filename string) {
	balanceText := fmt.Sprint(balance)
	os.WriteFile(filename, []byte(fmt.Sprint(balanceText)), 0644)
}

func GetBalanceFromFile(fileName string) (float64, error) {
	data, err := os.ReadFile(fileName)

	if err != nil {
		fmt.Println("Balance file not found, creating with default value....")
		os.WriteFile(fileName, []byte(fmt.Sprint(0)), 0644)
	}

	balanceText := string(data)
	balance, _ := strconv.ParseFloat(balanceText, 64)

	return balance, nil
}
