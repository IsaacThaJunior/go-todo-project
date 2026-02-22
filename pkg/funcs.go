package pkg

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/isaacthajunior/todo-cli/internal/config"
)

func CleanInput(s string) []string {
	// Break the string into an arr, remove all white space around and return it
	stringSlice := strings.Fields(s)
	for i, word := range stringSlice {
		stringSlice[i] = strings.ToLower(word)
	}
	return stringSlice
}

func TimeAgo(t time.Time) string {
	diff := time.Since(t)

	switch {
	case diff < time.Minute:
		return "just now"
	case diff < time.Hour:
		return fmt.Sprintf("%d minutes ago", int(diff.Minutes()))
	case diff < 24*time.Hour:
		return fmt.Sprintf("%d hours ago", int(diff.Hours()))
	default:
		return fmt.Sprintf("%d days ago", int(diff.Hours()/24))
	}
}

func SaveTodoToJson(cfg *config.Config) error {
	data, err := json.MarshalIndent(cfg, "", "   ")
	if err != nil {
		return err
	}
	return os.WriteFile("Todo.json", data, 0644)
}

func ReadDataFromJson(fileName string) (*config.Config, error) {
	data, err := os.ReadFile(fileName)
	if err != nil {
		if os.IsNotExist(err) {
			return &config.Config{
				Nextid:  1,
				TodoDex: make(map[int]config.Todo),
			}, nil
		}
		return nil, err
	}
	var cfg config.Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// 🔥 important safety guards
	if cfg.Nextid == 0 {
		cfg.Nextid = 1
	}

	if cfg.TodoDex == nil {
		cfg.TodoDex = make(map[int]config.Todo)
	}
	return &cfg, nil
}
