package entity

import "time"

type Task struct {
	Command    string
	WorkingDir string
}

type TaskResult struct {
	ExitCode   int
	Stdout     string
	Stderr     string
	Duration   time.Duration
	WorkerHost string
}
