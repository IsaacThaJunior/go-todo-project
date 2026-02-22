package pkg

import (
	"fmt"
	"os"
	"strings"

	"github.com/isaacthajunior/todo-cli/internal/config"
	"github.com/olekukonko/tablewriter"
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
	fmt.Println(todo)
	cfg.TodoDex[todo.ID] = todo
	return nil
}

func handlerList(cfg *config.Config, input []string) error {
	if len(cfg.TodoDex) == 0 {
		fmt.Println("No Todos available. Add a todo to see it")
		return nil
	}
	table := tablewriter.NewWriter(os.Stdout)

	table.Header([]string{"#", "Title", "Created"})
	for i, val := range cfg.TodoDex {
		table.Append([]string{
			fmt.Sprintf("%s", i),
			val.Title,
			TimeAgo(val.CreatedAt),
		})
	}
	table.Render()
	return nil
}


