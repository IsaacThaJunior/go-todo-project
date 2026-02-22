package pkg

import (
	"strings"
	"time"

	"github.com/isaacthajunior/todo-cli/internal/config"
	"github.com/rs/xid"
)

func CleanInput(s string) []string {
	// Break the string into an arr, remove all white space around and return it
	stringSlice := strings.Fields(s)
	for i, word := range stringSlice {
		stringSlice[i] = strings.ToLower(word)
	}
	return stringSlice
}

func NewTodo(title string) config.Todo {
	return config.Todo{
		ID:        xid.New().String(),
		Title:     title,
		CreatedAt: time.Now().UTC(),
		Completed: false,
	}
}
