package usecase

import (
	"context"
	"sync"

	grpcAdapter "github.com/wisteriahuman/msk/internal/adapter/grpc"
	"github.com/wisteriahuman/msk/internal/domain/entity"
)

type Coordinator struct{}

func NewCoordinator() *Coordinator {
	return &Coordinator{}
}

type ExecuteResult struct {
	Worker entity.Worker
	Result *entity.TaskResult
	Err    error
}

func (c *Coordinator) ExecuteOnAll(ctx context.Context, workers []entity.Worker, task entity.Task) []ExecuteResult {
	results := make([]ExecuteResult, len(workers))
	var wg sync.WaitGroup

	for i, worker := range workers {
		wg.Add(1)
		go func(idx int, w entity.Worker) {
			defer wg.Done()
			results[idx] = c.executeOnWorker(ctx, w, task)
		}(i, worker)
	}

	wg.Wait()
	return results
}

func (c *Coordinator) executeOnWorker(ctx context.Context, worker entity.Worker, task entity.Task) ExecuteResult {
	client, err := grpcAdapter.NewWorkerClient(worker.Address())
	if err != nil {
		return ExecuteResult{Worker: worker, Err: err}
	}
	defer client.Close()

	result, err := client.Execute(ctx, task)
	if err != nil {
		return ExecuteResult{Worker: worker, Err: err}
	}

	return ExecuteResult{Worker: worker, Result: result}
}
