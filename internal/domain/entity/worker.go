package entity

import "fmt"

type Worker struct {
	Host string
	Port int
}

func (w Worker) Address() string {
	return fmt.Sprintf("%s:%d", w.Host, w.Port)
}
