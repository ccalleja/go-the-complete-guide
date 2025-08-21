package main

import "fmt"

func displayOptions() {
	fmt.Println("What do you want to do?")
	fmt.Println("1. Check balance")
	fmt.Println("2. Deposit money")
	fmt.Println("3. Withdraw money")
	fmt.Println("4. Exit")
}

func handleStartError(loadErr error) {
	if loadErr != nil {
		fmt.Println("\033[31mIMPORTANT: Failed to load balance file!!\033[0m")
		fmt.Println("\u001B[31m----------------------------------------\u001B[0m")
		//panic("Can't continue execution without balances.")
	}
}
