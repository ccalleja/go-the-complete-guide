package main

import (
	"errors"
	"fmt"
	"log"
	"os"
)

// TEST_CONST This is perfectly normal
const TEST_CONST = "File level declaration example"

// Task 2
// 1. Validate user input
//		error msg and exit if invalid
// 		no negative numbers
//		not 0
// 2. Store calculated results

func main() {
	revenue, expenses, taxRate, err := collectInput()
	if err != nil {
		log.Fatal(err)
	}
	ebt, profit, ratio := calculateResults(revenue, expenses, taxRate)
	printResults(ebt, profit, ratio)
}

// func collectInput() (float64, float64, float64) {
// ..var revenue, expenses, taxRate float64
// This is an alternative way to define return types and also define the variables in one go
func collectInput() (revenue, expenses, taxRate float64, err error) {
	//fmt.Print("Input the total yearly revenue amount: ")
	//fmt.Scan(&revenue)
	revenue, revenueErr := askForInput("Input the total yearly revenue amount: ")
	//fmt.Print("Input the total yearly expenses: ")
	//fmt.Scan(&expenses)
	expenses, expensesErr := askForInput("Input the total expenses: ")
	//fmt.Print("Input your tax rate: ")
	//fmt.Scan(&taxRate)
	taxRate, taxErr := askForInput("Input your tax rate: ")

	err = nil
	if revenueErr != nil || expensesErr != nil || taxErr != nil {
		err = errors.New("Could not collect all input")
	}

	return revenue, expenses, taxRate, err
}

func askForInput(message string) (input float64, err error) {
	fmt.Print(message)
	_, err = fmt.Scan(&input)
	if err != nil {
		//return 0, errors.New("Could not read input")
		panic("Could not read input")
	}
	if input <= 0 {
		//panic("Please enter a positive number")
		return 0, errors.New("Input must be positive")
	}
	return input, nil
}

func calculateResults(revenue, expenses, taxRate float64) (float64, float64, float64) {
	ebt := revenue - expenses
	profit := ebt * (1 - taxRate/100)
	ratio := ebt / profit

	storeResults(ebt, profit, ratio)

	return ebt, profit, ratio
}

func storeResults(ebt float64, profit float64, ratio float64) {

	file, err := os.OpenFile("calculated_profits.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	//err := os.WriteFile("calculated_profits.txt", []byte(balanceText), 0644)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	calculationsToStore := fmt.Sprintf("EBT: %.2f, Ratio: %.2f, Profit: %.2f\n", ebt, ratio, profit)

	if _, err := file.WriteString(calculationsToStore); err != nil {
		panic(err)
	} else {
		log.Println("Profits stored")
	}

}

func printResults(ebt, profit, ratio float64) {
	fmt.Printf("%s €%.2f\n", "Your earnings before Tax:", ebt)
	fmt.Printf("%s €%.2f\n", "Your earnings after Tax:", profit)
	fmt.Printf("%s %.2f%%\n", "Your Tax to Revenue ratio:", ratio)
}
