package main

import (
	"fmt"

	"example.com/price-calculator/filemanager"
	"example.com/price-calculator/prices"
)

func main() {
	taxRates := []float64{0, 0.07, 0.1, 0.15}
	donesChan := make([]chan bool, len(taxRates))
	errorsChan := make([]chan error, len(taxRates))

	for index, taxRate := range taxRates {
		donesChan[index] = make(chan bool)
		errorsChan[index] = make(chan error)
		fm := filemanager.New("prices.txt", fmt.Sprintf("result_%.0f.json", taxRate*100))
		// cmdm := cmdmanager.New()
		priceJob := prices.NewTaxIncludedPriceJob(fm, taxRate)
		//err := priceJob.Process()
		go priceJob.Process(donesChan[index], errorsChan[index])

		//if err != nil {
		//	fmt.Println("Could not process job")
		//	fmt.Println(err)
		//}
	}

	for index := range taxRates {
		// channel specific select statement
		select {
		// wait for any of the cases to give a value - not wait for both channels
		case err := <-errorsChan[index]:
			if err != nil {
				fmt.Printf("Error processing tax rate: %v\n", err)
			}
		case <-donesChan[index]:
			fmt.Println("Done!")
		}
	}

	// wait for all dones to be set to true
	//for _, doneChan := range donesChan {
	//	<-doneChan
	//}
}
