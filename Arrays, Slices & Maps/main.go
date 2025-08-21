package main

import "fmt"

type floatMap map[string]float64

func (m floatMap) output() {
	// fmt.Println(m)
	for key, value := range m {
		fmt.Printf("%v: %v\r\n", key, value)
	}
}

func main() {

	// MAKING ARRAYS
	userNamesSlice := []string{} // array with a size created behind the scenes
	userNamesSlice = append(userNamesSlice, "John")
	userNamesSlice = append(userNamesSlice, "Jason")
	fmt.Println(userNamesSlice)

	// userNamesArray := [2]string{}
	// userNamesArray = append(userNamesSlice, "Jeremy") // error, out of bounds

	// userNames := make([]string, 2)        // create an array with len 2 (empty slots)
	userNames := make([]string, 2, 5) // create an array with len 2 (empty slots) but a capacity of 5
	// (3 available for appending before recreating a new array
	userNames = append(userNames, "Gwido") // appends to index 11 - 10 blank spaces
	fmt.Println(userNames)
	userNames[1] = "Joseph" // to fill the created blank space
	fmt.Println(userNames)

	// MAKING MAPS
	courseRatings := map[string]float64{
		"golang": 4.3,
		"python": 3.0,
	}
	fmt.Println(courseRatings)

	//courseRatingsMake := make(map[string]float64, 5) // for maps, we cannot allocate empty slots only capacity
	courseRatingsMake := make(floatMap, 5) // for maps, we cannot allocate empty slots only capacity
	courseRatingsMake["golang"] = 4.3
	courseRatingsMake["python"] = 3.0
	courseRatingsMake["angular"] = 2.0
	// next assignment will create a new map in the background
	courseRatingsMake["react"] = 5.0

	fmt.Println(courseRatingsMake)
	courseRatingsMake.output()
}