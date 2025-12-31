package main

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"
	grpcAdapter "github.com/wisteriahuman/msk/internal/adapter/grpc"
	"github.com/wisteriahuman/msk/internal/config"
)

var workersCmd = &cobra.Command{
	Use:   "workers",
	Short: "Worker の管理",
}

var workersPingCmd = &cobra.Command{
	Use:   "ping [address]",
	Short: "Worker への疎通確認",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return pingWorker(args[0])
	},
}

var workersListCmd = &cobra.Command{
	Use:   "list",
	Short: "登録されている Worker 一覧を表示",
	RunE: func(cmd *cobra.Command, args []string) error {
		return listWorkers()
	},
}

func init() {
	workersCmd.AddCommand(workersPingCmd)
	workersCmd.AddCommand(workersListCmd)
	rootCmd.AddCommand(workersCmd)
}

func listWorkers() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	workers := cfg.GetWorkers()
	if len(workers) == 0 {
		configDir, _ := config.ConfigDir()
		fmt.Println("No workers configured.")
		fmt.Printf("Add workers to %s/config.yaml\n", configDir)
		return nil
	}

	fmt.Println("Configured workers:")
	for _, w := range workers {
		fmt.Printf(" - %s\n", w.Address())
	}

	return nil
}

func pingWorker(address string) error {
	start := time.Now()

	client, err := grpcAdapter.NewWorkerClient(address)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), config.DefaultPingTimeout)
	defer cancel()

	resp, err := client.Ping(ctx)
	if err != nil {
		return fmt.Errorf("ping failed: %w", err)
	}

	latency := time.Since(start)

	fmt.Printf("✓ %s\n", address)
	fmt.Printf("  Hostname: %s\n", resp.Hostname)
	fmt.Printf("  Version:  %s\n", resp.Version)
	fmt.Printf("  Latency:  %s\n", latency)

	return nil
}
