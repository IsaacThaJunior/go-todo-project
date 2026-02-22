package config

import "time"

type Config struct {
	TodoDex map[string]Todo
	Nextid  string
}

type Todo struct {
	ID        string
	Title     string
	CreatedAt time.Time
	Completed bool
}
