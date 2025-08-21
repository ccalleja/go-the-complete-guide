package main

import (
	"example.com/bank/fileops"
	"fmt"
	"github.com/Pallinder/go-randomdata"
)

const filename = "balance.txt"

func main() {
	//var accountBalance = 1000.00
	var accountBalance, loadErr = fileops.LoadFloatFromFile(filename)
	handleStartError(loadErr)

	fmt.Println("Welcome to the Bank! ", randomdata.SillyName())

	keepRunning := true
	//for {
	for keepRunning {
		displayOptions()
		var choice int
		fmt.Print("Choose: ")
		fmt.Scan(&choice)

		fmt.Println("Your choice:", choice)
		//checkBalanceSelected := choice == 1

		switch choice {
		case 1:
			fmt.Println("Balance:", accountBalance)
		case 2:
			var depositAmount float64
			fmt.Print("Deposit Amount: ")
			fmt.Scan(&depositAmount)
			if depositAmount <= 0 {
				fmt.Println("Invalid amount! Must be bigger than 0.")
				continue
			}
			accountBalance += depositAmount
			fmt.Println("Balance:", accountBalance)
			fileops.StoreFloatToFile(accountBalance, filename)
		case 3:
			var withdrawAmount float64
			fmt.Print("Withdraw Amount: ")
			fmt.Scan(&withdrawAmount)
			if withdrawAmount <= 0 {
				fmt.Println("Invalid amount! Must be bigger than 0.")
				continue
			}
			if withdrawAmount > accountBalance {
				fmt.Println("Invalid amount! Amount bigger than balance: ", accountBalance)
				continue
			}
			accountBalance -= withdrawAmount
			fmt.Println("Balance:", accountBalance)
			fileops.StoreFloatToFile(accountBalance, filename)
		case 4:
			fmt.Println("Goodbye!")
			//break
			keepRunning = false
		default:
			fmt.Println("Unrecognised choice, please choose again.")
		}
		fmt.Println("")
	}
}

/**
Same logic using if statement instead of switch
*/
//if checkBalanceSelected {
//	fmt.Println("Balance:", accountBalance)
//} else if choice == 2 {
//	var depositAmount float64
//	fmt.Print("Deposit Amount: ")
//	fmt.Scan(&depositAmount)
//	if depositAmount <= 0 {
//		fmt.Println("Invalid amount! Must be bigger than 0.")
//		continue
//	}
//	accountBalance += depositAmount
//	fmt.Println("Balance:", accountBalance)
//} else if choice == 3 {
//	var withdrawAmount float64
//	fmt.Print("Withdraw Amount: ")
//	fmt.Scan(&withdrawAmount)
//	if withdrawAmount <= 0 {
//		fmt.Println("Invalid amount! Must be bigger than 0.")
//		continue
//	}
//	if withdrawAmount > accountBalance {
//		fmt.Println("Invalid amount! Amount bigger than balance: ", accountBalance)
//		continue
//	}
//	accountBalance -= withdrawAmount
//	fmt.Println("Balance:", accountBalance)
//} else {
//	fmt.Println("Goodbye!")
//	//break
//	keepRunning = false
//}
