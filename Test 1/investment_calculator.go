package main

import (
	"fmt"
	"math"
)

// modules have 1 or more packages
// apps need to have a main package with a main class to be executed
func main() {
	const inflationRate float64 = 2.5
	var expectedReturnRate, investmentAmount, years float64

	fmt.Print("Input the amount for your investment: ")
	fmt.Scan(&investmentAmount)

	fmt.Print("Input the expected return rate: ")
	fmt.Scan(&expectedReturnRate)

	fmt.Print("Input the number of years for your investment: ")
	fmt.Scan(&years)

	futureValue := investmentAmount * math.Pow(1+expectedReturnRate/100, years)
	futureValuePostInflation := futureValue / math.Pow(1+inflationRate/100, years)

	fmt.Println(fmt.Sprintf("%s €%.2f", "Value exc inflation:", futureValue))
	fmt.Println(fmt.Sprintf("%s €%.2f", "Value after inflation:", futureValuePostInflation))
}

// revenue, expenses, tax rate
// profit before tax, earnings after tax
