package pkg

import (
	"github.com/isaacthajunior/todo-cli/internal/config"
)

type cliCommand struct {
	name        string
	description string
	Execute     func(*config.Config, []string) error
}

func GetCommand() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "Exit",
			description: "Exit the application",
			Execute:     handlerExit,
		},
		"help": {
			name:        "Help",
			description: "See the available commands",
			Execute:     handlerHelp,
		},
		"add": {
			name:        "Add",
			description: "Creates a new todo",
			Execute:     handlerAdd,
		},
		"list": {
			name:        "List",
			description: "Lists all Todos",
			Execute:     handlerList,
		},
		"complete": {
			name:        "Create",
			description: "Marks a Todo as complete",
			Execute:     handlerComplete,
		},
		"delete": {
			name:        "Delete",
			description: "Deletes a Todo",
			Execute:     handlerDelete,
		},
	}
}
