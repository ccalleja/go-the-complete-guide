package main

import (
	"bufio"
	"example.com/note/note"
	"example.com/note/todo"
	"fmt"
	"os"
	"strings"
)

type saver interface {
	Save() error
}

type displayable interface {
	Display()
}

type outputable interface {
	saver
	displayable
}

func main() {
	title, content := getNoteData()
	todoText := getUserInput("Todo Text: ")

	todoNote, err := todo.New(todoText)
	if err != nil {
		fmt.Println(err)
		return
	}
	userNote, err := note.New(title, content)
	if err != nil {
		fmt.Println(err)
		return
	}

	outputData(todoNote)
	outputData(userNote)

}

// The equivalent of ANY type
func typeValuesHandling(value interface{}) {
	// we can also do type conditions
	switch value.(type) { // .(type) only works in switch
	case string:
		fmt.Println("String: ", value)
	case int:
		fmt.Println("Integer: ", value)
	default:
		fmt.Println("Any: ", value)
	}

	typedVal, ok := value.(int)
	if ok {
		// ok wil be true only of value is an int
		fmt.Println(typedVal + 1)
	}
}

func genericsSupportAdd[T int | float64 | float32](a, b T) T {
	return a + b
}

func outputData(data outputable) error {
	data.Display()
	err := data.Save()
	if err != nil {
		fmt.Println("Saving data failed with error:", err)
		return err
	}
	return nil
}

func getNoteData() (string, string) {
	title := getUserInput("Note Title:")
	content := getUserInput("Note Content:")

	return title, content
}

func getUserInput(prompt string) string {
	fmt.Printf("%v ", prompt)
	// doesn't support multiple words and lines
	//value := fmt.Scanln(&value)
	text, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return ""
	}
	// we need to clean the \n from the end
	text = strings.TrimSuffix(text, "\n")
	text = strings.TrimSuffix(text, "\r")
	return text
}
