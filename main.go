package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

const (
	StatusTodo       = "todo"
	StatusInProgress = "in-progress"
	StatusDone       = "done"
)

type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

const dataFile = "tasks.json"

func loadTasks() ([]Task, error) {
	data, err := os.ReadFile(dataFile)
	if errors.Is(err, os.ErrNotExist) {
		return []Task{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", dataFile, err)
	}

	if len(data) == 0 {
		return []Task{}, nil
	}
	var tasks []Task

	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, fmt.Errorf("parsing %s: %w", dataFile, err)
	}
	return tasks, nil
}

func main() {
	tasks, err := loadTasks()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
	fmt.Println("loaded tasks:", len(tasks))

	// now := time.Now()
	// newTask := Task{
	// 	ID:          1,
	// 	Description: "This is test",
	// 	Status:      StatusDone,
	// 	CreatedAt:   now,
	// 	UpdatedAt:   now,
	// }
	// data, err := json.MarshalIndent(newTask, "", " ")
	// if err != nil {
	// 	fmt.Fprintln(os.Stderr, "error:", err)
	// 	os.Exit(1)
	// }
	// fmt.Println(string(data))

	// for i, arg := range os.Args {
	// 	fmt.Printf("Print every %d and %s\n", i, arg)
	// }
}
