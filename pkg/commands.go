package pkg

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/isaacthajunior/todo-cli/internal/config"
	"github.com/olekukonko/tablewriter"
)

func handlerExit(cfg *config.Config, input []string) error {
	fmt.Println("Exiting the TODO app...Goodbye!")
	os.Exit(0)
	return nil
}

func handlerHelp(cfg *config.Config, input []string) error {
	fmt.Println("Welcome to the Todo CLI!")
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
	todo := config.Todo{
		ID:        cfg.Nextid,
		Title:     nameOfTodo,
		CreatedAt: time.Now().UTC(),
		Completed: false,
	}
	fmt.Println(todo)
	cfg.TodoDex[todo.ID] = todo
	cfg.Nextid++
	err := SaveTodoToJson(cfg)
	if err != nil {
		fmt.Println("An error occured")
		return nil
	}
	return nil
}

func handlerList(cfg *config.Config, input []string) error {
	if len(cfg.TodoDex) == 0 {
		fmt.Println("No Todos available. Add a todo to see it")
		return nil
	}
	table := tablewriter.NewWriter(os.Stdout)

	table.Header([]string{"#", "Title", "Created", "Completed"})
	for i, val := range cfg.TodoDex {
		table.Append([]string{
			fmt.Sprintf("%d", i),
			val.Title,
			TimeAgo(val.CreatedAt),
			strconv.FormatBool(val.Completed),
		})
	}
	table.Render()
	return nil
}

func handlerComplete(cfg *config.Config, input []string) error {
	if len(input) < 2 {
		return fmt.Errorf("please provide a todo id")
	}

	id, err := strconv.Atoi(input[1])
	if err != nil {
		return fmt.Errorf("invalid ID")
	}

	todo, exists := cfg.TodoDex[id]
	if !exists {
		return fmt.Errorf("todo with ID %d not found", id)
	}

	if todo.Completed {
		fmt.Println("This Todo has been completed already!")
		return nil
	}

	todo.Completed = true

	cfg.TodoDex[id] = todo
	SaveTodoToJson(cfg)

	return nil
}

func handlerDelete(cfg *config.Config, input []string) error {
	if len(input) < 2 {
		return fmt.Errorf("please provide a todo id")
	}

	id, err := strconv.Atoi(input[1])
	if err != nil {
		return fmt.Errorf("invalid ID")
	}

	_, exists := cfg.TodoDex[id]
	if !exists {
		return fmt.Errorf("todo with ID %d not found", id)
	}
	delete(cfg.TodoDex, id)
	SaveTodoToJson(cfg)
	return nil
}
