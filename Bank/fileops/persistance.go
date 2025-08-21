package fileops

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
)

func StoreFloatToFile(balance float64, filename string) {
	valueText := fmt.Sprintf("%.2f", balance)
	err := os.WriteFile(filename, []byte(valueText), 0644)
	if err != nil {
		log.Fatal(err)
	} else {
		log.Printf("Float value stored: %s to file %s", valueText, filename)
	}
}

func LoadFloatFromFile(fileName string) (float64, error) {
	defaultValue := 1000.0
	data, readErr := os.ReadFile(fileName)
	if readErr != nil {
		// log.Fatal crashes the app!
		//log.Fatal(readErr)
		// No need to return 0, ReadFile will return empty which is parsed to 0
		return defaultValue, errors.New("Failed to load file")
	}
	valueText := string(data)
	floatValue, parseErr := strconv.ParseFloat(valueText, 64)
	if parseErr != nil {
		//log.Fatal(readErr)
		return defaultValue, errors.New("Failed to parse file")
	}
	return floatValue, nil
}
