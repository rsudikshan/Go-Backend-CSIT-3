package infrastructure

import "os"

type Env struct {
	SERVER_PORT string
}

func NewEnv() *Env {
	return &Env{
		SERVER_PORT: os.Getenv("SERVER_PORT"),
	}
}