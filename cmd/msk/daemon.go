package main

import (
	"fmt"
	"net"
	"os"

	"github.com/spf13/cobra"
	grpcAdapter "github.com/wisteriahuman/msk/internal/adapter/grpc"
	pb "github.com/wisteriahuman/msk/internal/adapter/grpc/pb"
	"github.com/wisteriahuman/msk/internal/config"
	"google.golang.org/grpc"
)

var daemonPort int
var daemonWorkDir string

var daemonCmd = &cobra.Command{
	Use:   "daemon",
	Short: "Workerデーモンの管理",
}

var daemonStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Workerデーモンを起動",
	RunE: func(cmd *cobra.Command, args []string) error {
		return startDaemon()
	},
}

func init() {
	daemonStartCmd.Flags().IntVarP(&daemonPort, "port", "p", config.DefaultPort, "リッスンポート")
	daemonStartCmd.Flags().StringVarP(&daemonWorkDir, "workdir", "d", config.DefaultWorkDir, "作業ディレクトリ")
	daemonCmd.AddCommand(daemonStartCmd)
	rootCmd.AddCommand(daemonCmd)
}

func startDaemon() error {
	if err := os.MkdirAll(daemonWorkDir, config.DefaultDirPermission); err != nil {
		return fmt.Errorf("failed to create workdir: %w", err)
	}

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", daemonPort))
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	server := grpc.NewServer()
	pb.RegisterWorkerServer(server, grpcAdapter.NewWorkerServer(daemonWorkDir))

	fmt.Printf("msk daemon listening on :%d (workdir: %s)\n", daemonPort, daemonWorkDir)
	return server.Serve(lis)
}
