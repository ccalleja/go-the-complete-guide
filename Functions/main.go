package main

import "fmt"

func main() {
	fmt.Println(factorial(5))

	numbers := []int{5, 4, 3, 2, 1}
	fmt.Println(sumup(numbers))
	fmt.Println(sumupVariadic(5, 4, 2))
	fmt.Println(sumupVariadic(numbers...))
}

func factorial(number int) int {
	// factorial of 5 => 5 * 4 * 3 * 2 * 1 => 120

	// NO RECURSION
	//result := 1
	//for i := 1; i <= number; i++ {
	//	result *= i
	//}
	//return result

	// RECURSION
	if number == 0 {
		return 1
	}
	return number * factorial(number-1)
}

// VARIADIC - any amount of parameters
func sumupVariadic(numbers ...int) int {
	sum := 0

	for _, val := range numbers {
		sum += val
	}

	return sum
}

func sumup(numbers []int) int {
	sum := 0

	for _, val := range numbers {
		sum += val
	}

	return sum
}
