package main

import "fmt"

func main() {
	age := 32
	fmt.Println(age)

	var agePointer *int
	agePointer = &age // this points to the address of the original variable
	fmt.Println(agePointer)
	fmt.Println(*agePointer)
	agePointer2 := getAdultYearsMutate(agePointer)
	fmt.Println(*agePointer)
	fmt.Println(agePointer2)
	fmt.Println(age)
}

func getAdultYearsMutate(age *int) int {
	*age = *age - 18
	return *age
}
func getAdultYearsNoMutate(age *int) int {
	return *age - 18
}
