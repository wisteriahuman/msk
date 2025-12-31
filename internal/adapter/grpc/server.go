package grpc

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	pb "github.com/wisteriahuman/msk/internal/adapter/grpc/pb"
	"github.com/wisteriahuman/msk/internal/config"
)

var Version = "dev"

type WorkerServer struct {
	pb.UnimplementedWorkerServer
	workDir string
}

func NewWorkerServer(workDir string) *WorkerServer {
	return &WorkerServer{workDir: workDir}
}

func (s *WorkerServer) Ping(ctx context.Context, req *pb.PingRequest) (*pb.PingResponse, error) {
	hostname, _ := os.Hostname()
	return &pb.PingResponse{
		Hostname: hostname,
		Version:  Version,
	}, nil
}

func (s *WorkerServer) Execute(ctx context.Context, req *pb.ExecuteRequest) (*pb.ExecuteResponse, error) {
	start := time.Now()

	cmd := exec.CommandContext(ctx, "sh", "-c", req.Command)
	if req.WorkingDir != "" {
		cmd.Dir = req.WorkingDir
	}

	stdout, err := cmd.Output()
	duration := time.Since(start)

	resp := &pb.ExecuteResponse{
		DurationMs: duration.Milliseconds(),
	}

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			resp.ExitCode = int32(exitErr.ExitCode())
			resp.Stderr = string(exitErr.Stderr)
		} else {
			resp.ExitCode = 1
			resp.Stderr = err.Error()
		}
	}
	resp.Stdout = string(stdout)

	return resp, nil
}

func (s *WorkerServer) TransferFile(stream pb.Worker_TransferFileServer) error {
	var filename string
	var file *os.File
	var totalBytes int64

	for {
		chunk, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		if file == nil {
			filename = chunk.Filename
			fullPath := filepath.Join(s.workDir, filename)

			if err := os.MkdirAll(filepath.Dir(fullPath), config.DefaultDirPermission); err != nil {
				return err
			}

			file, err = os.Create(fullPath)
			if err != nil {
				return err
			}
			defer file.Close()
		}

		n, err := file.Write(chunk.Content)
		if err != nil {
			return err
		}
		totalBytes += int64(n)

		if chunk.IsLast {
			break
		}
	}

	return stream.SendAndClose(&pb.TransferResponse{
		Success: true,
	})
}

func (s *WorkerServer) CheckFileHash(ctx context.Context, req *pb.CheckHashRequest) (*pb.CheckHashResponse, error) {
	fullPath := filepath.Join(s.workDir, req.Filename)

	content, err := os.ReadFile(fullPath)
	if err != nil {
		return &pb.CheckHashResponse{Exists: false}, nil
	}

	hash := sha256.Sum256(content)
	localHash := hex.EncodeToString(hash[:])

	return &pb.CheckHashResponse{
		Exists: localHash == req.Hash,
	}, nil
}
