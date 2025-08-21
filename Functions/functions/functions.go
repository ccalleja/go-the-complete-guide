package functions

import "fmt"

const DOUBLE = "DOUBLE"
const TRIPLE = "TRIPLE"

func main() {
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	doubled := doubleNumbers(&numbers)
	fmt.Println(doubled)

	doubled = transform(&numbers, getTransformerFunction(DOUBLE))
	fmt.Println(doubled)
	tripled := transform(&numbers, triple)
	fmt.Println(tripled)
}

func doubleNumbers(numbers *[]int) []int {
	dNumbers := []int{}
	for _, value := range *numbers {
		dNumbers = append(dNumbers, double(value))
	}

	return dNumbers
}

func double(number int) int {
	return number * 2
}

func triple(number int) int {
	return number * 3
}

type transformerFn func(int) int

func transform(nums *[]int, transformer transformerFn) []int {
	transformed := []int{}
	for _, value := range *nums {
		transformed = append(transformed, transformer(value))
	}
	return transformed
}

func getTransformerFunction(name string) transformerFn {
	switch name {
	case DOUBLE:
		return double
	case TRIPLE:
		return triple
	}
	return double
}
