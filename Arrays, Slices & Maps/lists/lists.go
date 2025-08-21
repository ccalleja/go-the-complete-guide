package lists

import "fmt"

type Product struct {
	title string
	price float64
	id    string
}

type TemperatureData struct {
	days [31]float64
}

func main_old() {
	var productNames [4]string = [4]string{"test"}
	productNames[2] = "test2"
	fmt.Println(productNames)

	prices := [4]float64{2.1, 3, 2.2, 4.9}
	fmt.Println(prices)
	fmt.Println(prices[0])
	featuredPrices := prices[1:3] // 2 and 3
	fmt.Println(featuredPrices)
	featuredPrices = prices[:3] // start to 3
	fmt.Println(featuredPrices)
	featuredPrices = prices[2:] // 2 to end
	fmt.Println(featuredPrices)
	// ALL SLICES ARE PASSED BY REFERENCE!!!
	// UPDATES TO A SLICE WILL AFFECT THE ORIGINAL ARRAY!!!

	fmt.Println(len(featuredPrices), cap(featuredPrices))
}

func main() {
	//this is a slice based on an array behind the scenes
	prices := []float64{10.99, 8.99}
	prices = append(prices, 2.33) // creates a new array behind the scenes
	//prices[3] = 5.84 // this will crash - index out of bounds
	fmt.Println(prices)

	discountPrices := []float64{1.99, 0.99}
	prices = append(prices, discountPrices...) // unpacking
}
