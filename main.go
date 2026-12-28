package main

import (
	"encoding/json"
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

func main() {
	now := time.Now()
	newTask := Task{
		ID:          1,
		Description: "This is test",
		Status:      StatusDone,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	data, err := json.MarshalIndent(newTask, "", " ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println(string(data))

	for i, arg := range os.Args {
		fmt.Printf("Print every %d and %s\n", i, arg)
	}
}
