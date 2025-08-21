package todo

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type Todo struct {
	Text string `json:"text"`
}

func New(content string) (Todo, error) {
	if content == "" {
		return Todo{}, errors.New("Invalid input!")
	}
	return Todo{
		Text: content,
	}, nil
}

func (todo Todo) Display() {
	fmt.Printf("Todo Cntent:\n%v\n", todo.Text)
}

func (todo Todo) Save() error {
	fileName := "todo.json"

	// convert Content to json_data data
	json_data, err := json.Marshal(todo)
	if err != nil {
		return err
	}

	return os.WriteFile(fileName, json_data, 0644)
}
