package config

import "time"

type Config struct {
	TodoDex map[string]Todo
}

type Todo struct {
	ID        string
	Title     string
	CreatedAt time.Time
	Completed bool
}
