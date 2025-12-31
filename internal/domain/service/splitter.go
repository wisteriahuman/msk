package service

import (
	"os/exec"
	"strings"

	"github.com/wisteriahuman/msk/internal/domain/entity"
)

type Splitter struct{}

func NewSplitter() *Splitter {
	return &Splitter{}
}

func (s *Splitter) SplitGoTest(baseCmd string, workingDir string) ([]entity.Task, error) {
	cmd := exec.Command("go", "list", "./...")
	if workingDir != "" {
		cmd.Dir = workingDir
	}

	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	packages := strings.Split(strings.TrimSpace(string(output)), "\n")
	tasks := make([]entity.Task, len(packages))

	for i, pkg := range packages {
		tasks[i] = entity.Task{
			Command:    "go test " + pkg,
			WorkingDir: workingDir,
		}
	}

	return tasks, nil
}
