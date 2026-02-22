package config

import "time"

type Config struct {
	TodoDex map[int]Todo
	Nextid  int
}

type Todo struct {
	ID        int
	Title     string
	CreatedAt time.Time
	Completed bool
}
