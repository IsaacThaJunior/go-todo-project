package config

type Config struct {
	TodoDex map[string]Todo
}

type Todo struct {
	id        string
	title     string
	createdAt string
	completed bool
}
