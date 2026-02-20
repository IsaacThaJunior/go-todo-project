package pkg

import (
	"fmt"
	"os"

	"github.com/isaacthajunior/todo-cli/internal/config"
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
