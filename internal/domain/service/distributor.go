package service

import (
	"github.com/wisteriahuman/msk/internal/domain/entity"
)

type Distributor struct{}

func NewDistributor() *Distributor {
	return &Distributor{}
}

type DistributedTask struct {
	Worker entity.Worker
	Task   entity.Task
}

func (d *Distributor) Distribute(workers []entity.Worker, tasks []entity.Task) []DistributedTask {
	if len(workers) == 0 || len(tasks) == 0 {
		return nil
	}

	result := make([]DistributedTask, len(tasks))
	for i, task := range tasks {
		worker := workers[i%len(workers)]
		result[i] = DistributedTask{
			Worker: worker,
			Task:   task,
		}
	}
	return result
}

func (d *Distributor) DistributeSame(workers []entity.Worker, task entity.Task) []DistributedTask {
	result := make([]DistributedTask, len(workers))
	for i, worker := range workers {
		result[i] = DistributedTask{
			Worker: worker,
			Task:   task,
		}
	}
	return result
}
