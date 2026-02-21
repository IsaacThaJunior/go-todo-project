package pkg

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/isaacthajunior/todo-cli/internal/config"
	"github.com/rs/xid"
)

func handlerExit(cfg *config.Config, input []string) error {
	fmt.Println("Exiting the TODO app...Goodbye!")
	os.Exit(0)
	return nil
}

func handlerHelp(cfg *config.Config, input []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")

	for _, cmd := range GetCommand() {
		fmt.Printf("%s - %s\n", cmd.name, cmd.description)
	}
	return nil
}

func handlerAdd(cfg *config.Config, input []string) error {
	if len(input) < 2 {
		return fmt.Errorf("please provide a todo title")
	}

	nameOfTodo := strings.Join(input[1:], " ")
	todo := NewTodo(nameOfTodo)
	cfg.TodoDex[todo.ID] = todo
	return nil
}

func NewTodo(title string) config.Todo {
	return config.Todo{
		ID:        xid.New().String(),
		Title:     title,
		CreatedAt: time.Now().UTC(),
		Completed: false,
	}
}
