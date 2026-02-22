package main

import (
	"fmt"

	"github.com/chzyer/readline"
	"github.com/isaacthajunior/todo-cli/internal/config"
	"github.com/isaacthajunior/todo-cli/pkg"
)

func main() {
	fmt.Println("Hello from the TODO CLI")
	rl, err := readline.NewEx(&readline.Config{
		Prompt:          "ToDo > ",
		InterruptPrompt: "^C",
	})

	cfg := &config.Config{
		TodoDex: make(map[string]config.Todo),
		Nextid:  "1",
	}

	if err != nil {
		panic(err)
	}
	defer rl.Close()

	// An Infinite Loop that runs and listens to user input (REPL)
	for {
		line, err := rl.Readline()
		if err != nil { // io.EOF
			fmt.Println("Exiting TODO CLI...")
			break
		}
		userInput := pkg.CleanInput(line)
		if len(userInput) == 0 {
			fmt.Println("You didnt type anything. You need to type a command which you can see by typing help")
			continue
		}

		if command, ok := pkg.GetCommand()[userInput[0]]; !ok {
			fmt.Println("Unknown command: ", userInput)
		} else {
			err := command.Execute(cfg, userInput)
			if err != nil {
				fmt.Println(err)
			}
		}

	}

}
