package functions

import "fmt"

func main() {
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	doubled := transform(&numbers, double)
	fmt.Println(doubled)
	tripled := transform(&numbers, triple)
	fmt.Println(tripled)
	byFive := transform(&numbers, func(i int) int {
		return i * 5
	})
	fmt.Println(byFive)

	doubleFn := createTransformer(2)
	fmt.Println(doubleFn(5))
	tripleFn := createTransformer(3)
	fmt.Println(tripleFn(5))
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

func createTransformer(factor int) func(int) int {
	return func(num int) int {
		return num * factor
	}
}
