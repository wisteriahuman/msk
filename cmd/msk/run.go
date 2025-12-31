package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	grpcAdapter "github.com/wisteriahuman/msk/internal/adapter/grpc"
	"github.com/wisteriahuman/msk/internal/config"
	"github.com/wisteriahuman/msk/internal/domain/entity"
	"github.com/wisteriahuman/msk/internal/domain/service"
	"github.com/wisteriahuman/msk/internal/usecase"
)

var workerAddress string
var splitMode bool

var runCmd = &cobra.Command{
	Use:   "run [command]",
	Short: "コマンドをWorkerで実行",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runCommand(args[0])
	},
}

func init() {
	runCmd.Flags().StringVarP(&workerAddress, "worker", "w", "", "Worker アドレス（指定しない場合は全Worker）")
	runCmd.Flags().BoolVarP(&splitMode, "split", "s", false, "タスクを分割して各Workerに分配")
	rootCmd.AddCommand(runCmd)
}
func runCommand(command string) error {
	ctx, cancel := context.WithTimeout(context.Background(), config.DefaultExecuteTimeout)
	defer cancel()

	if workerAddress != "" {
		task := entity.Task{Command: command}
		return runOnSingleWorker(ctx, task)
	}

	if splitMode {
		return runWithSplit(ctx, command)
	}

	task := entity.Task{Command: command}
	return runOnAllWorkers(ctx, task)
}

func runOnSingleWorker(ctx context.Context, task entity.Task) error {
	client, err := grpcAdapter.NewWorkerClient(workerAddress)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}
	defer client.Close()

	result, err := client.Execute(ctx, task)
	if err != nil {
		return fmt.Errorf("failed to execute: %w", err)
	}

	printResult(result)
	return nil
}

func runOnAllWorkers(ctx context.Context, task entity.Task) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	workerConfigs := cfg.GetWorkers()
	if len(workerConfigs) == 0 {
		return fmt.Errorf("no workers configured. Add workers to config file")
	}

	workers := make([]entity.Worker, len(workerConfigs))
	for i, wc := range workerConfigs {
		workers[i] = entity.Worker{Host: wc.Host, Port: wc.Port}
	}

	fmt.Fprintf(os.Stderr, "Executing on %d worker(s)...\n", len(workers))

	coordinator := usecase.NewCoordinator()
	results := coordinator.ExecuteOnAll(ctx, workers, task)

	var succeeded, failed int
	var maxExitCode int

	for _, r := range results {
		fmt.Printf("\n=== %s ===\n", r.Worker.Address())
		if r.Err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", r.Err)
			failed++
			continue
		}
		printResult(r.Result)
		succeeded++
		if r.Result.ExitCode > maxExitCode {
			maxExitCode = r.Result.ExitCode
		}
	}

	fmt.Fprintf(os.Stderr, "\n--- Summary ---\n")
	fmt.Fprintf(os.Stderr, "Total: %d, Succeeded: %d, Failed: %d\n", len(workers), succeeded, failed)

	if failed > 0 || maxExitCode != 0 {
		os.Exit(1)
	}
	return nil
}

func printResult(result *entity.TaskResult) {
	if result.Stdout != "" {
		fmt.Print(result.Stdout)
	}
	if result.Stderr != "" {
		fmt.Fprint(os.Stderr, result.Stderr)
	}
	fmt.Fprintf(os.Stderr, "[Duration: %s, ExitCode: %d]\n", result.Duration, result.ExitCode)
}

func runWithSplit(ctx context.Context, command string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	workerConfigs := cfg.GetWorkers()
	if len(workerConfigs) == 0 {
		return fmt.Errorf("no workers configured")
	}

	workers := make([]entity.Worker, len(workerConfigs))
	for i, wc := range workerConfigs {
		workers[i] = entity.Worker{Host: wc.Host, Port: wc.Port}
	}

	var lines []string
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lines = append(lines, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("failed to read stdin: %w", err)
	}

	if len(lines) == 0 {
		return fmt.Errorf("no input from stdin. Usage: echo -e 'a\\nb\\nc' | msk run --split 'cmd {}'")
	}

	tasks := make([]entity.Task, len(lines))
	for i, line := range lines {
		cmd := strings.ReplaceAll(command, "{}", line)
		tasks[i] = entity.Task{Command: cmd}
	}

	distributor := service.NewDistributor()
	distributed := distributor.Distribute(workers, tasks)

	fmt.Fprintf(os.Stderr, "Distributing %d tasks across %d worker(s)...\n", len(tasks), len(workers))

	assignments := make([]struct {
		Worker entity.Worker
		Task   entity.Task
	}, len(distributed))
	for i, d := range distributed {
		assignments[i].Worker = d.Worker
		assignments[i].Task = d.Task
	}

	coordinator := usecase.NewCoordinator()
	results := coordinator.ExecuteDistributed(ctx, assignments)

	var succeeded, failed int
	var maxExitCode int

	for _, r := range results {
		fmt.Printf("\n=== %s: %s ===\n", r.Worker.Address(), r.Task.Command)
		if r.Err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", r.Err)
			failed++
			continue
		}
		printResult(r.Result)
		succeeded++
		if r.Result.ExitCode > maxExitCode {
			maxExitCode = r.Result.ExitCode
		}
	}

	fmt.Fprintf(os.Stderr, "\n--- Summary ---\n")
	fmt.Fprintf(os.Stderr, "Tasks: %d, Succeeded: %d, Failed: %d\n", len(tasks), succeeded, failed)

	if failed > 0 || maxExitCode != 0 {
		os.Exit(1)
	}
	return nil
}
